package audit

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

type LifecycleNotice struct {
	State       string `json:"state"`
	Subject     string `json:"subject,omitempty"`
	SubjectSlug string `json:"subjectSlug,omitempty"`
	Message     string `json:"message"`
}

type tokenRecord struct {
	SourceName string
	Subject    string
	Category   string
	Lifecycle  string
}

type tokenDefaultValue struct {
	ValueJSON      string
	ReferencesJSON string
	Summary        string
}

type publicationData struct {
	PublicationID   string
	SnapshotID      string
	Tokens          map[string]tokenRecord
	Notices         map[string][]LifecycleNotice
	DeprecatedSet   map[string]bool
	DefaultValues   map[string]tokenDefaultValue
	TokensOrdered   []string
	NoticeTokenSets map[string][]LifecycleNotice
}

func loadPublicationData(sqlitePath string) (publicationData, error) {
	db, err := sql.Open("sqlite", sqlitePath)
	if err != nil {
		return publicationData{}, fmt.Errorf("open %s: %w", sqlitePath, err)
	}
	defer db.Close()

	data := publicationData{
		Tokens:          make(map[string]tokenRecord),
		Notices:         make(map[string][]LifecycleNotice),
		DeprecatedSet:   make(map[string]bool),
		DefaultValues:   make(map[string]tokenDefaultValue),
		NoticeTokenSets: make(map[string][]LifecycleNotice),
	}

	if err := db.QueryRow(`SELECT publication_id, current_snapshot_id FROM publication LIMIT 1`).
		Scan(&data.PublicationID, &data.SnapshotID); err != nil {
		return publicationData{}, fmt.Errorf("read publication metadata from %s: %w", sqlitePath, err)
	}

	tokenRows, err := db.Query(`SELECT DISTINCT source_name, subject_slug, category, lifecycle FROM tokens ORDER BY source_name`)
	if err != nil {
		return publicationData{}, fmt.Errorf("query tokens from %s: %w", sqlitePath, err)
	}
	defer tokenRows.Close()
	for tokenRows.Next() {
		var rec tokenRecord
		if err := tokenRows.Scan(&rec.SourceName, &rec.Subject, &rec.Category, &rec.Lifecycle); err != nil {
			return publicationData{}, fmt.Errorf("scan token row: %w", err)
		}
		if _, exists := data.Tokens[rec.SourceName]; !exists {
			data.TokensOrdered = append(data.TokensOrdered, rec.SourceName)
		}
		data.Tokens[rec.SourceName] = rec
		if strings.EqualFold(rec.Lifecycle, "deprecated") {
			data.DeprecatedSet[rec.SourceName] = true
		}
	}
	if err := tokenRows.Err(); err != nil {
		return publicationData{}, fmt.Errorf("iterate tokens: %w", err)
	}

	noticeRows, err := db.Query(`SELECT DISTINCT subject, subject_slug, state, message FROM lifecycle_notices ORDER BY subject, state, message`)
	if err != nil {
		return publicationData{}, fmt.Errorf("query lifecycle_notices from %s: %w", sqlitePath, err)
	}
	defer noticeRows.Close()
	for noticeRows.Next() {
		var n LifecycleNotice
		if err := noticeRows.Scan(&n.Subject, &n.SubjectSlug, &n.State, &n.Message); err != nil {
			return publicationData{}, fmt.Errorf("scan lifecycle notice: %w", err)
		}
		data.Notices[n.Subject] = append(data.Notices[n.Subject], n)
		if isDeprecatedNoticeState(n.State) {
			data.DeprecatedSet[n.Subject] = true
		}
	}
	if err := noticeRows.Err(); err != nil {
		return publicationData{}, fmt.Errorf("iterate lifecycle notices: %w", err)
	}

	valRows, err := db.Query(`
		SELECT source_name, value_json, references_json
		FROM token_values
		WHERE is_default_context = 1
		ORDER BY source_name`)
	if err != nil {
		return publicationData{}, fmt.Errorf("query default token_values from %s: %w", sqlitePath, err)
	}
	defer valRows.Close()
	for valRows.Next() {
		var name, valJSON, refJSON string
		if err := valRows.Scan(&name, &valJSON, &refJSON); err != nil {
			return publicationData{}, fmt.Errorf("scan default token value: %w", err)
		}
		if _, exists := data.DefaultValues[name]; !exists {
			data.DefaultValues[name] = tokenDefaultValue{
				ValueJSON:      valJSON,
				ReferencesJSON: refJSON,
				Summary:        summarizeTokenValue(valJSON, refJSON),
			}
		}
	}
	if err := valRows.Err(); err != nil {
		return publicationData{}, fmt.Errorf("iterate default token values: %w", err)
	}

	return data, nil
}

func isDeprecatedNoticeState(state string) bool {
	s := strings.ToLower(strings.TrimSpace(state))
	return s == "deprecated" || strings.Contains(s, "deprecat") || s == "not-recommended"
}

func summarizeTokenValue(valJSON, refJSON string) string {
	var refList []struct {
		Name string `json:"name"`
	}
	ref := ""
	if json.Unmarshal([]byte(refJSON), &refList) == nil && len(refList) > 0 && refList[0].Name != "" {
		ref = refList[0].Name
	}

	var decoded map[string]any
	if json.Unmarshal([]byte(valJSON), &decoded) != nil {
		return strings.TrimSpace(valJSON)
	}
	if len(decoded) == 0 {
		if ref != "" {
			return ref
		}
		return "{}"
	}
	valText := formatValueMap(decoded)
	if ref != "" && valText != "" && ref != valText {
		return fmt.Sprintf("%s (%s)", ref, valText)
	}
	if ref != "" {
		return ref
	}
	return valText
}

func formatValueMap(m map[string]any) string {
	if len(m) == 1 {
		for k, v := range m {
			switch k {
			case "length", "dimension":
				if dm, ok := v.(map[string]any); ok {
					unit, _ := dm["unit"].(string)
					unit = strings.ToLower(strings.ReplaceAll(unit, "DIPS", "dp"))
					if num, ok := dm["value"].(float64); ok {
						return fmt.Sprintf("%g%s", num, unit)
					}
					return fmt.Sprintf("0%s", unit)
				}
			case "color":
				if cm, ok := v.(map[string]any); ok {
					if cm["undefined"] == true {
						return "undefined"
					}
					r := colorChannel(cm["red"])
					g := colorChannel(cm["green"])
					b := colorChannel(cm["blue"])
					if a, ok := cm["alpha"].(float64); ok && a < 1 {
						return fmt.Sprintf("rgba(%d,%d,%d,%.2g)", r, g, b, a)
					}
					return fmt.Sprintf("#%02x%02x%02x", r, g, b)
				}
			case "numeric", "opacity", "elevation", "fontWeight", "fontTracking", "fontSize", "lineHeight":
				if num, ok := v.(float64); ok {
					return fmt.Sprintf("%g", num)
				}
			case "motionReference":
				if s, ok := v.(string); ok {
					return s
				}
			}
		}
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func colorChannel(v any) int {
	f, ok := v.(float64)
	if !ok {
		return 0
	}
	if f <= 1 {
		f *= 255
	}
	n := int(f + 0.5)
	if n < 0 {
		return 0
	}
	if n > 255 {
		return 255
	}
	return n
}
