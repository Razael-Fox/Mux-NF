package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

func TestIsNewer(t *testing.T) {
	tests := []struct {
		current, latest string
		want            bool
	}{
		{"2.2.0", "2.3.0", true},
		{"2.2.0", "v2.3.0", true},
		{"v2.2.0", "2.2.1", true},
		{"2.2.0", "2.2.0", false},
		{"2.3.0", "2.2.9", false},
		{"2.2.0-beta.1", "2.2.0", true},
		{"2.2.0", "2.2.0-beta.1", false},
		{"2.2.0-beta.2", "2.2.0-beta.10", true},
		{"dev", "2.3.0", false},
		{"2.2.0", "not-a-version", false},
	}
	for _, tt := range tests {
		if got := IsNewer(tt.current, tt.latest); got != tt.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", tt.current, tt.latest, got, tt.want)
		}
	}
}

func TestAssetName(t *testing.T) {
	termux := AssetName(platform.Config{Platform: platform.Termux})
	if termux != "mux-nf-termux-android-arm64" {
		t.Fatalf("termux asset = %q", termux)
	}

	host := AssetName(platform.Config{Platform: platform.Linux})
	want := "mux-nf-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		want += ".exe"
	}
	if host != want {
		t.Fatalf("host asset = %q, want %q", host, want)
	}
}

func TestAssetFor(t *testing.T) {
	rel := Release{Tag: "v2.3.0", Assets: []Asset{
		{Name: "mux-nf-termux-android-arm64", URL: "https://example.test/termux"},
		{Name: "mux-nf-" + runtime.GOOS + "-" + runtime.GOARCH, URL: "https://example.test/host"},
	}}

	got, err := AssetFor(rel, platform.Config{Platform: platform.Termux})
	if err != nil || got.URL != "https://example.test/termux" {
		t.Fatalf("termux asset = %+v, err = %v", got, err)
	}

	if _, err := AssetFor(Release{Tag: "v2.3.0"}, platform.Config{Platform: platform.Termux}); err == nil {
		t.Fatal("expected an error when the release has no matching asset")
	}
}

func TestLatestParsesRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/"+Repo+"/releases/latest" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v2.3.0",
			"assets": []map[string]any{{
				"name":                 "mux-nf-linux-amd64",
				"browser_download_url": "https://example.test/mux-nf-linux-amd64",
				"size":                 42,
				"digest":               "sha256:abc",
			}},
		})
	}))
	defer srv.Close()

	old := apiBase
	apiBase = srv.URL
	t.Cleanup(func() { apiBase = old })

	rel, err := Latest(context.Background(), false)
	if err != nil {
		t.Fatalf("Latest failed: %v", err)
	}
	if rel.Tag != "v2.3.0" || len(rel.Assets) != 1 {
		t.Fatalf("unexpected release: %+v", rel)
	}
	if a := rel.Assets[0]; a.Name != "mux-nf-linux-amd64" || a.Size != 42 || a.Digest != "sha256:abc" {
		t.Fatalf("unexpected asset: %+v", a)
	}
}

func TestLatestReportsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer srv.Close()

	old := apiBase
	apiBase = srv.URL
	t.Cleanup(func() { apiBase = old })

	if _, err := Latest(context.Background(), false); err == nil {
		t.Fatal("expected an error for a 403 response")
	}
}

func TestLatestPrereleaseSkipsStable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/"+Repo+"/releases" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"tag_name": "v2.3.0", "prerelease": false},
			{"tag_name": "v2.3.0-beta.abc1234", "prerelease": true},
			{"tag_name": "v2.2.9-beta.old", "prerelease": true},
		})
	}))
	defer srv.Close()

	old := apiBase
	apiBase = srv.URL
	t.Cleanup(func() { apiBase = old })

	rel, err := Latest(context.Background(), true)
	if err != nil {
		t.Fatalf("Latest failed: %v", err)
	}
	if rel.Tag != "v2.3.0-beta.abc1234" {
		t.Fatalf("prerelease tag = %q", rel.Tag)
	}
}

// Regression: the GitHub releases list is not reliably newest-first
// (observed: v2.6.0-beta.f68a750 returned before newer betas), so Latest
// must rank pre-releases itself instead of taking the first one.
func TestLatestPrereleasePicksNewestNotFirst(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"tag_name": "v2.6.0-beta.f68a750", "prerelease": true, "published_at": "2026-12-11T06:25:24Z"},
			{"tag_name": "v2.6.0-beta.1929dd3", "prerelease": true, "published_at": "2026-12-11T16:58:36Z"},
			{"tag_name": "v2.5.0", "prerelease": false, "published_at": "2026-12-11T06:04:52Z"},
			{"tag_name": "v2.6.0-beta.aab9ad1", "prerelease": true, "published_at": "2026-12-11T16:04:25Z"},
		})
	}))
	defer srv.Close()

	old := apiBase
	apiBase = srv.URL
	t.Cleanup(func() { apiBase = old })

	rel, err := Latest(context.Background(), true)
	if err != nil {
		t.Fatalf("Latest failed: %v", err)
	}
	if rel.Tag != "v2.6.0-beta.1929dd3" {
		t.Fatalf("prerelease tag = %q, want newest published v2.6.0-beta.1929dd3", rel.Tag)
	}

	// On the newest beta there is no update (no downgrade loop).
	res := Result{Current: "v2.6.0-beta.1929dd3", Latest: rel.Tag, Prerelease: true}
	if res.UpdateAvailable() {
		t.Fatal("newest beta reports an update available")
	}
	// On the stale beta the newest is an update.
	res = Result{Current: "v2.6.0-beta.f68a750", Latest: rel.Tag, Prerelease: true}
	if !res.UpdateAvailable() {
		t.Fatal("stale beta does not see the newest beta as an update")
	}
}

func TestIsPrerelease(t *testing.T) {
	for _, v := range []string{"2.3.0-beta.abc", "v2.3.0-rc.1", "2.3.0-beta.1+build"} {
		if !IsPrerelease(v) {
			t.Errorf("IsPrerelease(%q) = false", v)
		}
	}
	for _, v := range []string{"2.3.0", "v2.3.0", "dev"} {
		if IsPrerelease(v) {
			t.Errorf("IsPrerelease(%q) = true", v)
		}
	}
}

func TestUpdateAvailableFollowsChannel(t *testing.T) {
	tests := []struct {
		name string
		res  Result
		want bool
	}{
		{"stable to stable newer", Result{Current: "2.2.0", Latest: "v2.3.0"}, true},
		{"stable ignores prerelease", Result{Current: "2.2.0", Latest: "v2.3.0-beta.abc"}, false},
		{"prerelease to newer prerelease", Result{Current: "2.3.0-beta.abc", Latest: "v2.3.0-beta.def", Prerelease: true}, true},
		{"prerelease ignores stable", Result{Current: "2.3.0-beta.abc", Latest: "v2.3.0", Prerelease: true}, false},
		{"prerelease older core", Result{Current: "2.3.0-beta.abc", Latest: "v2.2.0-beta.zzz", Prerelease: true}, false},
		{"prerelease same tag", Result{Current: "2.3.0-beta.abc", Latest: "v2.3.0-beta.abc", Prerelease: true}, false},
		{"prerelease newer core", Result{Current: "2.3.0-beta.abc", Latest: "v2.4.0-beta.abc", Prerelease: true}, true},
	}
	for _, tt := range tests {
		if got := tt.res.UpdateAvailable(); got != tt.want {
			t.Errorf("%s: UpdateAvailable() = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestApplyReplacesExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("self-update is not supported on Windows")
	}

	payload := []byte("#!/bin/sh\necho updated\n")
	sum := sha256.Sum256(payload)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dir := t.TempDir()
	exe := filepath.Join(dir, "mux-nf")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	asset := Asset{
		Name:   "mux-nf-test",
		URL:    srv.URL,
		Size:   int64(len(payload)),
		Digest: "sha256:" + hex.EncodeToString(sum[:]),
	}
	if err := Apply(context.Background(), asset, exe, nil); err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	got, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("executable content = %q, want %q", got, payload)
	}
	if info, err := os.Stat(exe); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("updated binary is not owner-executable: %v %v", info, err)
	}
}

func TestApplyRejectsChecksumMismatch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("self-update is not supported on Windows")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("tampered"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	exe := filepath.Join(dir, "mux-nf")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	asset := Asset{URL: srv.URL, Digest: "sha256:" + hex.EncodeToString(make([]byte, 32))}
	if err := Apply(context.Background(), asset, exe, nil); err == nil {
		t.Fatal("expected a checksum error")
	}
	if got, _ := os.ReadFile(exe); string(got) != "old" {
		t.Fatalf("executable was replaced despite the checksum mismatch: %q", got)
	}
}

func TestApplyRefusesForeignBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("self-update is not supported on Windows")
	}
	exe := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), Asset{URL: "https://example.test/x"}, exe, nil); err == nil {
		t.Fatal("expected a refusal for a non mux-nf executable")
	}
}
