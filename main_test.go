package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/Razael-Fox/Mux-NF/internal/github"
	"github.com/Razael-Fox/Mux-NF/internal/platform"
	"github.com/Razael-Fox/Mux-NF/internal/updater"
)

func TestParseArgs(t *testing.T) {
	parsed, err := parseArgs([]string{"--cache", "--install", "FiraCode,JetBrainsMono"})
	if err != nil {
		t.Fatalf("parseArgs failed: %v", err)
	}
	if !parsed.clearCache {
		t.Fatal("expected clearCache=true")
	}
	want := []string{"FiraCode", "JetBrainsMono"}
	if !reflect.DeepEqual(parsed.fonts, want) {
		t.Fatalf("got fonts=%v want=%v", parsed.fonts, want)
	}

	parsed2, err := parseArgs([]string{"-f", "Hack", "Meslo"})
	if err != nil {
		t.Fatalf("parseArgs failed: %v", err)
	}
	if !reflect.DeepEqual(parsed2.fonts, []string{"Hack", "Meslo"}) {
		t.Fatalf("got fonts=%v", parsed2.fonts)
	}
}

func TestParseArgsFacesFilter(t *testing.T) {
	parsed, err := parseArgs([]string{"--faces", "Fira,Hack", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.faces || !parsed.jsonOut || !reflect.DeepEqual(parsed.faceFilter, []string{"Fira", "Hack"}) {
		t.Fatalf("unexpected parse: %+v", parsed)
	}

	// Bare --faces lists everything; the next flag is not consumed.
	bare, err := parseArgs([]string{"--faces", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if !bare.faces || len(bare.faceFilter) != 0 {
		t.Fatalf("bare --faces should not consume the next flag: %+v", bare)
	}
}

func TestMatchFonts(t *testing.T) {
	avail := []github.FontAsset{
		{Name: "FiraCode.zip"},
		{Name: "FiraMono.zip"},
		{Name: "JetBrainsMono.zip"},
	}
	matched := matchFonts(avail, []string{"firacode", "JetBrains", "UnknownFont"})
	if len(matched) != 2 {
		t.Fatalf("expected 2 matched fonts, got %d", len(matched))
	}
	if matched[0].Name != "FiraCode.zip" || matched[1].Name != "JetBrainsMono.zip" {
		t.Fatalf("unexpected matches: %+v", matched)
	}
}

func TestHelpTextFitsWidth(t *testing.T) {
	for _, width := range []int{1, 2, 5, 10, 20, 40, 48, 80, 120} {
		out := helpText("2.1.0", width)
		for _, line := range strings.Split(out, "\n") {
			if w := ansi.StringWidth(line); w > width {
				t.Fatalf("width %d: line %q has width %d", width, line, w)
			}
		}
	}
}

func TestHelpTextKeepsFlagsAndContent(t *testing.T) {
	out := helpText("2.1.0", 80)
	for _, want := range []string{
		"Mux-NF v2.1.0", "-i, --install <list>", "-f, --font <list>", "-c, --cache, --clear",
		"-v, --version", "-h, --help", "-u, --update", "--check-update", "mux-nf [options] [fonts...]", "GITHUB_TOKEN", "GH_TOKEN", "gh auth login",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("help output missing %q", want)
		}
	}
}

func TestTerminalWidthColumns(t *testing.T) {
	t.Setenv("COLUMNS", "42")
	if w := terminalWidth(); w != 42 {
		t.Fatalf("got width %d want 42", w)
	}
	t.Setenv("COLUMNS", "bogus")
	if w := terminalWidth(); w <= 0 {
		t.Fatalf("got width %d want positive fallback", w)
	}
	t.Setenv("COLUMNS", "0")
	if w := terminalWidth(); w <= 0 {
		t.Fatalf("got width %d want positive fallback", w)
	}
}

func TestParseArgsFontFlagNoValueListsFonts(t *testing.T) {
	for _, args := range [][]string{{"-i"}, {"--install"}, {"-f"}, {"--font"}, {"-i", "-c"}, {"--font", "--version"}} {
		parsed, err := parseArgs(args)
		if err != nil {
			t.Fatalf("parseArgs(%v) failed: %v", args, err)
		}
		if !parsed.listFonts {
			t.Fatalf("parseArgs(%v): expected listFonts=true", args)
		}
		if len(parsed.fonts) != 0 {
			t.Fatalf("parseArgs(%v): expected no fonts, got %v", args, parsed.fonts)
		}
	}
}

func TestParseArgsFontValueNotListFonts(t *testing.T) {
	for _, args := range [][]string{
		{"-i", "FiraCode"}, {"--install", "FiraCode"}, {"-f", "FiraCode"}, {"--font", "FiraCode"},
		{"--font=FiraCode"}, {"--install=FiraCode"}, {"--font", "a,b"},
	} {
		parsed, err := parseArgs(args)
		if err != nil {
			t.Fatalf("parseArgs(%v) failed: %v", args, err)
		}
		if len(parsed.fonts) == 0 {
			t.Fatalf("parseArgs(%v): expected fonts", args)
		}
	}
	// bare mux-nf still launches nothing flag-ish
	parsed, err := parseArgs(nil)
	if err != nil || parsed.listFonts || len(parsed.fonts) != 0 {
		t.Fatalf("parseArgs(nil): %+v err=%v", parsed, err)
	}
}

func TestRenderFontList(t *testing.T) {
	got := renderFontList([]string{"FiraCode.zip", "Hack.zip", "AnonymousPro.zip"})
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if lines[0] != "Available fonts (3):" {
		t.Fatalf("header = %q", lines[0])
	}
	// case-insensitive sorted order, indented
	want := []string{"  AnonymousPro.zip", "  FiraCode.zip", "  Hack.zip"}
	for i, w := range want {
		if lines[1+i] != w {
			t.Fatalf("line %d = %q want %q", 1+i, lines[1+i], w)
		}
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = orig }()
	fn()
	_ = w.Close()
	out, err := io.ReadAll(r)
	_ = r.Close()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestParseArgsJSONListAndCheckUpdate(t *testing.T) {
	parsed, err := parseArgs([]string{"--install", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.listFonts || !parsed.jsonOut || len(parsed.fonts) != 0 {
		t.Fatalf("unexpected parse: %+v", parsed)
	}
	parsed, err = parseArgs([]string{"--check-update", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.checkUpdate || !parsed.jsonOut {
		t.Fatalf("unexpected parse: %+v", parsed)
	}
}

func TestEmitFontListJSON(t *testing.T) {
	res := github.FetchResult{
		Offline: true,
		Assets: []github.FontAsset{
			{Name: "Meslo.zip", Size: 42, DownloadURL: "https://example.com/Meslo.zip", IsCached: true},
			{Name: "FiraCode.zip", Size: 100, DownloadURL: "https://example.com/FiraCode.zip"},
		},
	}
	out := captureStdout(t, func() {
		if code := emitFontList(res, true); code != exitOK {
			t.Fatalf("code = %d, want %d", code, exitOK)
		}
	})
	var env struct {
		Status string `json:"status"`
		Data   struct {
			Offline bool `json:"offline"`
			Fonts   []struct {
				Name   string `json:"name"`
				Size   int64  `json:"size"`
				URL    string `json:"url"`
				Cached bool   `json:"cached"`
			} `json:"fonts"`
		} `json:"data"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if env.Status != "ok" || env.Error != "" || !env.Data.Offline || len(env.Data.Fonts) != 2 {
		t.Fatalf("unexpected JSON: %+v", env)
	}
	if env.Data.Fonts[0].Name != "FiraCode.zip" || env.Data.Fonts[1].Name != "Meslo.zip" {
		t.Fatalf("fonts not sorted: %+v", env.Data.Fonts)
	}
	if !env.Data.Fonts[1].Cached || env.Data.Fonts[1].Size != 42 || env.Data.Fonts[1].URL != "https://example.com/Meslo.zip" {
		t.Fatalf("unexpected font metadata: %+v", env.Data.Fonts[1])
	}
}

func TestEmitFontListHumanKeepsFormat(t *testing.T) {
	res := github.FetchResult{Offline: true, Assets: []github.FontAsset{{Name: "Hack.zip"}}}
	out := captureStdout(t, func() { emitFontList(res, false) })
	if !strings.Contains(out, "[Offline Mode]") || !strings.Contains(out, "Available fonts (1):") {
		t.Fatalf("unexpected human output: %q", out)
	}
}

func TestRunUpdateCheckJSON(t *testing.T) {
	orig := checkRelease
	t.Cleanup(func() { checkRelease = orig })

	checkRelease = func(_ context.Context, _ platform.Config, current string) (updater.Result, error) {
		return updater.Result{Current: current, Latest: "v99.0.0"}, nil
	}
	out := captureStdout(t, func() {
		if code := runUpdate(platform.Config{}, false, true); code != exitOK {
			t.Fatalf("code = %d, want %d", code, exitOK)
		}
	})
	var env struct {
		Status string `json:"status"`
		Data   struct {
			Current         string `json:"current"`
			Latest          string `json:"latest"`
			UpdateAvailable bool   `json:"updateAvailable"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if env.Status != "ok" || !env.Data.UpdateAvailable || env.Data.Latest != "v99.0.0" || env.Data.Current != "v"+Version {
		t.Fatalf("unexpected update JSON: %+v", env)
	}

	checkRelease = func(_ context.Context, _ platform.Config, current string) (updater.Result, error) {
		return updater.Result{Current: current, Latest: "v" + Version}, nil
	}
	out = captureStdout(t, func() { runUpdate(platform.Config{}, false, true) })
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if env.Data.UpdateAvailable {
		t.Fatalf("expected updateAvailable=false, got %+v", env.Data)
	}

	checkRelease = func(_ context.Context, _ platform.Config, _ string) (updater.Result, error) {
		return updater.Result{}, errors.New("network down")
	}
	out = captureStdout(t, func() {
		if code := runUpdate(platform.Config{}, false, true); code != 1 {
			t.Fatalf("error code = %d, want 1", code)
		}
	})
	var errEnv jsonEnvelope
	if err := json.Unmarshal([]byte(out), &errEnv); err != nil {
		t.Fatalf("invalid error JSON %q: %v", out, err)
	}
	if errEnv.Status != "error" || !strings.Contains(errEnv.Error, "network down") {
		t.Fatalf("unexpected error JSON: %+v", errEnv)
	}
}
