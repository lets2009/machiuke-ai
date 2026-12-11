package supervisor

import (
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/lets2009/ai-desk-keeper/internal/config"
	"github.com/lets2009/ai-desk-keeper/internal/state"
)

const agyPollInterval = time.Minute

var agyStatusRe = regexp.MustCompile(`(?i)daemon status:\s*(.+)`)

// AgyStatus runs `agy remote-control status` and returns the daemon status
// text (e.g. "running", "not running") plus the raw output.
func AgyStatus(ctx context.Context, bin string) (status, raw string, err error) {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "remote-control", "status").CombinedOutput()
	raw = strings.TrimSpace(string(out))
	if m := agyStatusRe.FindStringSubmatch(raw); m != nil {
		status = strings.ToLower(strings.TrimSpace(m[1]))
	}
	return status, raw, err
}

// runAgy makes sure the agy remote-control daemon is running. agy manages its
// own daemon, so deskkeeper only checks and starts it; it does not stop it.
func (s *Supervisor) runAgy(ctx context.Context, in config.Instance) {
	bo := newBackoff()
	for {
		wait := agyPollInterval
		status, raw, err := AgyStatus(ctx, s.agyPath)
		if ctx.Err() != nil {
			s.store.Update(in.Name, func(st *state.Instance) { st.Status = state.Stopped })
			return
		}
		switch {
		case err == nil && status == "running":
			bo.reset()
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Agent = in.Agent
				st.Status = state.Running
				st.LastError, st.Hint = "", ""
				st.CheckedAt = time.Now()
				st.NextRetryAt = time.Time{}
			})
		default:
			startErr := s.agyStart(ctx, in)
			wait = bo.next()
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Agent = in.Agent
				st.Status = state.Backoff
				st.Restarts++
				st.CheckedAt = time.Now()
				st.LastError = "daemon status: " + firstNonEmpty(status, raw)
				if startErr != "" {
					st.Status = state.Error
					st.LastError = startErr
					st.Hint = "run `agy remote-control start` by hand to see what it needs (sign-in, permissions)"
				}
				st.NextRetryAt = time.Now().Add(wait)
			})
		}
		select {
		case <-ctx.Done():
			s.store.Update(in.Name, func(st *state.Instance) { st.Status = state.Stopped })
			return
		case <-time.After(wait):
		}
	}
}

func (s *Supervisor) agyStart(ctx context.Context, in config.Instance) string {
	args := []string{"remote-control", "start", "--name", in.Name}
	if in.LoginScoped {
		args = append(args, "--session")
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(cctx, s.agyPath, args...).CombinedOutput()
	s.logf("%s: agy %s: %s", in.Name, strings.Join(args, " "), strings.TrimSpace(string(out)))
	if err != nil {
		return strings.TrimSpace(err.Error() + ": " + string(out))
	}
	return ""
}

func firstNonEmpty(a ...string) string {
	for _, s := range a {
		if s != "" {
			return s
		}
	}
	return ""
}
