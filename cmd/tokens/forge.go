package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/marmenlind/TokenCatalog/forge/audit"
	"github.com/marmenlind/TokenCatalog/forge/cssusage"
)

const forgeHelp = `Usage:
  tokens forge inspect [--assets directory] [--output file]
  tokens forge audit [flags]

Run "tokens forge <subcommand> --help" for subcommand options.`

func runForge(args []string) error {
	if len(args) == 0 {
		return errors.New(forgeHelp)
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Println(forgeHelp)
		return nil
	case "inspect":
		return runForgeInspect(args[1:])
	case "audit":
		return runForgeAudit(args[1:])
	default:
		return errors.New(forgeHelp)
	}
}

func runForgeInspect(args []string) error {
	flags := flag.NewFlagSet("tokens forge inspect", flag.ContinueOnError)
	assets := flags.String("assets", "", "generated CSS directory; omit to inspect the checked-in CSS")
	output := flags.String("output", "", "write the CSS usage report as JSON")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	report, err := cssusage.Run(*assets)
	if err != nil {
		return err
	}
	if *output != "" {
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		if err = os.WriteFile(*output, append(data, '\n'), 0644); err != nil {
			return err
		}
	}
	fmt.Printf("CSS declarations: %d token references, %d mixed, %d manual, %d unresolved. Active overrides: %d.\n", report.Count("Token"), report.Count("Mixed"), report.Count("Manual"), report.Count("Unresolved"), len(report.Overrides))
	return nil
}

func runForgeAudit(args []string) error {
	flags := flag.NewFlagSet("tokens forge audit", flag.ContinueOnError)
	published := flags.String("published", "published", "publication directory containing tokens.sqlite and assets")
	assets := flags.String("assets", "", "generated CSS and coverage directory; defaults to <published>/assets")
	against := flags.String("against", "", "optional baseline publication directory to diff against")
	component := flags.String("component", "", "filter findings by token, subject, selector, or file substring")
	section := flags.String("section", "", "comma-separated sections to show (deprecated,collisions,authored,unresolved,impact)")
	jsonOut := flags.Bool("json", false, "write the audit report as JSON to stdout")
	output := flags.String("output", "", "write the audit report as JSON to file")
	verbose := flags.Bool("verbose", false, "show all rows instead of truncating long text sections")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	sections, err := audit.ValidateSections([]string{*section})
	if err != nil {
		return err
	}
	report, err := audit.Run(audit.Options{
		Published: *published,
		Assets:    *assets,
		Against:   *against,
		Component: *component,
		Sections:  sections,
	})
	if err != nil {
		return err
	}
	if *output != "" || *jsonOut {
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		payload := append(data, '\n')
		if *output != "" {
			if err := os.WriteFile(*output, payload, 0644); err != nil {
				return err
			}
		}
		if *jsonOut {
			_, _ = os.Stdout.Write(payload)
			return nil
		}
	}
	fmt.Print(audit.FormatText(report, *verbose, sections))
	return nil
}
