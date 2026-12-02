# Gemini AI Guidelines for Mux-NF

Hello Gemini! You are assisting with the Mux-NF project. Please follow these specific guidelines:

## Context
Mux-NF is an interactive CLI Nerd Font Manager for Termux, macOS, and Linux. It is a single-binary **Go** application built with the **Charmbracelet** TUI ecosystem (`bubbletea`, `bubbles`, `lipgloss`), with a Tokyo Night aesthetic. No Node.js runtime or `node_modules` is required.

## Specific Instructions for Gemini
1. **Deep Code Understanding**: Use your file reading and searching tools to thoroughly understand the Bubbletea architecture (`Model`/`Update`/`View`) and existing `archive/zip` / `net/http` implementations before making changes. Screen navigation/Esc-cancel is centralized in `internal/tui/navigation.go`.
2. **Memory Safety Focus**: When suggesting features or bug fixes involving file downloads or zip extractions, always ensure the solution streams data (`io.Reader`/`io.Writer`, `archive/zip`) and is memory-safe for Termux environments. Never load whole archives into RAM.
3. **Terminal UI**: When generating new UI components, adhere to the Tokyo Night theme and use Bubbletea/Bubbles/Lipgloss components to maintain a premium feel.
4. **Cross-Platform Awareness**: Provide code that seamlessly handles the distinct font installation directories and reload commands (e.g. `termux-reload-settings` vs `fc-cache -f`) across Termux (Android, cgo for DNS), macOS, and Linux.
5. **Idiomatic Go**: Use clean, modern Go with no unnecessary external dependencies; rely on the standard library whenever possible.
