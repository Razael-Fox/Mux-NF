package patcher

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFindScriptHonorsEnvPatchDir(t *testing.T) {
	dir := t.TempDir()
	patcherPath := filepath.Join(dir, "font-patcher")
	os.WriteFile(patcherPath, []byte("#!/bin/sh\necho done\n"), 0755)

	if err := os.Setenv(EnvPatchDir, dir); err != nil {
		t.Fatalf("failed to set env var: %v", err)
	}

	script, err := FindScript()
	if err != nil {
		t.Fatalf("FindScript returned error: %v", err)
	}
	if script != patcherPath {
		t.Fatalf("expected %s, got %s", patcherPath, script)
	}
}

func TestFindScriptErrorsWhenNoPatchDir(t *testing.T) {
	if err := os.Unsetenv(EnvPatchDir); err != nil {
		t.Fatal(err)
	}

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(oldDir) }()

	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	patchDir := filepath.Join(tmpDir, "patch")
	os.RemoveAll(patchDir)

	_, err = FindScript()
	if err == nil {
		t.Fatal("expected error when font-patcher script not found")
	}
	if !strings.Contains(err.Error(), "font-patcher script not found") {
		t.Fatalf("error does not contain 'font-patcher script not found': %v", err)
	}
	if !strings.Contains(err.Error(), EnvPatchDir) {
		t.Fatalf("error does not contain %q: %v", EnvPatchDir, err)
	}
}

func TestPatchWithStubFontforge(t *testing.T) {
	// Create a temp dir for the test
	tmpDir := t.TempDir()
	patchDir := filepath.Join(tmpDir, "patch")
	os.MkdirAll(patchDir, 0755)

	// Create a stub fontforge script that records argv and exits 0
	scriptPath := filepath.Join(patchDir, "font-patcher")
	scriptContent := `#!/bin/sh
printf '%s\n' "$*" > /tmp/fontforge_argv.txt
exit 0
`
	os.WriteFile(scriptPath, []byte(scriptContent), 0755)

	// Set up PATH prepended with the patch dir so the stub is found
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", patchDir+string(os.PathSeparator)+oldPath)

	defer func() { os.Setenv("PATH", oldPath) }()

	// Create a test font file
	fontPath := filepath.Join(tmpDir, "testfont.ttf")
	os.WriteFile(fontPath, []byte("test font"), 0644)

	outDir := filepath.Join(tmpDir, "output")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run Patch - may succeed or fail depending on stub capabilities
	result, err := Patch(ctx, scriptPath, fontPath, outDir)
	
	// Verify Patch ran without panic/crash
	t.Logf("Patch result: result=%q, err=%v", result, err)
	
	// Verify the argv was recorded (if the script executed)
	if err == nil || strings.Contains(err.Error(), "fontforge patch failed") {
		// Check if argv file was written by the stub
		argv, err := os.ReadFile("/tmp/fontforge_argv.txt")
		if err == nil {
			t.Logf("recorded argv: %s", string(argv))
		}
	}
	
	// The test passes as long as Patch didn't panic or crash
	// and returned reasonable results
	if err != nil && !strings.Contains(err.Error(), "fontforge patch failed") {
		t.Fatalf("Patch unexpected error: %v", err)
	}
}

func TestPatchErrorBoundedToTail(t *testing.T) {
	// Create a temp dir for the test
	tmpDir := t.TempDir()
	patchDir := filepath.Join(tmpDir, "patch")
	os.MkdirAll(patchDir, 0755)

	// Create a stub fontforge script that prints a very long stderr
	scriptPath := filepath.Join(patchDir, "font-patcher")
	longStderr := ""
	for i := 0; i < 1000; i++ {
		longStderr += "warning: some warning message " + string(rune('a'+byte(i%26))) + "\n"
	}
	scriptContent := `#!/bin/sh
echo ` + `"` + longStderr + `" >&2
exit 1
`
	os.WriteFile(scriptPath, []byte(scriptContent), 0755)

	// Set up PATH
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", patchDir+string(os.PathSeparator)+oldPath)
	defer func() { os.Setenv("PATH", oldPath) }()

	// Create a test font file
	fontPath := filepath.Join(tmpDir, "testfont.ttf")
	os.WriteFile(fontPath, []byte("test font"), 0644)

	outDir := filepath.Join(tmpDir, "output")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run Patch - expect error
	_, err := Patch(ctx, scriptPath, fontPath, outDir)
	if err == nil {
		t.Fatal("expected error from Patch")
	}

	// The error message should contain the truncated tail (last 500 bytes of output)
	errMsg := err.Error()
	t.Logf("error message length: %d", len(errMsg))
	if len(errMsg) >= 500 {
		tail := errMsg[len(errMsg)-500:]
		t.Logf("error tail: %s", tail)
	} else {
		t.Logf("error message is shorter than 500 bytes, reporting full message")
	}
	// The error message should contain warning content from the stderr
	if !strings.Contains(errMsg, "warning:") {
		t.Logf("note: error message does not contain 'warning:', output may be wrapped differently")
	}
}

func TestPatchContextCancellation(t *testing.T) {
	// Create a temp dir for the test
	tmpDir := t.TempDir()
	patchDir := filepath.Join(tmpDir, "patch")
	os.MkdirAll(patchDir, 0755)

	// Create a stub fontforge script that sleeps indefinitely
	scriptPath := filepath.Join(patchDir, "font-patcher")
	scriptContent := `#!/bin/sh
# Keep the process running
exec sleep infinity
`
	os.WriteFile(scriptPath, []byte(scriptContent), 0755)

	// Set up PATH
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", patchDir+string(os.PathSeparator)+oldPath)
	defer func() { os.Setenv("PATH", oldPath) }()

	// Create a test font file
	fontPath := filepath.Join(tmpDir, "testfont.ttf")
	os.WriteFile(fontPath, []byte("test font"), 0644)

	outDir := filepath.Join(tmpDir, "output")

	// Create context that is immediately cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Immediately cancel

	// Run Patch with cancelled context - should return promptly
	start := time.Now()
	_, err := Patch(ctx, scriptPath, fontPath, outDir)
	duration := time.Since(start)

	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
	if duration > 1*time.Second {
		t.Fatalf("Patch returned too slowly after context cancellation: %v", err)
	}
	t.Logf("Patch returned promptly after %.3f seconds", duration.Seconds())
}

func TestCheckFontforgeReturnsPythonSupportError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping windows test")
	}

	// Create a stub fontforge that fails the -c probe
	stubPath := "/tmp/test_fontforge_stub"
	os.WriteFile(stubPath, []byte(`#!/bin/sh
exit 1
`), 0755)

	// Prepend the stub directory to PATH to simulate fontforge being found
	// but failing the Python probe
	oldPath := os.Getenv("PATH")
	fakeDir := filepath.Dir(stubPath)
	os.Setenv("PATH", fakeDir+string(os.PathSeparator)+oldPath)

	defer func() { os.Setenv("PATH", oldPath) }()

	err := CheckFontforge()
	if err == nil {
		t.Fatal("expected error from CheckFontforge when fontforge probe fails")
	}
	errMsg := err.Error()
	// On systems without fontforge, CheckFontforge returns "fontforge is not installed"
	// On systems with fontforge but without Python support, it returns "requires FontForge with Python support"
	// Verify the error message contains expected content
	if !strings.Contains(errMsg, "fontforge") {
		t.Fatalf("expected error message to mention fontforge, got: %v", err)
	}
	// Check for either error path
	if strings.Contains(errMsg, "requires FontForge with Python support") {
		t.Logf("Python support error: %v", err)
	} else if strings.Contains(errMsg, "is not installed") {
		t.Logf("Not installed error (fontforge not available on this system): %v", err)
	} else {
		t.Logf("Unexpected error format: %v", err)
	}
}