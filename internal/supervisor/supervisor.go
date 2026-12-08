// Package supervisor keeps Remote Control hosts alive.
package supervisor

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/lets2009/machiuke-ai/internal/config"
	"github.com/lets2009/machiuke-ai/internal/proc"
	"github.com/lets2009/machiuke-ai/internal/state"
)

const (
	minBackoff   = 5 * time.Second
	maxBackoff   = 5 * time.Minute
	healthyAfter = 10 * time.Minute
	maxLogBytes  = 10 << 20
)

// Supervisor runs every enabled instance in its own goroutine.
type Supervisor struct {
	cfg         *config.Config
	stateDir    string
	store       *state.Store
	claudePath  string
	agyPath     string
	copilotPath string
	logger      *log.Logger
}

// New prepares a supervisor. It resolves agent binaries up front so a
// missing CLI is reported clearly instead of as a restart loop.
func New(cfg *config.Config, stateDir string, logger *log.Logger) (*Supervisor, error) {
	s := &Supervisor{cfg: cfg, stateDir: stateDir, logger: logger}
	for _, in := range cfg.Instances {
		if in.Disabled {
			continue
		}
		switch in.Agent {
		case config.AgentClaude:
			if s.claudePath == "" {
				p, err := ResolveBinary(cfg.ClaudePath, "claude")
				if err != nil {
					return nil, err
				}
				s.claudePath = p
			}
		case config.AgentCopilot:
			if s.copilotPath == "" {
				p, err := ResolveBinary(cfg.CopilotPath, "copilot")
				if err != nil {
					return nil, err
				}
				s.copilotPath = p
			}
		case config.AgentAgy:
			if s.agyPath == "" {
				p, err := ResolveBinary(cfg.AgyPath, "agy")
				if err != nil {
					return nil, err
				}
				s.agyPath = p
			}
		}
	}
	return s, nil
}

// ResolveBinary returns the configured path or looks the name up in PATH.
func ResolveBinary(configured, name string) (string, error) {
	if configured != "" {
		p := config.ExpandHome(configured)
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("%s_path %s: %w", name, p, err)
		}
		return p, nil
	}
	p, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("`%s` not found in PATH (set %s_path in the config)", name, name)
	}
	return p, nil
}

// Run blocks until ctx is cancelled and all instances have stopped.
func (s *Supervisor) Run(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Join(s.stateDir, "logs"), 0o700); err != nil {
		return err
	}
	unlock, err := lockDir(s.stateDir)
	if err != nil {
		return err
	}
	defer unlock()

	s.store = state.NewStore(s.stateDir)
	var wg sync.WaitGroup
	for _, in := range s.cfg.Instances {
		in := in
		s.store.Update(in.Name, func(st *state.Instance) {
			st.Agent, st.Dir = in.Agent, in.Dir
			st.Status = state.Starting
			if in.Disabled {
				st.Status = state.Disabled
			}
		})
		if in.Disabled {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch in.Agent {
			case config.AgentClaude:
				s.runClaude(ctx, in)
			case config.AgentAgy:
				s.runAgy(ctx, in)
			case config.AgentCopilot:
				s.loop(ctx, in, s.copilotOnce)
			}
		}()
		s.logf("%s: supervising (%s)", in.Name, in.Agent)
	}
	wg.Wait()
	s.logf("all instances stopped")
	return nil
}

// loop runs once() again and again until ctx ends, waiting longer after
// quick failures and much longer after failures the user has to fix.
func (s *Supervisor) loop(ctx context.Context, in config.Instance, once func(context.Context, config.Instance) bool) {
	bo := newBackoff()
	for {
		started := time.Now()
		fatal := once(ctx, in)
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

func (s *Supervisor) logf(format string, a ...any) {
	if s.logger != nil {
		s.logger.Printf(format, a...)
	}
}

// lockDir prevents two supervisors from running with the same state dir.
func lockDir(dir string) (func(), error) {
	return proc.Lock(filepath.Join(dir, "supervisor.lock"))
}

// LogPath is where an instance's cleaned output goes.
func LogPath(stateDir, name string) string {
	return filepath.Join(stateDir, "logs", name+".log")
}

func openLog(stateDir, name string) (io.WriteCloser, error) {
	p := LogPath(stateDir, name)
	if fi, err := os.Stat(p); err == nil && fi.Size() > maxLogBytes {
		_ = os.Rename(p, p+".1")
	}
	return os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
}

func stamp() string { return time.Now().Format("2006-01-02 15:04:05") }

type backoff struct{ cur time.Duration }

func newBackoff() *backoff { return &backoff{} }
func (b *backoff) reset()  { b.cur = 0 }
func (b *backoff) next() time.Duration {
	if b.cur == 0 {
		b.cur = minBackoff
	} else {
		b.cur *= 2
		if b.cur > maxBackoff {
			b.cur = maxBackoff
		}
	}
	return b.cur
}
