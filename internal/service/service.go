// Package service writes a per-user service definition (systemd on Linux,
// launchd on macOS) that runs `machiuke run` at login and restarts it.
package service

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	systemdUnit = "machiuke.service"
	launchdName = "dev.machiuke"
)

// Result tells the user what was written and what to run next.
type Result struct {
	Path string
	Next []string
}

// Install writes the service file. It does not enable or start it.
func Install(exe, configPath string) (*Result, error) {
	exe, err := filepath.Abs(exe)
	if err != nil {
		return nil, err
	}
	path := os.Getenv("PATH")
	switch runtime.GOOS {
	case "linux":
		return installSystemd(exe, configPath, path)
	case "darwin":
		return installLaunchd(exe, configPath, path)
	}
	return nil, fmt.Errorf("unsupported OS %s", runtime.GOOS)
}

func installSystemd(exe, configPath, pathEnv string) (*Result, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	dir := filepath.Join(base, "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	unit := fmt.Sprintf(`[Unit]
Description=machiuke - keep Remote Control hosts running
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=%s run --config %s
Restart=always
RestartSec=10
# PATH captured at install time so agent CLIs (claude, agy) can be found.
Environment=PATH=%s
KillMode=mixed
TimeoutStopSec=30

[Install]
WantedBy=default.target
`, systemdQuote(exe), systemdQuote(configPath), pathEnv)
	p := filepath.Join(dir, systemdUnit)
	if err := os.WriteFile(p, []byte(unit), 0o644); err != nil {
		return nil, err
	}
	return &Result{Path: p, Next: []string{
		"systemctl --user daemon-reload",
		"systemctl --user enable --now " + systemdUnit,
		"# on a server without a desktop login, keep it running after logout:",
		"sudo loginctl enable-linger " + os.Getenv("USER"),
	}}, nil
}

func systemdQuote(s string) string {
	if strings.ContainsAny(s, " \t\"'\\") {
		return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
	}
	return s
}

func installLaunchd(exe, configPath, pathEnv string) (*Result, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	logDir := filepath.Join(home, "Library", "Logs")
	esc := html.EscapeString
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string><string>run</string><string>--config</string><string>%s</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict><key>PATH</key><string>%s</string></dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>%s</string>
  <key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`, launchdName, esc(exe), esc(configPath), esc(pathEnv),
		esc(filepath.Join(logDir, "machiuke.log")), esc(filepath.Join(logDir, "machiuke.log")))
	dir := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	p := filepath.Join(dir, launchdName+".plist")
	if err := os.WriteFile(p, []byte(plist), 0o644); err != nil {
		return nil, err
	}
	return &Result{Path: p, Next: []string{
		fmt.Sprintf("launchctl bootstrap gui/%d %s", os.Getuid(), p),
	}}, nil
}
