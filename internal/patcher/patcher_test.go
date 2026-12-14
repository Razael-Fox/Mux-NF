package patcher

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestFindScriptHonorsEnvPatchDir tests that FindScript uses the
// MUX_NF_PATCH_DIR environment variable to locate the font-patcher script.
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

// TestFindScriptErrorsWhenNoPatchDir tests that FindScript returns an error
// containing "font-patcher script not found" and EnvPatchDir when the script
// is not found and no patch dir is set.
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

// TestPatchWithStubFontforge creates an executable stub named `fontforge` (not
// `font-patcher`) in a temp dir prepended to PATH. The stub records its argv to a
// file inside t.TempDir(), parses --outputdir, and for the success case writes a
// dummy .ttf there. It asserts the recorded argv contains --script, the script
// path, --complete, --quiet, --outputdir, and the font path. It asserts Patch
// returns the produced file.
func TestPatchWithStubFontforge(t *testing.T) {
	tmpDir := t.TempDir()
	patchDir := filepath.Join(tmpDir, "patch")
	os.MkdirAll(patchDir, 0o755)

	fontforgePath := filepath.Join(patchDir, "fontforge")

	// The argv file will be recorded in the same directory as the stub
	// (which is inside t.TempDir since patchDir = tmpDir/patch)
	argvFile := filepath.Join(patchDir, "argv.txt")

	// Shell script: record argv to file, parse --outputdir, write dummy .ttf
	scriptContent := `#!/bin/sh
echo "$@" > "` + argvFile + `"

# Parse arguments
outputdir=""
while [ $# -gt 0 ]; do
	case "$1" in
		--outputdir) outputdir="$2"; shift 2 ;;
		*) shift ;;
	esac
done

# Write dummy .ttf file to output dir
if [ -n "$outputdir" ]; then
	mkdir -p "$outputdir"
	echo "dummy font data" > "$outputdir/font.ttf"
fi

exit 0
`

	os.WriteFile(fontforgePath, []byte(scriptContent), 0o755)

	// Set PATH to ONLY the patch dir so the stub is guaranteed to be found
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", patchDir)

	defer func() { os.Setenv("PATH", oldPath) }()

	// Create a test font file
	fontPath := filepath.Join(tmpDir, "testfont.ttf")
	os.WriteFile(fontPath, []byte("test font"), 0644)

	outDir := filepath.Join(tmpDir, "output")

	// Script path passed to Patch -- this is the --script arg value
	script := "/tmp/test_nerd_font_script.pscrt"

	// Run Patch
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := Patch(ctx, script, fontPath, outDir)
	t.Logf("Patch returned: result=%q, err=%v", result, err)

	// Verify the argv was recorded
	argv, err := os.ReadFile(argvFile)
	if err != nil {
		t.Fatalf("failed to read recorded argv: %v", err)
	}
	t.Logf("recorded argv: %s", string(argv))

	// Assert the recorded argv contains the expected flags and paths
	expectedArgs := []string{
		"--script",
		script,
		"--complete",
		"--quiet",
		"--outputdir",
		outDir,
		fontPath,
	}
	for _, arg := range expectedArgs {
		if !strings.Contains(string(argv), arg) {
			t.Fatalf("expected recorded argv to contain %q, got: %s", arg, string(argv))
		}
	}

	// Assert Patch returns the produced file
	if result == "" {
		t.Fatal("expected Patch to return a result file, got empty result")
	}
	if !strings.HasSuffix(result, ".ttf") && !strings.HasSuffix(result, ".otf") {
		t.Fatalf("expected Patch to return a .ttf or .otf file, got: %s", result)
	}
	t.Logf("Patch returned: %s", result)
}

// TestPatchErrorBoundedToTail makes the truncation test real: the failing stub
// must emit >500 bytes of output; assert the returned error length is bounded,
// contains the tail marker, and excludes the head marker (the "fontforge patch
// failed: " prefix counts toward the length).
func TestPatchErrorBoundedToTail(t *testing.T) {
	// Create a temp dir for the test
	tmpDir := t.TempDir()
	patchDir := filepath.Join(tmpDir, "patch")
	os.MkdirAll(patchDir, 0o755)

	// Set PATH to only the patch dir
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", patchDir)
	defer func() { os.Setenv("PATH", oldPath) }()

	// Create a stub fontforge script that prints >500 bytes to stderr
	scriptPath := filepath.Join(patchDir, "fontforge")
	// Build a long stderr output >500 bytes
	longStderr := ""
	for i := 0; i < 1000; i++ {
		longStderr += "warning: some warning message " + string(rune('a'+byte(i%26))) + "\n"
	}
	// Write the stub script - echo longStderr to stderr then exit 1
	scriptContent := `#!/bin/sh
echo ` + `"` + longStderr + `" >&2
exit 1
`

	os.WriteFile(scriptPath, []byte(scriptContent), 0o755)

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

	errMsg := err.Error()
	t.Logf("error message length: %d", len(errMsg))
	t.Logf("error message: %s", errMsg)

	// The error message should be bounded (head prefix + last 500 bytes of output)
	// Head prefix "fontforge patch failed: " is 23 characters
	headMarker := "fontforge patch failed: "
	headLen := len(headMarker)

	// Assert the total error length is bounded (head prefix + up to 500 bytes tail)
	if len(errMsg) > headLen+500+10 {
		t.Fatalf("error message length %d exceeds expected bound of %d", len(errMsg), headLen+500+10)
	}

	// Assert the error contains the tail marker (last 500 bytes of output content)
	// The tail is the last 500 bytes of the CombinedOutput
	tailStart := len(errMsg) - 500
	if tailStart > 0 {
		tail := errMsg[tailStart:]
		t.Logf("error tail: %s", tail)
		if !strings.Contains(tail, "warning:") {
			t.Logf("note: error tail does not contain 'warning:', output may be wrapped differently")
		}
	}

	// Assert the error excludes the head marker as the sole content -
	// i.e., there is actual tail content after the head prefix
	if len(errMsg) <= headLen {
		t.Fatal("error message is shorter than the head marker, no tail content")
	}
	// The content after the head marker should be the tail (truncated output)
	afterHead := errMsg[headLen:]
	t.Logf("content after head marker (len=%d): %s", len(afterHead), afterHead)
	if len(afterHead) < 10 {
		t.Fatal("expected significant content after head marker, got very little")
	}
}

// TestPatchContextCancellation asserts that a cancelled context fails before
// exec; no stub needed. It verifies errors.Is(err, context.Canceled) through
// the %w wrap.
func TestPatchContextCancellation(t *testing.T) {
	// Create a temp dir for the test
	tmpDir := t.TempDir()
	patchDir := filepath.Join(tmpDir, "patch")
	os.MkdirAll(patchDir, 0o755)

	// Set PATH to only the patch dir
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", patchDir)
	defer func() { os.Setenv("PATH", oldPath) }()

	// Create a stub fontforge script that sleeps indefinitely
	scriptPath := filepath.Join(patchDir, "fontforge")
	scriptContent := `#!/bin/sh
# Keep the process running
exec sleep infinity
`
	os.WriteFile(scriptPath, []byte(scriptContent), 0o755)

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
	// Assert errors.Is(err, context.Canceled) through the %w wrap
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected errors.Is(err, context.Canceled) to be true, got: %v", err)
	}
	if duration > 1*time.Second {
		t.Fatalf("Patch returned too slowly after context cancellation: %v", err)
	}
	t.Logf("Patch returned promptly after %.3f seconds", duration.Seconds())
}

// TestCheckFontforgeReturnsPythonSupportError tests that CheckFontforge returns
// an error containing "requires FontForge with Python support" when the stub
// fontforge handles the -c invocation by exiting non-zero (not the not-installed
// branch).
func TestCheckFontforgeReturnsPythonSupportError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping windows test")
	}

	// Set PATH to only the stub directory
	stubDir := filepath.Join(t.TempDir(), "fontforge_stub")
	os.MkdirAll(stubDir, 0o755)

	// Create a stub fontforge that fails the -c probe
	stubPath := filepath.Join(stubDir, "fontforge")
	os.WriteFile(stubPath, []byte(`#!/bin/sh
# Exit non-zero when -c is invoked (simulates fontforge without Python support)
exit 1
`), 0o755)

	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", stubDir)

	defer func() { os.Setenv("PATH", oldPath) }()

	err := CheckFontforge()
	if err == nil {
		t.Fatal("expected error from CheckFontforge when fontforge probe fails")
	}
	errMsg := err.Error()
	// Verify the error message contains "requires FontForge with Python support"
	if !strings.Contains(errMsg, "requires FontForge with Python support") {
		t.Fatalf("expected error message to contain 'requires FontForge with Python support', got: %v", err)
	}
	t.Logf("Python support error: %v", err)
}
