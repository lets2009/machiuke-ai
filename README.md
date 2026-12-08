# Machiuke AI

[日本語](README.ja.md) · [Docs](docs/) · [Releases](https://github.com/lets2009/machiuke-ai/releases)

**Keep your AI coding agents reachable.** Machiuke AI (`machiuke`) runs and watches the
*Remote Control* hosts of AI coding CLIs on Windows, macOS and Linux, so
you can drive them from the vendors' own apps — on your phone, in a browser, or
in their desktop app.

> *Machiuke* (待ち受け) is Japanese for "standing by to receive".

machiuke is a process supervisor. It does **not** talk to any AI service, does
**not** handle your login, tokens or traffic, and does **not** modify the agent
CLIs. You sign in to each CLI yourself; machiuke only starts the official
binary, restarts it when it exits, and tells you what is wrong.

Not affiliated with Anthropic, GitHub, Google or any other vendor.

> **Status: early (v0.2).** Tested on macOS and Ubuntu 24.04 with Claude Code.
> Windows builds pass CI but have not been tried on a real machine yet.
> The desktop app is new in v0.2.
> Copilot CLI and agy support is experimental. Reports are welcome.

## Desktop app

Machiuke AI is a normal desktop app: install it, open it from your
applications menu, add a project folder, pick the AI, and it keeps the host
running. Closing the window keeps the hosts running in the tray / menu bar;
quit from the tray menu to stop them.

| OS | Download | Notes |
|---|---|---|
| macOS 13+ (Apple silicon and Intel) | `Machiuke-AI-<version>-macos-universal.dmg` | Not notarized yet: the first time, right-click the app → Open |
| Windows 10/11 | `Machiuke-AI-<version>-windows-amd64-setup.exe` | Installer, no administrator rights needed (a portable `.zip` is also provided) |
| Ubuntu 22.04+ / Debian 12+ | `machiuke-ai_<version>_amd64.deb` (or arm64) | `sudo apt install ./machiuke-ai_*.deb` |

The same packages also contain the `machiuke` command for servers and
scripts. See [docs/app.md](docs/app.md).

## Supported agents

| Agent | How machiuke runs it | Status |
|---|---|---|
| Claude Code | `claude remote-control` per folder, restarted on exit | supported |
| Antigravity CLI (`agy`) | makes sure `agy remote-control` daemon is running | supported (experimental) |
| GitHub Copilot CLI | `copilot` in a pseudo-terminal with incoming connections on, restarted on exit | supported on macOS / Linux (experimental) |
| Codex | — | not yet: phone control needs the ChatGPT desktop app, no CLI host mode is documented |

## Command-line version

For servers without a desktop. Download a binary from [Releases](https://github.com/lets2009/machiuke-ai/releases), or:

```sh
go install github.com/lets2009/machiuke-ai/cmd/machiuke@latest
```

The command is `machiuke`.

## Quick start

```sh
machiuke init          # writes ~/.config/machiuke/config.yaml
$EDITOR ~/.config/machiuke/config.yaml
machiuke check         # CLIs found? signed in? folders trusted?
machiuke run           # foreground; Ctrl-C stops every host
```

Run it as a user service so it starts at login and survives crashes:

```sh
machiuke service install
```

It writes the service definition and prints the commands to enable it
(details, stopping and removing: [docs/service.md](docs/service.md)):

| OS | Service | Enable with |
|---|---|---|
| Linux | systemd user unit | `systemctl --user enable --now machiuke.service` (+ `loginctl enable-linger` on servers) |
| macOS | LaunchAgent | `launchctl bootstrap gui/$UID ~/Library/LaunchAgents/dev.machiuke.plist` |
| Windows | Task Scheduler (at logon, hidden console) | `schtasks /Create /TN machiuke /XML <file> /F` |

Then:

```sh
machiuke status
machiuke logs <name>
```

## Configuration

```yaml
instances:
  - name: workstation          # shown in claude.ai/code
    agent: claude
    dir: ~/projects/app        # one Remote Control host per folder
    spawn: same-dir            # same-dir | worktree | session
    capacity: 8                # max concurrent sessions
    permission_mode: default   # passed to --permission-mode as-is

  - name: workstation-copilot
    agent: copilot             # macOS / Linux
    dir: ~/projects/app

  - name: workstation-agy
    agent: agy
    login_scoped: true         # agy remote-control start --session
```

All keys: [docs/configuration.md](docs/configuration.md).

Before the first run, do the one-time setup in each CLI yourself
([docs/agents.md](docs/agents.md)). machiuke reads these settings to warn you,
but never changes them:

- Claude Code: run `claude` in the folder and accept the workspace trust dialog.
- Copilot CLI: run `copilot` in the folder and choose "Yes, and remember this
  folder"; then open `/environments` > Incoming connections and turn on
  "Accept remote connections" and "Allow creating new sessions". Remote control
  must also be allowed for your GitHub account / organization.

## Files

| | Linux / macOS | Windows |
|---|---|---|
| Config | `~/.config/machiuke/config.yaml` (`$XDG_CONFIG_HOME`) | `%AppData%\machiuke\config.yaml` |
| State, logs | `~/.local/state/machiuke/` (`$XDG_STATE_HOME`) | `%LocalAppData%\machiuke\` |

## Documentation

- [Desktop app](docs/app.md)
- [Configuration reference](docs/configuration.md)
- [Setting up each agent](docs/agents.md)
- [Running as a service](docs/service.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Changelog](CHANGELOG.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

## Terms of use

You are responsible for following each vendor's terms. machiuke is designed to
stay inside them: every user signs in with their own account through the
vendor's own CLI, the CLI binaries run unmodified, and machiuke never collects,
stores or relays credentials.

## License

Apache License 2.0
