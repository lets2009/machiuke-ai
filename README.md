# machiuke

**Keep your AI coding agents reachable.** machiuke runs and watches the
*Remote Control* hosts of AI coding CLIs on your Linux (or macOS) machine, so
you can drive them from the vendors' own apps — on your phone, in a browser, or
in their desktop app.

> *machiuke* (待ち受け) is Japanese for "standing by to receive".

machiuke is a process supervisor. It does **not** talk to any AI service, does
**not** handle your login, tokens or traffic, and does **not** modify the agent
CLIs. You sign in to each CLI yourself; machiuke only starts the official
binary, restarts it when it exits, and tells you what is wrong.

Not affiliated with Anthropic, Google or any other vendor.

## Supported agents

| Agent | How machiuke runs it | Status |
|---|---|---|
| Claude Code | `claude remote-control` per folder, restarted on exit | supported |
| Antigravity CLI (`agy`) | makes sure `agy remote-control` daemon is running | supported (experimental) |
| GitHub Copilot CLI | — | planned |
| Codex | — | waiting for a CLI host mode on Linux |

## Install

Download a binary from Releases, or build it:

```sh
go build -o machiuke ./cmd/machiuke
```

## Quick start

```sh
machiuke init          # writes ~/.config/machiuke/config.yaml
$EDITOR ~/.config/machiuke/config.yaml
machiuke check         # CLIs found? signed in? folders trusted?
machiuke run           # foreground; Ctrl-C stops every host
```

Run it as a user service so it starts at login and survives crashes:

```sh
machiuke service install   # systemd user unit on Linux, LaunchAgent on macOS
systemctl --user daemon-reload
systemctl --user enable --now machiuke.service
sudo loginctl enable-linger "$USER"   # servers without a desktop login
```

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

  - name: workstation-agy
    agent: agy
    login_scoped: true         # agy remote-control start --session
```

Before the first run, open `claude` once in each folder and accept the
workspace trust dialog. machiuke reads that setting to warn you, but never
changes it.

## Files

- Config: `$XDG_CONFIG_HOME/machiuke/config.yaml`
- State and logs: `$XDG_STATE_HOME/machiuke/` (`state.json`, `logs/<name>.log`)

## Terms of use

You are responsible for following each vendor's terms. machiuke is designed to
stay inside them: every user signs in with their own account through the
vendor's own CLI, the CLI binaries run unmodified, and machiuke never collects,
stores or relays credentials.

## License

Apache License 2.0

---

## 日本語

machiuke は、AI コーディング CLI の **Remote Control（遠隔操作）の受け手**を、Linux／macOS
の上で起動し、落ちたら立ち上げ直し、状態を見せる常駐ツールです。操作は各社の公式アプリ
（claude.ai/code、Claude のスマホアプリ、Antigravity など）から行います。

- AI のサービスとは直接通信しません。ログイン・トークン・通信内容に触れません。
- 各 CLI は公式のまま起動します。ログインは利用者が各 CLI で行います。
- 使い方は上の Quick start と同じです（`init` → `check` → `run`、常駐は `service install`）。
