# 常駐させる

[English](../service.md)

`machiuke run` は前面で動きます（Ctrl-C で全部止まります）。ログイン時に自動で起動し、落ちても立ち上げ直すようにするには、ユーザー単位の常駐の設定を書き出します。

```sh
machiuke check                    # 先に NG をなくしておく
machiuke service install          # 既定以外の設定ファイルなら --config <パス>
```

`service install` は設定を書き出し、有効にするコマンドを表示するだけです。自分で有効にはしません。

実行したシェルの `PATH` が常駐の設定に書き込まれます。これで常駐からも `claude`・`copilot`・`agy` が見つかります。
CLI の場所を変えたら、もう一度 `machiuke service install` を実行するか、設定ファイルに `*_path` を書いてください。

## Linux（systemd のユーザー単位）

`~/.config/systemd/user/machiuke.service` に書き出します。

```sh
systemctl --user daemon-reload
systemctl --user enable --now machiuke.service
sudo loginctl enable-linger "$USER"     # サーバー：ログインしていなくても動かし続ける
```

| やること | コマンド |
|---|---|
| 状態を見る | `systemctl --user status machiuke` ／ `machiuke status` |
| machiuke 本体のログ | `journalctl --user -u machiuke -f` |
| 設定を変えた後の再起動 | `systemctl --user restart machiuke` |
| 止める | `systemctl --user stop machiuke` |
| 外す | `systemctl --user disable --now machiuke && rm ~/.config/systemd/user/machiuke.service && systemctl --user daemon-reload` |

SSH でつないで `systemctl --user` を使うときは、`export XDG_RUNTIME_DIR=/run/user/$(id -u)` が必要なことがあります。

## macOS（LaunchAgent）

`~/Library/LaunchAgents/dev.machiuke.plist` に書き出します。machiuke 本体のログは `~/Library/Logs/machiuke.log` に出ます。

```sh
launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/dev.machiuke.plist
```

| やること | コマンド |
|---|---|
| 状態を見る | `launchctl print gui/$(id -u)/dev.machiuke` ／ `machiuke status` |
| 設定を変えた後の再起動 | `launchctl kickstart -k gui/$(id -u)/dev.machiuke` |
| 止めて外す | `launchctl bootout gui/$(id -u)/dev.machiuke && rm ~/Library/LaunchAgents/dev.machiuke.plist` |

プロジェクトが外付けディスクにある場合、常駐のプロセスが初めて開くときに macOS が許可を求めることがあります。許可しないと受け手が起動できません。

## Windows（タスクスケジューラ）— 実機ではまだ試していません

`%LocalAppData%\machiuke\machiuke-task.xml` に書き出します。ログオン時に自分のユーザーで、ウィンドウを出さずに（`conhost --headless`）起動し、失敗したらタスクスケジューラが立ち上げ直します。
machiuke 本体のログは `%LocalAppData%\machiuke\machiuke.log` に出ます。

```bat
schtasks /Create /TN machiuke /XML "%LocalAppData%\machiuke\machiuke-task.xml" /F
schtasks /Run /TN machiuke
```

| やること | コマンド |
|---|---|
| 状態を見る | `schtasks /Query /TN machiuke` ／ `machiuke status` |
| 止める | `schtasks /End /TN machiuke` |
| 外す | `schtasks /End /TN machiuke` の後に `schtasks /Delete /TN machiuke /F` |

このタスクはログオンしている間だけ動きます。電源の設定でスリープしないようにしておくと、受け手につながり続けます。

## パソコンをつながる状態に保つ

どの AI でも、受け手のパソコンが起きていてネットにつながっている必要があります。スマホから使いたいパソコンは、スリープしない設定にしてください。
