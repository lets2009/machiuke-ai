// Package check inspects the machine before running: CLIs, sign-in, folders.
// It only reads; it never changes Claude's or agy's own settings.
package check

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"machiuke/internal/config"
	"machiuke/internal/supervisor"
)

// Run prints a report and returns the number of problems found.
func Run(ctx context.Context, cfg *config.Config, w io.Writer) int {
	problems := 0
	bad := func(format string, a ...any) {
		problems++
		fmt.Fprintf(w, "  NG  "+format+"\n", a...)
	}
	ok := func(format string, a ...any) { fmt.Fprintf(w, "  OK  "+format+"\n", a...) }
	note := func(format string, a ...any) { fmt.Fprintf(w, "  --  "+format+"\n", a...) }

	needClaude, needAgy := false, false
	for _, in := range cfg.Instances {
		if in.Disabled {
			continue
		}
		needClaude = needClaude || in.Agent == config.AgentClaude
		needAgy = needAgy || in.Agent == config.AgentAgy
	}

	if needClaude {
		fmt.Fprintln(w, "Claude Code")
		bin, err := supervisor.ResolveBinary(cfg.ClaudePath, "claude")
		if err != nil {
			bad("%v", err)
		} else {
			ok("binary %s (%s)", bin, version(ctx, bin))
			checkClaudeAuth(ctx, bin, ok, bad)
		}
		trusted := claudeTrustedDirs()
		for _, in := range cfg.Instances {
			if in.Disabled || in.Agent != config.AgentClaude {
				continue
			}
			fi, err := os.Stat(in.Dir)
			switch {
			case err != nil || !fi.IsDir():
				bad("%s: folder not found: %s", in.Name, in.Dir)
			case trusted == nil:
				note("%s: %s (could not read trust settings; if it fails, run `claude` there once)", in.Name, in.Dir)
			case isTrusted(in.Dir, trusted):
				ok("%s: %s (workspace trusted)", in.Name, in.Dir)
			default:
				bad("%s: %s is not trusted yet: run `claude` there once and accept the trust dialog", in.Name, in.Dir)
			}
		}
	}

	if needAgy {
		fmt.Fprintln(w, "Antigravity CLI (agy)")
		bin, err := supervisor.ResolveBinary(cfg.AgyPath, "agy")
		if err != nil {
			bad("%v", err)
		} else {
			ok("binary %s (%s)", bin, version(ctx, bin))
			status, raw, err := supervisor.AgyStatus(ctx, bin)
			switch {
			case err != nil && status == "":
				bad("`agy remote-control status` failed: %v %s", err, raw)
			case status == "running":
				ok("remote-control daemon: running")
			default:
				note("remote-control daemon: %s (machiuke run will start it)", status)
			}
		}
	}
	return problems
}

func version(ctx context.Context, bin string) string {
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "--version").Output()
	if err != nil {
		return "version unknown"
	}
	return strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
}

// checkClaudeAuth uses `claude auth status`. The e-mail address in its output
// is deliberately not printed.
func checkClaudeAuth(ctx context.Context, bin string, ok, bad func(string, ...any)) {
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "auth", "status").Output()
	var st struct {
		LoggedIn       bool   `json:"loggedIn"`
		AuthMethod     string `json:"authMethod"`
		LoginExpiresAt string `json:"loginExpiresAt"`
	}
	if jerr := json.Unmarshal(out, &st); jerr != nil {
		if err != nil {
			bad("`claude auth status` failed: %v", err)
		} else {
			bad("could not read `claude auth status` output")
		}
		return
	}
	if !st.LoggedIn {
		bad("not signed in: run `claude` and use /login")
		return
	}
	msg := "signed in (" + st.AuthMethod
	if t, err := time.Parse(time.RFC3339, st.LoginExpiresAt); err == nil {
		days := int(time.Until(t).Hours() / 24)
		msg += fmt.Sprintf(", login expires %s, in %d days", t.Local().Format("2006-01-02"), days)
	}
	ok("%s)", msg)
	if st.AuthMethod != "claude.ai" {
		ok("note: Remote Control needs a claude.ai subscription sign-in")
	}
}

// claudeTrustedDirs reads (never writes) the folders accepted in Claude
// Code's trust dialog. Returns nil when the file cannot be read.
func claudeTrustedDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(home, ".claude.json"))
	if err != nil {
		return nil
	}
	var cfg struct {
		Projects map[string]struct {
			HasTrustDialogAccepted bool `json:"hasTrustDialogAccepted"`
		} `json:"projects"`
	}
	if json.Unmarshal(b, &cfg) != nil {
		return nil
	}
	dirs := []string{}
	for p, v := range cfg.Projects {
		if v.HasTrustDialogAccepted {
			dirs = append(dirs, filepath.Clean(filepath.FromSlash(p)))
		}
	}
	return dirs
}

// isTrusted reports whether dir or one of its parents was trusted.
func isTrusted(dir string, trusted []string) bool {
	candidates := []string{filepath.Clean(dir)}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		candidates = append(candidates, filepath.Clean(real))
	}
	norm := func(p string) string {
		if runtime.GOOS == "windows" {
			return strings.ToLower(p)
		}
		return p
	}
	for _, d := range candidates {
		d = norm(d)
		for _, t := range trusted {
			t = norm(t)
			if d == t || strings.HasPrefix(d, strings.TrimSuffix(t, string(filepath.Separator))+string(filepath.Separator)) {
				return true
			}
		}
	}
	return false
}
