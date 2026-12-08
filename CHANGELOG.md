# Changelog

## Unreleased

- Japanese translations of all docs (`docs/ja/`).

## 0.1.1

- Documentation: configuration reference, per-agent setup, services,
  troubleshooting, Japanese README, security policy, contributing guide,
  issue templates.

## 0.1.0

First release.

- Supervise Claude Code (`claude remote-control`), GitHub Copilot CLI
  (macOS/Linux, in a pseudo-terminal) and Antigravity CLI (`agy`) hosts.
- Restart with backoff; slow retries when the user must act.
- `init`, `check`, `run`, `status`, `logs`, `service install`.
- Services: systemd (Linux), launchd (macOS), Task Scheduler (Windows).
- Builds for Linux, macOS and Windows on amd64 and arm64.
