package runner

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ffuf/ffuf/v2/pkg/ffuf"
)

// With -r, a redirect to a host that cannot be reached (here: connection
// refused, standing in for the unresolvable vhost in issue #809) used to lose
// the whole result: client.Do returned only an error, so a response the server
// did send was never reported. The last redirect response must be returned
// instead, so matchers see its status and Location header.
func TestExecute_RedirectToUnreachableHostReportsRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://127.0.0.1:1/somepath/")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	runner, req := runnerWithConfig(t, srv.URL+"/", func(c *ffuf.Config) {
		c.FollowRedirects = true
	})
	resp, err := runner.Execute(&req)
	if err != nil {
		t.Fatalf("execute: %v, want the 302 response reported instead of an error", err)
	}
	if resp.StatusCode != http.StatusFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusFound)
	}
	if got := resp.GetRedirectLocation(false); got != "http://127.0.0.1:1/somepath/" {
		t.Errorf("redirect location = %q, want %q", got, "http://127.0.0.1:1/somepath/")
	}
}

// A redirect chain that ends at a reachable target must still be followed to
// the final response, exactly as before.
func TestExecute_RedirectToReachableHostStillFollowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/target" {
			_, _ = w.Write([]byte("success"))
			return
		}
		http.Redirect(w, r, "/target", http.StatusFound)
	}))
	defer srv.Close()

	runner, req := runnerWithConfig(t, srv.URL+"/", func(c *ffuf.Config) {
		c.FollowRedirects = true
	})
	resp, err := runner.Execute(&req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if string(resp.Data) != "success" {
		t.Errorf("body = %q, want %q", resp.Data, "success")
	}
}

// A failure before any response was received is still an error: there is no
// redirect response to report.
func TestExecute_UnreachableHostWithoutRedirectStillErrors(t *testing.T) {
	runner, req := runnerWithConfig(t, "http://127.0.0.1:1/", func(c *ffuf.Config) {
		c.FollowRedirects = true
	})
	if _, err := runner.Execute(&req); err == nil {
		t.Fatal("execute to an unreachable host returned no error")
	}
}

// A redirect loop hits the same 10-redirect limit net/http applies by
// default, and the last redirect response is reported rather than dropped.
func TestExecute_RedirectLoopReportsLastRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/loop", http.StatusFound)
	}))
	defer srv.Close()

	runner, req := runnerWithConfig(t, srv.URL+"/loop", func(c *ffuf.Config) {
		c.FollowRedirects = true
	})
	resp, err := runner.Execute(&req)
	if err != nil {
		t.Fatalf("execute: %v, want the last 302 reported instead of an error", err)
	}
	if resp.StatusCode != http.StatusFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusFound)
	}
}

// Without -r the redirect response itself is the result, unchanged.
func TestExecute_RedirectNotFollowedByDefault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://127.0.0.1:1/somepath/")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	runner, req := runnerWithConfig(t, srv.URL+"/", nil)
	resp, err := runner.Execute(&req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if resp.StatusCode != http.StatusFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusFound)
	}
}
