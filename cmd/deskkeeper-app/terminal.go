package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// openTerminal opens a terminal window in dir running the agent's CLI, so
// the user can do the one-time setup (sign-in, trusting the folder)
// themselves. deskkeeper never does it for them.
func openTerminal(dir, bin string) error {
	switch runtime.GOOS {
	case "darwin":
		script := fmt.Sprintf(`tell application "Terminal"
	activate
	do script "cd " & quoted form of %q & " && " & quoted form of %q
end tell`, dir, bin)
		return exec.Command("osascript", "-e", script).Run()
	case "windows":
		// start "<title>" /D <dir> cmd /k <bin>
		return exec.Command("cmd", "/c", "start", "AI Desk Keeper", "/D", dir, "cmd", "/k", bin).Start()
	default:
		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/sh"
		}
		inner := fmt.Sprintf("%s; exec %s", shQuote(bin), shQuote(shell))
		candidates := [][]string{
			{"x-terminal-emulator", "-e", "sh", "-c", inner},
			{"gnome-terminal", "--", "sh", "-c", inner},
			{"konsole", "-e", "sh", "-c", inner},
			{"xfce4-terminal", "-x", "sh", "-c", inner},
			{"kitty", "sh", "-c", inner},
			{"alacritty", "-e", "sh", "-c", inner},
			{"xterm", "-e", "sh", "-c", inner},
		}
		for _, c := range candidates {
			if _, err := exec.LookPath(c[0]); err != nil {
				continue
			}
			cmd := exec.Command(c[0], c[1:]...)
			cmd.Dir = dir
			return cmd.Start()
		}
		return errors.New("no terminal emulator found")
	}
}

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
