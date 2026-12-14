package runner

import (
	"testing"

	"github.com/ffuf/ffuf/v2/pkg/ffuf"
)

func TestPrepareLongestKeywordFirst(t *testing.T) {
	conf := ffuf.NewConfig(t.Context(), func() {})
	r := NewSimpleRunner(&conf, false)
	basereq := &ffuf.Request{
		Method: "POST",
		Url:    "FUZZURL/FUZZWORDS?fallback=FUZZ",
		Headers: map[string]string{
			"X-Target": "FUZZURL/FUZZWORDS",
		},
		Data: []byte("url=FUZZURL&word=FUZZWORDS&k=FUZZ"),
	}
	input := map[string][]byte{
		"FUZZ":      []byte("probe123"),
		"FUZZURL":   []byte("https://example.com"),
		"FUZZWORDS": []byte("admin"),
	}

	for i := 0; i < 50; i++ {
		req, err := r.Prepare(input, basereq)
		if err != nil {
			t.Fatalf("Prepare failed: %v", err)
		}
		wantURL := "https://example.com/admin?fallback=probe123"
		if req.Url != wantURL {
			t.Fatalf("iteration %d: got URL %q, want %q", i, req.Url, wantURL)
		}
		if got := req.Headers["X-Target"]; got != "https://example.com/admin" {
			t.Fatalf("iteration %d: got header %q, want %q", i, got, "https://example.com/admin")
		}
		wantBody := "url=https://example.com&word=admin&k=probe123"
		if string(req.Data) != wantBody {
			t.Fatalf("iteration %d: got body %q, want %q", i, string(req.Data), wantBody)
		}
	}
}
