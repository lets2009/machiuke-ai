# Changelog

## 0.2.0

- **Renamed from Machiuke AI to AI Desk Keeper.** The command is now
  `deskkeeper` (was `machiuke`) and the repository is
  `lets2009/ai-desk-keeper`. Settings are copied from the old location
  (`machiuke/config.yaml`) automatically on first start. If you installed the
  old command as a service, remove that service and run
  `deskkeeper service install` again.
- **Desktop app (AI Desk Keeper)** for macOS, Windows and Linux: add folders,
  pick the AI, start/stop, see status, problems and logs; tray / menu bar icon;
  start at login; "Fix in terminal" opens the agent CLI for one-time setup.
- Packages: macOS .dmg (universal), Windows installer (per-user, no admin) and .zip, Linux .deb and .tar.gz.
- Supervisor can now start and stop hosts one by one (shared by the app and
  `deskkeeper run`).
- Japanese translations of all docs (`docs/ja/`).

## 0.1.1 (as Machiuke AI)

- Documentation: configuration reference, per-agent setup, services,
  troubleshooting, Japanese README, security policy, contributing guide,
  issue templates.

## 0.1.0 (as Machiuke AI)

First release.

- Supervise Claude Code (`claude remote-control`), GitHub Copilot CLI
  (macOS/Linux, in a pseudo-terminal) and Antigravity CLI (`agy`) hosts.
- Restart with backoff; slow retries when the user must act.
- `init`, `check`, `run`, `status`, `logs`, `service install`.
- Services: systemd (Linux), launchd (macOS), Task Scheduler (Windows).
- Builds for Linux, macOS and Windows on amd64 and arm64.
