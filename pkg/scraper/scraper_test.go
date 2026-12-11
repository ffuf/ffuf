package scraper

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ffuf/ffuf/v2/pkg/ffuf"
)

// TestFromDir_UsesDirnameNotGlobal proves FromDir enumerates the directory it is
// given rather than the package-global ffuf.SCRAPERDIR. Before the fix it read the
// global for the directory listing while opening the entries relative to dirname,
// so a valid dirname combined with a missing global still errored.
func TestFromDir_UsesDirnameNotGlobal(t *testing.T) {
	orig := ffuf.SCRAPERDIR
	defer func() { ffuf.SCRAPERDIR = orig }()

	valid := t.TempDir() // exists, empty
	ffuf.SCRAPERDIR = filepath.Join(t.TempDir(), "does-not-exist")

	_, errs := FromDir(valid, "all")
	if errs.ErrorOrNil() != nil {
		t.Errorf("FromDir should read its dirname argument (a valid dir), not the global (missing): %v", errs.ErrorOrNil())
	}
}

func TestAppendFromFile_PreservesEarlierInitErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")
	content := `{
  "groupname": "test",
  "active": true,
  "rules": [
    {"name": "bad", "type": "regexp", "rule": "[unclosed", "target": "body"},
    {"name": "good", "type": "regexp", "rule": "token=([a-z]+)", "target": "body"}
  ]
}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	s := &Scraper{}
	err := s.AppendFromFile(path)
	if err == nil {
		t.Fatal("expected AppendFromFile to return an error when an earlier rule fails to compile, got nil")
	}
	if len(s.Rules) != 1 || s.Rules[0].Name != "good" {
		t.Fatalf("expected valid rule to be appended despite earlier invalid rule, got %+v", s.Rules)
	}
}
