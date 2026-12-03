package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"github.com/marmenlind/TokenCatalog/catalog/web"
	"github.com/marmenlind/TokenCatalog/source/publish"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/marmenlind/TokenCatalog/catalog/usage"
	"github.com/marmenlind/TokenCatalog/source/update"
)

func runUsage(args []string) error {
	return runUsageWithClient(args, &http.Client{Timeout: 45 * time.Second})
}

func runUsageWithClient(args []string, client *http.Client) error {
	flags := flag.NewFlagSet("tokens usage", flag.ContinueOnError)
	directory := os.Getenv("TOKENS_USAGE_DIR")
	if directory == "" {
		directory = "/var/lib/tokens-usage"
	}
	since := "7d"
	send, weekly, svg := false, false, false
	flags.StringVar(&directory, "usage-dir", directory, "retained usage database directory")
	flags.StringVar(&since, "since", since, "report period, from 1d to 90d")
	flags.BoolVar(&svg, "svg", false, "render aggregate usage as an SVG for the README")
	flags.BoolVar(&send, "send", false, "email this report using existing SMTP settings")
	flags.BoolVar(&weekly, "weekly", false, "email once per week, resuming from the last successful digest")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage does not accept positional arguments")
	}
	if svg && (send || weekly) {
		return errors.New("--svg cannot be combined with --send or --weekly")
	}
	days, err := strconv.Atoi(strings.TrimSuffix(since, "d"))
	if err != nil || !strings.HasSuffix(since, "d") || days < 1 || days > 90 {
		return errors.New("--since must be between 1d and 90d")
	}
	// Reporting must not silently create an empty database when a mount is missing.
	if _, err := os.Stat(directory + "/usage.sqlite"); err != nil {
		return fmt.Errorf("usage database unavailable: %w", err)
	}
	store, err := usage.Open(directory, nil)
	if err != nil {
		return err
	}
	defer store.Close()
	until := time.Now().UTC()
	warning := ""
	from := until.AddDate(0, 0, -days).Truncate(time.Hour)
	if weekly {
		release, err := store.ClaimDigest()
		if err != nil {
			return err
		}
		defer release()
		until = until.Truncate(time.Hour)
		last, err := store.LastDigest()
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil {
			if until.Sub(last) < 6*24*time.Hour {
				fmt.Println("Weekly digest already sent.")
				return nil
			}
			from = last
		}
		oldest := until.AddDate(0, 0, -usage.RetentionDays)
		if from.Before(oldest) {
			warning = "WARNING: some unsent history is older than the 90-day retention period and is unavailable.\n"
			from = oldest
		}
	}
	summary, err := store.Report(from, until)
	if err != nil {
		return err
	}
	counts := map[string]int64{}
	if dir := os.Getenv("TOKENS_USAGE_PUBLICATION_DIR"); dir != "" {
		state, err := publish.Load(filepath.Join(dir, "tokens.sqlite"))
		if err != nil {
			return fmt.Errorf("usage publication: %w", err)
		}
		origin, err := url.Parse(os.Getenv("TOKENS_PUBLIC_ORIGIN"))
		if err != nil {
			return err
		}
		for path, n := range web.TokenResponseCounts(state) {
			counts[strings.TrimSuffix(origin.Path, "/")+path] = n
		}
	}
	traffic, err := (usage.Cloudflare{Token: os.Getenv("TOKENS_CLOUDFLARE_API_TOKEN"), Zone: os.Getenv("TOKENS_CLOUDFLARE_ZONE_ID"), Host: os.Getenv("TOKENS_CLOUDFLARE_HOST"), AssetsDir: os.Getenv("TOKENS_USAGE_ASSETS_DIR"), TokenCounts: counts, Client: client}).Fetch(context.Background(), from, until)
	if err != nil {
		return err
	}
	report := usage.WeeklyReport{From: from, Until: until, Traffic: traffic, Local: summary}
	if svg {
		fmt.Print(report.SVG())
		return nil
	}
	body := warning + report.Text()
	fmt.Print(body)
	if send || weekly {
		subject := "TokenCatalog: usage report"
		if weekly {
			subject = "TokenCatalog: weekly usage digest"
		}
		if err := update.SendEmailMessage(context.Background(), subject, body); err != nil {
			return err
		}
		if weekly {
			if err := store.SaveDigest(until); err != nil {
				return fmt.Errorf("digest accepted by SMTP but checkpoint failed: %w", err)
			}
		}
		fmt.Println("Usage digest accepted by SMTP.")
	}
	return nil
}
