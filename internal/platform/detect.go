package platform

import (
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
)

// Kind identifies the host operating environment.
type Kind string

const (
	Termux  Kind = "termux"
	MacOS   Kind = "macos"
	Linux   Kind = "linux"
	Unknown Kind = "unknown"
)

// DisplayName returns a human-readable platform label for UI display.
func (k Kind) DisplayName() string {
	switch k {
	case Termux:
		return "Termux"
	case MacOS:
		return "macOS"
	case Linux:
		return "Linux"
	default:
		return "Unknown"
	}
}

// Config holds resolved platform paths and metadata.
type Config struct {
	Platform    Kind
	Arch        string
	OSIcon      string
	DisplayUser string
	FontDest    string
	CacheDir    string
	TmpDir      string
	LogFile     string
	ConfigFile  string
}

// Detect inspects the runtime environment and returns platform-specific paths.
func Detect() Config {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = os.Getenv("HOME")
	}
	if home == "" {
		home = os.TempDir()
	}

	arch := runtime.GOARCH

	// Termux detection: /data/data/com.termux directory or PREFIX containing com.termux
	if isTermux() {
		termuxDir := filepath.Join(home, ".termux")
		confDir := filepath.Join(home, ".mux-nf")
		return Config{
			Platform:    Termux,
			Arch:        arch,
			OSIcon:      "",
			DisplayUser: "Mux-NF",
			FontDest:    filepath.Join(termuxDir, "font.ttf"),
			CacheDir:    filepath.Join(termuxDir, "fonts_cache"),
			TmpDir:      filepath.Join(termuxDir, "tmp_font"),
			LogFile:     filepath.Join(confDir, "logs.txt"),
			ConfigFile:  filepath.Join(confDir, "config.json"),
		}
	}

	desktopUser := detectDesktopUser()

	switch runtime.GOOS {
	case "darwin":
		confDir := filepath.Join(home, ".config", "mux-nf")
		return Config{
			Platform:    MacOS,
			Arch:        arch,
			OSIcon:      "",
			DisplayUser: desktopUser,
			FontDest:    filepath.Join(home, "Library", "Fonts", "NerdFonts"),
			CacheDir:    filepath.Join(home, ".cache", "mux-nf"),
			TmpDir:      filepath.Join(os.TempDir(), "mux-nf"),
			LogFile:     filepath.Join(confDir, "logs.txt"),
			ConfigFile:  filepath.Join(confDir, "config.json"),
		}
	case "linux":
		confDir := filepath.Join(home, ".config", "mux-nf")
		return Config{
			Platform:    Linux,
			Arch:        arch,
			OSIcon:      detectLinuxIcon(),
			DisplayUser: desktopUser,
			FontDest:    filepath.Join(home, ".local", "share", "fonts", "NerdFonts"),
			CacheDir:    filepath.Join(home, ".cache", "mux-nf"),
			TmpDir:      filepath.Join(os.TempDir(), "mux-nf"),
			LogFile:     filepath.Join(confDir, "logs.txt"),
			ConfigFile:  filepath.Join(confDir, "config.json"),
		}
	default:
		tmp := os.TempDir()
		return Config{
			Platform:    Unknown,
			Arch:        arch,
			OSIcon:      "",
			DisplayUser: desktopUser,
			FontDest:    "",
			CacheDir:    filepath.Join(tmp, "mux-nf-cache"),
			TmpDir:      filepath.Join(tmp, "mux-nf"),
			LogFile:     filepath.Join(tmp, "mux-nf-logs.txt"),
			ConfigFile:  filepath.Join(tmp, "mux-nf-config.json"),
		}
	}
}

func detectDesktopUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	if envUser := os.Getenv("USER"); envUser != "" {
		return envUser
	}
	return "Mux-NF"
}

func detectLinuxIcon() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "ID=") {
			id := strings.Trim(strings.TrimPrefix(line, "ID="), `"' `)
			id = strings.ToLower(id)
			switch {
			case id == "arch":
				return ""
			case id == "ubuntu":
				return ""
			case id == "debian":
				return ""
			case id == "fedora":
				return ""
			case id == "manjaro":
				return ""
			case id == "linuxmint":
				return ""
			case id == "nixos":
				return ""
			case id == "alpine":
				return ""
			case strings.HasPrefix(id, "opensuse"):
				return ""
			}
		}
	}
	return ""
}

func isTermux() bool {
	if _, err := os.Stat("/data/data/com.termux"); err == nil {
		return true
	}
	prefix := os.Getenv("PREFIX")
	return strings.Contains(prefix, "com.termux")
}

// EnsureDirs creates required directories for cache, logs, and configuration.
func EnsureDirs(cfg Config) error {
	dirs := []string{
		cfg.CacheDir,
		filepath.Dir(cfg.LogFile),
		filepath.Dir(cfg.ConfigFile),
	}
	for _, dir := range dirs {
		if dir == "" || dir == "." {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}
