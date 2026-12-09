package github

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestListCachedFiltersAndSorts(t *testing.T) {
	dir := t.TempDir()
	files := []string{"JetBrainsMono.zip", "FiraCode.zip", "notes.txt"}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir.zip"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := ListCached(dir)
	if err != nil {
		t.Fatalf("ListCached failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 cached zips, got %d", len(got))
	}
	if got[0].Name != "FiraCode.zip" || got[1].Name != "JetBrainsMono.zip" {
		t.Fatalf("unexpected order/items: %+v", got)
	}
	if !got[0].IsCached || !got[1].IsCached {
		t.Fatalf("expected IsCached=true on cached entries")
	}
}

func TestParseExpandedAssets(t *testing.T) {
	body := []byte(`
		<a href="/ryanoasis/nerd-fonts/releases/download/v3.5.1/JetBrainsMono.zip">JetBrainsMono.zip</a>
		<a href="/ryanoasis/nerd-fonts/releases/download/v3.5.1/FiraCode.zip">FiraCode.zip</a>
		<a href="/ryanoasis/nerd-fonts/releases/download/v3.5.1/FiraCode.zip">duplicate</a>
		<a href="/ryanoasis/nerd-fonts/releases/download/v3.5.1/SourceCodePro.tar.xz">not a zip</a>
		<a href="/ryanoasis/nerd-fonts/releases/download/v3.5.1/notes.txt">not a zip</a>
	`)

	got := parseExpandedAssets(body)
	if len(got) != 2 {
		t.Fatalf("expected 2 assets, got %d: %+v", len(got), got)
	}
	if got[0].Name != "FiraCode.zip" || got[1].Name != "JetBrainsMono.zip" {
		t.Fatalf("unexpected order/items: %+v", got)
	}
	wantURL := "https://github.com/ryanoasis/nerd-fonts/releases/download/v3.5.1/JetBrainsMono.zip"
	if got[1].DownloadURL != wantURL {
		t.Fatalf("expected absolute download URL %q, got %q", wantURL, got[1].DownloadURL)
	}
}

func TestParseExpandedAssetsEmpty(t *testing.T) {
	if got := parseExpandedAssets([]byte("<html>no assets</html>")); len(got) != 0 {
		t.Fatalf("expected no assets, got %+v", got)
	}
}

func TestAPIStatusErrorRateLimited(t *testing.T) {
	resp := &http.Response{
		Status:     "403 Forbidden",
		StatusCode: http.StatusForbidden,
		Header:     http.Header{},
	}
	resp.Header.Set("X-RateLimit-Reset", "1796104975")

	err := apiStatusError(resp)
	msg := err.Error()
	if !strings.Contains(msg, "rate limit exceeded") {
		t.Fatalf("expected rate limit message, got %q", msg)
	}
	if !strings.Contains(msg, "GITHUB_TOKEN") {
		t.Fatalf("expected token hint, got %q", msg)
	}
}

func TestAPIStatusErrorOther(t *testing.T) {
	resp := &http.Response{
		Status:     "404 Not Found",
		StatusCode: http.StatusNotFound,
		Header:     http.Header{},
	}
	msg := apiStatusError(resp).Error()
	if !strings.Contains(msg, "404") {
		t.Fatalf("expected status in message, got %q", msg)
	}
}

func TestAuthTokenPrefersEnvironment(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "env-token")
	t.Setenv("GH_TOKEN", "secondary-token")
	if got := AuthToken(); got != "env-token" {
		t.Fatalf("expected GITHUB_TOKEN to win, got %q", got)
	}
}

func TestAuthTokenFallsBackToGHCLI(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake gh script requires a POSIX shell")
	}

	binDir := t.TempDir()
	script := filepath.Join(binDir, "gh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho ghs_from_cli\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GH_TOKEN", "")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	ghTokenOnce = sync.Once{}
	ghToken = ""
	t.Cleanup(func() {
		ghTokenOnce = sync.Once{}
		ghToken = ""
	})

	if got := AuthToken(); got != "ghs_from_cli" {
		t.Fatalf("expected token from gh CLI, got %q", got)
	}
}

func TestAuthTokenNoGHCLI(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GH_TOKEN", "")
	t.Setenv("PATH", t.TempDir())

	ghTokenOnce = sync.Once{}
	ghToken = ""
	t.Cleanup(func() {
		ghTokenOnce = sync.Once{}
		ghToken = ""
	})

	if got := AuthToken(); got != "" {
		t.Fatalf("expected empty token when gh is missing, got %q", got)
	}
}
