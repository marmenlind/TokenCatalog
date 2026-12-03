package usage

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const CloudflareRetentionDays = 400

// SaveCloudflare replaces complete UTC days. Overlapping weekly fetches never
// add the same traffic twice, and later Cloudflare estimates replace earlier ones.
func (s *Store) SaveCloudflare(zone string, traffic Traffic, from, until time.Time) error {
	if !from.Equal(from.UTC().Truncate(24*time.Hour)) || !until.Equal(until.UTC().Truncate(24*time.Hour)) || !from.Before(until) || until.After(time.Now().UTC().Truncate(24*time.Hour)) {
		return errors.New("Cloudflare history requires completed UTC days")
	}
	if len(traffic.Days) != int(until.Sub(from)/(24*time.Hour)) {
		return errors.New("Cloudflare history requires every day in the period")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, day := range traffic.Days {
		if day.Date != from.AddDate(0, 0, i).Format("2006-01-02") {
			return errors.New("Cloudflare history has missing or unordered days")
		}
		data, err := json.Marshal(day)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(`INSERT INTO cloudflare_days VALUES (?,?,?,?)
 ON CONFLICT(zone,host,day) DO UPDATE SET data=excluded.data`, zone, traffic.Host, day.Date, string(data)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CloudflarePeriod returns a comparison only when every requested day was saved.
// A missing day is unknown rather than zero traffic.
func (s *Store) CloudflarePeriod(zone, host string, from, until time.Time) (*Traffic, error) {
	rows, err := s.db.Query("SELECT day,data FROM cloudflare_days WHERE zone=? AND host=? AND day>=? AND day<? ORDER BY day", zone, host, from.UTC().Format("2006-01-02"), until.UTC().Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := &Traffic{Host: host}
	next := from.UTC()
	for rows.Next() {
		var date, data string
		if err := rows.Scan(&date, &data); err != nil {
			return nil, err
		}
		if date != next.Format("2006-01-02") {
			return nil, nil
		}
		var day TrafficDay
		if err := json.Unmarshal([]byte(data), &day); err != nil {
			return nil, fmt.Errorf("Cloudflare history: %w", err)
		}
		if day.Date != date {
			return nil, errors.New("Cloudflare history date mismatch")
		}
		result.addDay(day)
		next = next.AddDate(0, 0, 1)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !next.Equal(until) {
		return nil, nil
	}
	return result, nil
}
