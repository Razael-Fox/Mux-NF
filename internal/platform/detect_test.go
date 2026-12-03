package platform

import "testing"

func TestDetectPopulatesOSIconAndDisplayUser(t *testing.T) {
	cfg := Detect()
	if cfg.OSIcon == "" {
		t.Fatal("expected non-empty OSIcon")
	}
	if cfg.DisplayUser == "" {
		t.Fatal("expected non-empty DisplayUser")
	}
	if cfg.Platform == Termux {
		if cfg.OSIcon != "" {
			t.Fatalf("expected Termux icon , got %q", cfg.OSIcon)
		}
		if cfg.DisplayUser != "Mux-NF" {
			t.Fatalf("expected Termux default DisplayUser Mux-NF, got %q", cfg.DisplayUser)
		}
	}
}
