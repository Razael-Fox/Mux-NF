// Package patcher locates, probes, and runs the bundled Nerd Fonts font-patcher script.
package patcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// EnvPatchDir is the environment variable that overrides the patch script directory.
const EnvPatchDir = "MUX_NF_PATCH_DIR"

// FindScript locates the font-patcher script using the following search order:
//  1. If MUX_NF_PATCH_DIR is non-empty, check <MUX_NF_PATCH_DIR>/font-patcher.
//  2. Check <directory of os.Executable()>/patch/font-patcher.
//  3. Check <cwd>/patch/font-patcher.
//
// The first regular file found is returned. If none are found, an error is returned
// containing both "font-patcher script not found" and EnvPatchDir.
func FindScript() (string, error) {
	// Step 1: Check environment variable
	if dir := os.Getenv(EnvPatchDir); dir != "" {
		path := filepath.Join(dir, "font-patcher")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, nil
		}
	}

	// Step 2: Check directory of os.Executable()
	exeDir, err := os.Executable()
	if err == nil {
		path := filepath.Join(filepath.Dir(exeDir), "patch", "font-patcher")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, nil
		}
	}

	// Step 3: Check cwd
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("font-patcher script not found (check %s environment variable): %w", EnvPatchDir, err)
	}
	path := filepath.Join(wd, "patch", "font-patcher")
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		return path, nil
	}

	return "", errors.New("font-patcher script not found (check " + EnvPatchDir + " environment variable)")
}

// CheckFontforge first checks that fontforge is available on PATH via exec.LookPath.
// When fontforge is missing, it returns an error mentioning installing fontforge
// (Termux: pkg install fontforge python-fontforge).
// Then it runs `fontforge -c "import fontforge, psMat"`; when the process exits
// non-zero, it returns an error containing "requires FontForge with Python support".
func CheckFontforge() error {
	if _, err := exec.LookPath("fontforge"); err != nil {
		return fmt.Errorf("fontforge is not installed (Termux: pkg install fontforge python-fontforge)")
	}
	cmd := exec.Command("fontforge", "-c", `import fontforge, psMat`)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("fontforge requires FontForge with Python support")
	}
	return nil
}

// Patch runs the Nerd Fonts font-patcher script on the given font file.
// It first creates the output directory, then executes:
//
//	fontforge --script <script> --complete --quiet --outputdir <outDir> <fontPath>
//
// CombinedOutput is captured. On failure the error wraps the exit error and includes
// at most the last 500 bytes of output. On success it scans outDir for .ttf/.otf files
// (case-insensitive) and returns the newest file by ModTime. If no font files are found,
// it returns an error. When the context is done, the error wraps ctx.Err().
func Patch(ctx context.Context, script, fontPath, outDir string) (string, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	cmd := exec.CommandContext(ctx, "fontforge", "--script", script, "--complete", "--quiet", "--outputdir", outDir, fontPath)
	output, err := cmd.CombinedOutput()

	// If context was cancelled or timed out, return ctx.Err error
	if ctx.Err() != nil {
		return "", fmt.Errorf("context error: %w", ctx.Err())
	}

	if err != nil {
		// Truncate output to last 500 bytes
		var tail string
		if len(output) > 500 {
			tail = string(output[len(output)-500:])
		} else {
			tail = string(output)
		}
		return "", fmt.Errorf("fontforge patch failed: %s", tail)
	}

	// Success: scan outDir for .ttf/.otf (case-insensitive) and return newest by ModTime
	var newestFile string
	var newestTime int64

	entries, err := os.ReadDir(outDir)
	if err != nil {
		return "", fmt.Errorf("failed to read output directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".ttf" && ext != ".otf" {
			continue
		}
		fi, err := entry.Info()
		if err != nil {
			continue
		}
		modTime := fi.ModTime().Unix()
		if newestFile == "" || modTime > newestTime {
			newestFile = filepath.Join(outDir, name)
			newestTime = modTime
		}
	}

	if newestFile == "" {
		return "", errors.New("no .ttf or .otf font files were generated in output directory")
	}

	return newestFile, nil
}
