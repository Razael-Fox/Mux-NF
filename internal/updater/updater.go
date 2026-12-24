// Package updater checks GitHub Releases for a newer Mux-NF build and replaces
// the running executable in place.
package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Razael-Fox/Mux-NF/internal/downloader"
	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

const (
	// Repo is the GitHub repository that publishes Mux-NF releases.
	Repo = "Razael-Fox/Mux-NF"

	userAgent = "mux-nf-updater"
)

// Asset is one downloadable file attached to a release.
type Asset struct {
	Name   string
	URL    string
	Size   int64
	Digest string // "sha256:<hex>" when GitHub provides it
}

// Release is a published Mux-NF release.
type Release struct {
	Tag    string
	Assets []Asset
}

// Result is the outcome of comparing the running version with the latest release.
type Result struct {
	Current    string
	Latest     string
	Asset      Asset
	Prerelease bool // the current build is a pre-release, so it tracks pre-releases
}

// UpdateAvailable reports whether Latest is newer than Current on the same
// channel. Pre-release tags end in a commit sha, which has no semver order, so
// a different pre-release of the same core version still counts as an update.
func (r Result) UpdateAvailable() bool {
	if !r.Prerelease {
		if IsPrerelease(r.Latest) {
			return false
		}
		return IsNewer(r.Current, r.Latest)
	}
	if !IsPrerelease(r.Latest) {
		return false
	}
	c, okC := parseSemver(r.Current)
	l, okL := parseSemver(r.Latest)
	if !okC || !okL {
		return normalizeVersion(r.Current) != normalizeVersion(r.Latest)
	}
	if cmp := compareCore(l, c); cmp != 0 {
		return cmp > 0
	}
	return !strings.EqualFold(strings.Join(l.pre, "."), strings.Join(c.pre, "."))
}

type releaseResponse struct {
	TagName     string `json:"tag_name"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	PublishedAt string `json:"published_at"`
	CreatedAt   string `json:"created_at"`
	Assets      []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
		Digest             string `json:"digest"`
	} `json:"assets"`
}

var (
	apiBase    = "https://api.github.com"
	httpClient = &http.Client{Timeout: 12 * time.Second}
)

// Latest fetches the newest release on the requested channel. Stable builds
// track the latest stable release; pre-release builds track the newest
// pre-release, skipping stable releases published in between.
func Latest(ctx context.Context, prerelease bool) (Release, error) {
	endpoint := apiBase + "/repos/" + Repo + "/releases/latest"
	if prerelease {
		endpoint = apiBase + "/repos/" + Repo + "/releases?per_page=10"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/vnd.github+json")
	if token := github.AuthToken(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("failed to reach GitHub: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Release{}, fmt.Errorf("failed to fetch latest release: %s (%d)", resp.Status, resp.StatusCode)
	}

	if prerelease {
		var list []releaseResponse
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return Release{}, fmt.Errorf("invalid release response: %w", err)
		}
		best := newestPrerelease(list)
		if best == nil {
			return Release{}, fmt.Errorf("no pre-release is available for %s", Repo)
		}
		return toRelease(*best)
	}

	var data releaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Release{}, fmt.Errorf("invalid release response: %w", err)
	}
	return toRelease(data)
}

// newestPrerelease picks the newest non-draft pre-release. The GitHub list
// order is not trusted (observed: an older beta returned first), so rank by
// semver core first, then publication time for same-core beta builds.
func newestPrerelease(list []releaseResponse) *releaseResponse {
	var best *releaseResponse
	for i := range list {
		data := &list[i]
		if !data.Prerelease || data.Draft {
			continue
		}
		if best == nil || prereleaseNewer(data, best) {
			best = data
		}
	}
	return best
}

func prereleaseNewer(a, b *releaseResponse) bool {
	as, aok := parseSemver(a.TagName)
	bs, bok := parseSemver(b.TagName)
	if aok && bok {
		if c := compareCore(as, bs); c != 0 {
			return c > 0
		}
	}
	return publishedAt(a).After(publishedAt(b))
}

func publishedAt(data *releaseResponse) time.Time {
	for _, raw := range []string{data.PublishedAt, data.CreatedAt} {
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			return t
		}
	}
	return time.Time{}
}

func toRelease(data releaseResponse) (Release, error) {
	if strings.TrimSpace(data.TagName) == "" {
		return Release{}, fmt.Errorf("release has no tag")
	}
	rel := Release{Tag: data.TagName}
	for _, a := range data.Assets {
		if a.Name == "" || a.BrowserDownloadURL == "" {
			continue
		}
		rel.Assets = append(rel.Assets, Asset{
			Name:   a.Name,
			URL:    a.BrowserDownloadURL,
			Size:   a.Size,
			Digest: a.Digest,
		})
	}
	return rel, nil
}

// AssetName is the release artifact that matches this host.
func AssetName(cfg platform.Config) string {
	if cfg.Platform == platform.Termux {
		return "mux-nf-termux-android-arm64"
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	return fmt.Sprintf("mux-nf-%s-%s%s", runtime.GOOS, runtime.GOARCH, ext)
}

// AssetFor picks the host artifact out of a release.
func AssetFor(rel Release, cfg platform.Config) (Asset, error) {
	name := AssetName(cfg)
	for _, a := range rel.Assets {
		if a.Name == name {
			return a, nil
		}
	}
	return Asset{}, fmt.Errorf("release %s has no %s asset", rel.Tag, name)
}

// Check fetches the latest release on the channel matching current and
// resolves the asset for this host.
func Check(ctx context.Context, cfg platform.Config, current string) (Result, error) {
	pre := IsPrerelease(current)
	rel, err := Latest(ctx, pre)
	if err != nil {
		return Result{}, err
	}
	asset, err := AssetFor(rel, cfg)
	if err != nil {
		return Result{}, err
	}
	return Result{Current: current, Latest: rel.Tag, Asset: asset, Prerelease: pre}, nil
}

// IsPrerelease reports whether a version string carries a pre-release suffix.
func IsPrerelease(raw string) bool {
	s, ok := parseSemver(raw)
	return ok && len(s.pre) > 0
}

func normalizeVersion(raw string) string {
	return strings.TrimPrefix(strings.TrimSpace(raw), "v")
}

// IsNewer reports whether latest is a newer version than current.
func IsNewer(current, latest string) bool {
	c, ok := parseSemver(current)
	if !ok {
		return false
	}
	l, ok := parseSemver(latest)
	if !ok {
		return false
	}
	return compareSemver(l, c) > 0
}

type semver struct {
	core [3]int
	pre  []string
}

func parseSemver(raw string) (semver, bool) {
	v := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	var pre []string
	if i := strings.IndexByte(v, '-'); i >= 0 {
		pre = strings.Split(v[i+1:], ".")
		v = v[:i]
		if len(pre) == 0 || pre[0] == "" {
			return semver{}, false
		}
	}

	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	var s semver
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return semver{}, false
		}
		s.core[i] = n
	}
	s.pre = pre
	return s, true
}

func compareSemver(a, b semver) int {
	if c := compareCore(a, b); c != 0 {
		return c
	}
	switch {
	case len(a.pre) == 0 && len(b.pre) == 0:
		return 0
	case len(a.pre) == 0:
		return 1 // 1.0.0 > 1.0.0-beta
	case len(b.pre) == 0:
		return -1
	}
	for i := 0; i < len(a.pre) && i < len(b.pre); i++ {
		if c := compareIdentifier(a.pre[i], b.pre[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(a.pre) < len(b.pre):
		return -1
	case len(a.pre) > len(b.pre):
		return 1
	}
	return 0
}

func compareCore(a, b semver) int {
	for i := range a.core {
		if a.core[i] != b.core[i] {
			if a.core[i] < b.core[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func compareIdentifier(a, b string) int {
	an, aErr := strconv.Atoi(a)
	bn, bErr := strconv.Atoi(b)
	switch {
	case aErr == nil && bErr == nil:
		switch {
		case an < bn:
			return -1
		case an > bn:
			return 1
		}
		return 0
	case aErr == nil:
		return -1 // numeric identifiers sort before alphanumeric ones
	case bErr == nil:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

// SelfPath returns the resolved path of the running executable, following
// symlinks so an update replaces the real binary rather than the link.
func SelfPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

// Apply downloads asset and atomically replaces exePath with it.
//
// The download goes to a temporary file beside the executable, is verified
// against the release digest when available, and only then is renamed over the
// old binary. A running process keeps its old inode, so this is safe on Unix.
func Apply(ctx context.Context, asset Asset, exePath string, onProgress downloader.ProgressFunc) error {
	if runtime.GOOS == "windows" {
		return fmt.Errorf("self-update is not supported on Windows; reinstall with install.sh")
	}
	if exePath == "" || asset.URL == "" {
		return fmt.Errorf("update needs an executable path and a download URL")
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	if base := filepath.Base(exePath); !strings.HasPrefix(base, "mux-nf") {
		return fmt.Errorf("refusing to replace %q: not a mux-nf binary", exePath)
	}

	info, err := os.Stat(exePath)
	if err != nil {
		return fmt.Errorf("cannot inspect current executable: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", exePath)
	}

	tmpPath := filepath.Join(filepath.Dir(exePath), "."+filepath.Base(exePath)+".update")
	defer os.Remove(tmpPath)

	if err := downloader.Download(ctx, asset.URL, tmpPath, onProgress); err != nil {
		return err
	}
	if asset.Size > 0 {
		if st, err := os.Stat(tmpPath); err == nil && st.Size() != asset.Size {
			return fmt.Errorf("downloaded size mismatch: got %d bytes, want %d", st.Size(), asset.Size)
		}
	}
	if err := verifyDigest(tmpPath, asset.Digest); err != nil {
		return err
	}

	perm := info.Mode().Perm() | 0o100 // keep the install's mode, ensure owner exec
	if err := os.Chmod(tmpPath, perm); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, exePath); err != nil {
		return fmt.Errorf("could not replace %s: %w (reinstall with install.sh)", exePath, err)
	}
	return nil
}

// verifyDigest checks a sha256 digest ("sha256:<hex>") when GitHub provides one.
func verifyDigest(path, digest string) error {
	algo, want, ok := strings.Cut(digest, ":")
	if !ok || algo != "sha256" || want == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("downloaded file checksum mismatch (expected %s, got %s)", want, got)
	}
	return nil
}
