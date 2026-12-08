package supervisor

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"machiuke/internal/config"
	"machiuke/internal/state"
)

var (
	ansiRe     = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)
	capacityRe = regexp.MustCompile(`Capacity:\s*(\d+)\s*/\s*(\d+)`)
	sessionRe  = regexp.MustCompile(`https://claude\.ai/code/[A-Za-z0-9_/-]+`)
)

// fatalHint recognises errors that restarting will not fix by itself.
func fatalHint(line, dir string) string {
	l := strings.ToLower(line)
	switch {
	case strings.Contains(l, "not trusted"):
		return fmt.Sprintf("run `claude` once in %s and accept the workspace trust dialog", dir)
	case strings.Contains(l, "not logged in"), strings.Contains(l, "please log in"),
		strings.Contains(l, "/login"), strings.Contains(l, "authentication"):
		return "sign in to Claude Code: run `claude` and use /login (machiuke never handles your login)"
	case strings.Contains(l, "folder_taken"), strings.Contains(l, "already"):
		return "another Remote Control host is already registered for this folder"
	}
	return ""
}

// ClaudeArgs builds the `claude remote-control` command line for an instance.
func ClaudeArgs(in config.Instance) []string {
	args := []string{"remote-control", "--name", in.Name, "--spawn=" + in.Spawn}
	if in.Capacity > 0 {
		args = append(args, "--capacity="+strconv.Itoa(in.Capacity))
	}
	if in.PermissionMode != "" {
		args = append(args, "--permission-mode", in.PermissionMode)
	}
	return append(args, in.ExtraArgs...)
}

// runClaude keeps one `claude remote-control` process alive until ctx ends.
func (s *Supervisor) runClaude(ctx context.Context, in config.Instance) {
	bo := newBackoff()
	for {
		started := time.Now()
		fatal := s.claudeOnce(ctx, in)
		if ctx.Err() != nil {
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Status = state.Stopped
				st.PID = 0
			})
			return
		}
		if time.Since(started) > healthyAfter {
			bo.reset()
		}
		wait := bo.next()
		if fatal {
			wait = maxBackoff
		}
		s.store.Update(in.Name, func(st *state.Instance) {
			st.Status = state.Backoff
			if fatal {
				st.Status = state.Error
			}
			st.PID = 0
			st.Capacity = ""
			st.NextRetryAt = time.Now().Add(wait)
		})
		s.logf("%s: restarting in %s", in.Name, wait.Round(time.Second))
		select {
		case <-ctx.Done():
			s.store.Update(in.Name, func(st *state.Instance) { st.Status = state.Stopped })
			return
		case <-time.After(wait):
		}
	}
}

// claudeOnce runs the process once. It reports whether the failure looked
// fatal (needs the user to act), so the caller can slow down retries.
func (s *Supervisor) claudeOnce(ctx context.Context, in config.Instance) (fatal bool) {
	if fi, err := os.Stat(in.Dir); err != nil || !fi.IsDir() {
		s.store.Update(in.Name, func(st *state.Instance) {
			st.LastError = "dir not found: " + in.Dir
			st.Hint = "create the folder or fix `dir` in the config"
		})
		return true
	}
	logw, err := openLog(s.stateDir, in.Name)
	if err != nil {
		s.logf("%s: open log: %v", in.Name, err)
		return true
	}
	defer logw.Close()

	cmd := exec.Command(s.claudePath, ClaudeArgs(in)...)
	cmd.Dir = in.Dir
	cmd.Stdin = nil // /dev/null
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw

	s.store.Update(in.Name, func(st *state.Instance) {
		st.Agent, st.Dir = in.Agent, in.Dir
		st.Status = state.Starting
		st.LastError, st.Hint, st.SessionURL, st.Capacity = "", "", "", ""
		st.NextRetryAt = time.Time{}
	})
	if err := cmd.Start(); err != nil {
		pw.Close()
		s.store.Update(in.Name, func(st *state.Instance) { st.LastError = err.Error() })
		return true
	}
	s.store.Update(in.Name, func(st *state.Instance) {
		st.PID = cmd.Process.Pid
		st.StartedAt = time.Now()
	})
	fmt.Fprintf(logw, "%s --- started pid %d: claude %s\n", stamp(), cmd.Process.Pid, strings.Join(ClaudeArgs(in), " "))

	scanDone := make(chan struct{})
	var fatalSeen bool
	go func() {
		defer close(scanDone)
		fatalSeen = s.scanClaude(pr, logw, in)
	}()

	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait(); pw.Close() }()

	var err2 error
	select {
	case err2 = <-waitErr:
	case <-ctx.Done():
		stopGroup(cmd.Process.Pid, waitErr)
		err2 = ctx.Err()
	}
	<-scanDone

	exit := "exited"
	if err2 != nil {
		exit = err2.Error()
	}
	fmt.Fprintf(logw, "%s --- %s\n", stamp(), exit)
	s.store.Update(in.Name, func(st *state.Instance) {
		st.LastExit = time.Now().Format(time.RFC3339) + " " + exit
		if ctx.Err() == nil {
			st.Restarts++
		}
	})
	return fatalSeen
}

// scanClaude reads the TUI output, writes a cleaned log and updates state.
func (s *Supervisor) scanClaude(r io.Reader, logw io.Writer, in config.Instance) (fatal bool) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	last := ""
	for sc.Scan() {
		line := strings.TrimSpace(ansiRe.ReplaceAllString(sc.Text(), ""))
		if line == "" {
			continue
		}
		if line != last {
			fmt.Fprintf(logw, "%s %s\n", stamp(), line)
			last = line
		}
		hint := fatalHint(line, in.Dir)
		isErr := strings.HasPrefix(line, "Error:") || strings.HasPrefix(strings.ToLower(line), "error")
		if hint != "" && isErr {
			fatal = true
		}
		s.store.Update(in.Name, func(st *state.Instance) {
			st.LastOutputAt = time.Now()
			switch {
			case strings.Contains(line, "Connected"):
				st.Status = state.Connected
			case strings.Contains(line, "Reconnecting"), strings.Contains(line, "Connecting"):
				st.Status = state.Connecting
			}
			if m := capacityRe.FindStringSubmatch(line); m != nil {
				st.Capacity = m[1] + "/" + m[2]
			}
			if m := sessionRe.FindString(line); m != "" {
				st.SessionURL = m
			}
			if isErr {
				st.LastError = line
				if hint != "" {
					st.Hint = hint
				}
			}
		})
	}
	return fatal
}

// stopGroup asks the process group to stop (SIGINT, like Ctrl-C), then kills it.
func stopGroup(pid int, waitErr <-chan error) {
	_ = syscall.Kill(-pid, syscall.SIGINT)
	select {
	case <-waitErr:
		return
	case <-time.After(10 * time.Second):
	}
	_ = syscall.Kill(-pid, syscall.SIGTERM)
	select {
	case <-waitErr:
		return
	case <-time.After(5 * time.Second):
	}
	_ = syscall.Kill(-pid, syscall.SIGKILL)
	<-waitErr
}
