# 常駐させる

[English](../service.md)

`deskkeeper run` は前面で動きます（Ctrl-C で全部止まります）。ログイン時に自動で起動し、落ちても立ち上げ直すようにするには、ユーザー単位の常駐の設定を書き出します。

```sh
deskkeeper check                    # 先に NG をなくしておく
deskkeeper service install          # 既定以外の設定ファイルなら --config <パス>
```

`service install` は設定を書き出し、有効にするコマンドを表示するだけです。自分で有効にはしません。

実行したシェルの `PATH` が常駐の設定に書き込まれます。これで常駐からも `claude`・`copilot`・`agy` が見つかります。
CLI の場所を変えたら、もう一度 `deskkeeper service install` を実行するか、設定ファイルに `*_path` を書いてください。

## Linux（systemd のユーザー単位）

`~/.config/systemd/user/deskkeeper.service` に書き出します。

```sh
systemctl --user daemon-reload
systemctl --user enable --now deskkeeper.service
sudo loginctl enable-linger "$USER"     # サーバー：ログインしていなくても動かし続ける
```

| やること | コマンド |
|---|---|
| 状態を見る | `systemctl --user status deskkeeper` ／ `deskkeeper status` |
| deskkeeper 本体のログ | `journalctl --user -u deskkeeper -f` |
| 設定を変えた後の再起動 | `systemctl --user restart deskkeeper` |
| 止める | `systemctl --user stop deskkeeper` |
| 外す | `systemctl --user disable --now deskkeeper && rm ~/.config/systemd/user/deskkeeper.service && systemctl --user daemon-reload` |

SSH でつないで `systemctl --user` を使うときは、`export XDG_RUNTIME_DIR=/run/user/$(id -u)` が必要なことがあります。

## macOS（LaunchAgent）

`~/Library/LaunchAgents/dev.deskkeeper.plist` に書き出します。deskkeeper 本体のログは `~/Library/Logs/deskkeeper.log` に出ます。

```sh
launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/dev.deskkeeper.plist
```

| やること | コマンド |
|---|---|
| 状態を見る | `launchctl print gui/$(id -u)/dev.deskkeeper` ／ `deskkeeper status` |
| 設定を変えた後の再起動 | `launchctl kickstart -k gui/$(id -u)/dev.deskkeeper` |
| 止めて外す | `launchctl bootout gui/$(id -u)/dev.deskkeeper && rm ~/Library/LaunchAgents/dev.deskkeeper.plist` |

プロジェクトが外付けディスクにある場合、常駐のプロセスが初めて開くときに macOS が許可を求めることがあります。許可しないと受け手が起動できません。

## Windows（タスクスケジューラ）— 実機ではまだ試していません

`%LocalAppData%\deskkeeper\deskkeeper-task.xml` に書き出します。ログオン時に自分のユーザーで、ウィンドウを出さずに（`conhost --headless`）起動し、失敗したらタスクスケジューラが立ち上げ直します。
deskkeeper 本体のログは `%LocalAppData%\deskkeeper\deskkeeper.log` に出ます。

```bat
schtasks /Create /TN deskkeeper /XML "%LocalAppData%\deskkeeper\deskkeeper-task.xml" /F
schtasks /Run /TN deskkeeper
```

| やること | コマンド |
|---|---|
| 状態を見る | `schtasks /Query /TN deskkeeper` ／ `deskkeeper status` |
| 止める | `schtasks /End /TN deskkeeper` |
| 外す | `schtasks /End /TN deskkeeper` の後に `schtasks /Delete /TN deskkeeper /F` |

このタスクはログオンしている間だけ動きます。電源の設定でスリープしないようにしておくと、受け手につながり続けます。

## パソコンをつながる状態に保つ

どの AI でも、受け手のパソコンが起きていてネットにつながっている必要があります。スマホから使いたいパソコンは、スリープしない設定にしてください。
