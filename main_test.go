package main

import (
	"reflect"
	"testing"

	"github.com/Razael-Fox/Mux-NF/internal/github"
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
