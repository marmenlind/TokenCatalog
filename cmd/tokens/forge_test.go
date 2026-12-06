package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunForgeAuditCommand(t *testing.T) {
	if err := runForge([]string{"--help"}); err != nil {
		t.Fatalf("runForge(--help) error = %v", err)
	}
	if err := runForge([]string{"audit", "--help"}); err != nil {
		t.Fatalf("runForge(audit --help) error = %v", err)
	}
	if err := runForge([]string{"audit", "--section", "invalid"}); err == nil {
		t.Fatal("expected error for invalid section")
	}

	// Verify JSON export against the repository if published/tokens.sqlite exists.
	repoRoot := filepath.Join("..", "..")
	pubDir := filepath.Join(repoRoot, "published")
	if _, err := os.Stat(filepath.Join(pubDir, "tokens.sqlite")); err != nil {
		t.Skip("published/tokens.sqlite not present")
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(repoRoot); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	outFile := filepath.Join(t.TempDir(), "audit.json")
	if err := runForge([]string{"audit", "--published", "published", "--component", "chips", "--output", outFile}); err != nil {
		t.Fatalf("runForge(audit) error = %v", err)
	}
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Publication     string `json:"publication"`
		ComponentFilter string `json:"componentFilter"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON written to %s: %v", outFile, err)
	}
	if decoded.Publication == "" || !strings.EqualFold(decoded.ComponentFilter, "chips") {
		t.Fatalf("unexpected decoded audit output: %+v", decoded)
	}
}
