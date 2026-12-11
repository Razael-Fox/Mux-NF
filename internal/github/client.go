package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// LatestReleaseAPI is the GitHub API endpoint for Nerd Fonts releases.
	LatestReleaseAPI = "https://api.github.com/repos/ryanoasis/nerd-fonts/releases/latest"
	// DirectDownloadBase is used when restoring fonts from backup without querying the API.
	DirectDownloadBase = "https://github.com/ryanoasis/nerd-fonts/releases/latest/download/"

	// latestReleasePage redirects to the current release tag. It is a normal web page,
	// so it is not subject to the GitHub API rate limit.
	latestReleasePage = "https://github.com/ryanoasis/nerd-fonts/releases/latest"
	// expandedAssetsURL is the HTML fragment GitHub uses to render a release's asset list.
	expandedAssetsURL = "https://github.com/ryanoasis/nerd-fonts/releases/expanded_assets/"
	githubBase        = "https://github.com"

	userAgent = "mux-nf/2.0.0"

	// maxAssetsPageBytes caps how much HTML we buffer from the fallback page.
	maxAssetsPageBytes = 4 << 20
)

// assetZipHrefRE matches download links to .zip release assets in GitHub's HTML.
var assetZipHrefRE = regexp.MustCompile(`href="([^"]*/releases/download/[^"]+\.zip)"`)

// FontAsset represents a downloadable Nerd Font archive.
type FontAsset struct {
	Name        string
	DownloadURL string
	Size        int64
	IsCached    bool
}

// FetchResult holds the fetched assets and whether offline fallback was used.
type FetchResult struct {
	Assets  []FontAsset
	Offline bool
}

type releaseResponse struct {
	Assets []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	} `json:"assets"`
}

var httpClient = &http.Client{
	Timeout: 12 * time.Second,
}

// pageClient fetches the lightweight HTML fallback when the API is unavailable.
var pageClient = &http.Client{
	Timeout: 8 * time.Second,
}

var probeClient = &http.Client{
	Timeout: 3 * time.Second,
	Transport: &http.Transport{
		DisableKeepAlives: true,
		DialContext: (&net.Dialer{
			Timeout: 2500 * time.Millisecond,
		}).DialContext,
	},
}

// CheckOnline performs a fresh lightweight HEAD check to GitHub API without double DNS lookup
// or reusing stale keep-alive connections.
func CheckOnline(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, "https://api.github.com", nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := probeClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

// FetchFonts fetches the latest Nerd Fonts zip assets from GitHub Releases.
//
// The GitHub REST API enforces a small hourly quota (60 requests/hour) for
// unauthenticated clients, which is easily exhausted on shared/cloud IPs.
// When that happens (or any API error occurs) the release page HTML is used as
// a quota-free fallback, and finally locally cached zips are returned in
// offline mode. Set GITHUB_TOKEN (or GH_TOKEN) to authenticate API requests and
// raise the limit.
func FetchFonts(ctx context.Context, cacheDir string) (FetchResult, error) {
	assets, apiErr := fetchAssetsFromAPI(ctx, cacheDir)
	if apiErr == nil {
		return FetchResult{Assets: assets, Offline: false}, nil
	}

	pageAssets, pageErr := fetchAssetsFromReleasePage(ctx, cacheDir)
	if pageErr == nil && len(pageAssets) > 0 {
		return FetchResult{Assets: pageAssets, Offline: false}, nil
	}

	cached, cacheErr := ListCached(cacheDir)
	if cacheErr == nil && len(cached) > 0 {
		return FetchResult{Assets: cached, Offline: true}, nil
	}

	return FetchResult{}, apiErr
}

func fetchAssetsFromAPI(ctx context.Context, cacheDir string) ([]FontAsset, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, LatestReleaseAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	if token := AuthToken(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch font release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, apiStatusError(resp)
	}

	var data releaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("invalid response from GitHub API: %w", err)
	}

	assets := make([]FontAsset, 0, len(data.Assets))
	for _, a := range data.Assets {
		if a.Name == "" || !strings.HasSuffix(strings.ToLower(a.Name), ".zip") {
			continue
		}
		assets = append(assets, FontAsset{
			Name:        a.Name,
			DownloadURL: a.BrowserDownloadURL,
			Size:        a.Size,
			IsCached:    isCached(cacheDir, a.Name),
		})
	}

	return assets, nil
}

// fetchAssetsFromReleasePage reads the release asset list from GitHub's HTML.
// It performs no API calls, so it keeps working after the API quota is spent.
func fetchAssetsFromReleasePage(ctx context.Context, cacheDir string) ([]FontAsset, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestReleasePage, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := pageClient.Do(req)
	if err != nil {
		return nil, err
	}
	// The redirect target contains the tag; the page body itself is not needed.
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("release page returned %s", resp.Status)
	}

	tag := path.Base(resp.Request.URL.Path)
	if tag == "" || tag == "." || tag == "/" || tag == "latest" || tag == "releases" {
		return nil, errors.New("could not resolve latest Nerd Fonts release tag")
	}

	assetReq, err := http.NewRequestWithContext(ctx, http.MethodGet, expandedAssetsURL+url.PathEscape(tag), nil)
	if err != nil {
		return nil, err
	}
	assetReq.Header.Set("User-Agent", userAgent)
	assetReq.Header.Set("Accept", "text/html")

	assetResp, err := pageClient.Do(assetReq)
	if err != nil {
		return nil, err
	}
	defer assetResp.Body.Close()

	if assetResp.StatusCode < 200 || assetResp.StatusCode >= 300 {
		return nil, fmt.Errorf("release assets page returned %s", assetResp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(assetResp.Body, maxAssetsPageBytes))
	if err != nil {
		return nil, err
	}

	assets := parseExpandedAssets(body)
	for i := range assets {
		assets[i].IsCached = isCached(cacheDir, assets[i].Name)
	}
	return assets, nil
}

// parseExpandedAssets extracts unique .zip download links from a GitHub
// release asset-list HTML fragment.
func parseExpandedAssets(body []byte) []FontAsset {
	matches := assetZipHrefRE.FindAllSubmatch(body, -1)
	base, _ := url.Parse(githubBase)

	seen := make(map[string]struct{}, len(matches))
	assets := make([]FontAsset, 0, len(matches))
	for _, m := range matches {
		href := string(m[1])
		ref, err := url.Parse(href)
		if err != nil {
			continue
		}
		abs := ref
		if !ref.IsAbs() && base != nil {
			abs = base.ResolveReference(ref)
		}
		name := path.Base(abs.Path)
		if name == "" || name == "." || name == "/" || !strings.HasSuffix(strings.ToLower(name), ".zip") {
			continue
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		assets = append(assets, FontAsset{
			Name:        name,
			DownloadURL: abs.String(),
		})
	}

	sort.Slice(assets, func(i, j int) bool {
		return strings.ToLower(assets[i].Name) < strings.ToLower(assets[j].Name)
	})
	return assets
}

// AuthToken resolves a GitHub token from the environment or the GitHub CLI.
//
// Priority:
//  1. GITHUB_TOKEN
//  2. GH_TOKEN
//  3. `gh auth token` (if the GitHub CLI is installed and logged in)
//
// The CLI lookup is cached for the lifetime of the process so we never spawn
// `gh` more than once per run.
func AuthToken() string {
	for _, key := range []string{"GITHUB_TOKEN", "GH_TOKEN"} {
		if token := strings.TrimSpace(os.Getenv(key)); token != "" {
			return token
		}
	}
	ghTokenOnce.Do(func() {
		ghToken = tokenFromGHCLI()
	})
	return ghToken
}

var (
	ghTokenOnce sync.Once
	ghToken     string
)

// tokenFromGHCLI asks the GitHub CLI for the current user's token.
func tokenFromGHCLI() string {
	ghPath, err := exec.LookPath("gh")
	if err != nil {
		return ""
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, ghPath, "auth", "token").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// apiStatusError builds a helpful error for a failed GitHub API response.
func apiStatusError(resp *http.Response) error {
	if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusTooManyRequests {
		return fmt.Errorf("failed to fetch font release: %s (%d)", resp.Status, resp.StatusCode)
	}

	msg := fmt.Sprintf("failed to fetch font release: GitHub API rate limit exceeded (%s)", resp.Status)
	if resetUnix, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil && resetUnix > 0 {
		reset := time.Unix(resetUnix, 0)
		msg += "; resets at " + reset.Local().Format("15:04")
	} else if secs := resp.Header.Get("Retry-After"); secs != "" {
		msg += "; retry after " + secs + "s"
	}
	msg += ". Set GITHUB_TOKEN or run 'gh auth login' to raise the limit"
	return errors.New(msg)
}

func isCached(cacheDir, name string) bool {
	if cacheDir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(cacheDir, name))
	return err == nil
}

// ListCached returns all .zip font archives currently present in cacheDir.
func ListCached(cacheDir string) ([]FontAsset, error) {
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	assets := make([]FontAsset, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".zip") {
			continue
		}
		var size int64
		if info, infoErr := entry.Info(); infoErr == nil {
			size = info.Size()
		}
		assets = append(assets, FontAsset{
			Name:     entry.Name(),
			Size:     size,
			IsCached: true,
		})
	}

	sort.Slice(assets, func(i, j int) bool {
		return strings.ToLower(assets[i].Name) < strings.ToLower(assets[j].Name)
	})

	return assets, nil
}
