package output

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ffuf/ffuf/v2/pkg/ffuf"
)

func TestWriteMarkdownDoesNotHTMLEscapeFields(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cfg := ffuf.NewConfig(ctx, cancel)
	results := []ffuf.Result{
		{
			Input:            map[string][]byte{"FUZZ": []byte("admin")},
			Url:              "http://example.com/?a=1&b=2",
			RedirectLocation: "http://example.com/<redir>",
			StatusCode:       200,
			ContentType:      "text/html",
			Duration:         time.Duration(123),
		},
	}
	fname := "test_output.md"
	defer os.Remove(fname)
	if err := writeMarkdown(fname, &cfg, results); err != nil {
		t.Fatalf("writeMarkdown failed: %v", err)
	}
	data, err := os.ReadFile(fname)
	if err != nil {
		t.Fatalf("failed to read markdown output: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "http://example.com/?a=1&b=2") {
		t.Errorf("expected literal URL with '&' in markdown output, got corrupted output:\n%s", content)
	}
	if !strings.Contains(content, "http://example.com/<redir>") {
		t.Errorf("expected literal redirect location with '<' and '>' in markdown output, got corrupted output:\n%s", content)
	}
	if strings.Contains(content, "&amp;") || strings.Contains(content, "&lt;") || strings.Contains(content, "&gt;") {
		t.Errorf("markdown output was HTML-escaped, it should be plain text:\n%s", content)
	}
}
