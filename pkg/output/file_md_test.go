package output

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ffuf/ffuf/v2/pkg/ffuf"
)

func TestWriteMarkdownDoesNotLeakFFUFHash(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "report.md")
	config := &ffuf.Config{
		CommandLine: "ffuf -u http://example.com/FUZZ -w words.txt",
		InputProviders: []ffuf.InputProviderConfig{
			{Keyword: "FUZZ"},
		},
	}
	results := []ffuf.Result{
		{
			Input: map[string][]byte{
				"FUZZ":     []byte("first"),
				"FFUFHASH": []byte("hash-one"),
			},
			Position:   1,
			StatusCode: 200,
			Url:        "http://example.com/first",
		},
		{
			Input: map[string][]byte{
				"FUZZ": []byte("second"),
			},
			Position:   2,
			StatusCode: 200,
			Url:        "http://example.com/second",
		},
	}

	if err := writeMarkdown(outPath, config, results); err != nil {
		t.Fatalf("writeMarkdown returned error: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed to read generated report: %v", err)
	}

	lines := strings.Split(string(data), "\n")
	var firstLine, secondLine string
	for _, line := range lines {
		if strings.Contains(line, "http://example.com/first") {
			firstLine = line
		}
		if strings.Contains(line, "http://example.com/second") {
			secondLine = line
		}
	}

	if !strings.Contains(firstLine, "hash-one") {
		t.Fatalf("expected first result line to contain %q, got: %s", "hash-one", firstLine)
	}
	if strings.Contains(secondLine, "hash-one") {
		t.Fatalf("expected second result line not to inherit stale FFUFHASH %q, got: %s", "hash-one", secondLine)
	}
}
