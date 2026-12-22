# ssht

SSH のローカルポート転送（`ssh -N -L p:127.0.0.1:p host`）を、トレイから開く小さな画面で貼る常駐アプリ。ssh config のホストとの間で、scp によるファイルのダウンロード・アップロードもできる。ホストは `~/.ssh/config` から選ぶ。[MyGo](https://github.com/egoist/mygo) のネイティブ UI で作っている。

## 前提
- Windows 10 以降（OpenSSH クライアント）。Mac 版はコードのみ対応で、リリースはまだ
- scp には OpenSSH 9.0 以降を勧める（`ssh -V` で確かめる）。古い Windows の標準（8.x 以前）は旧プロトコルで、空白や `$()` を含むリモートのパスをリモートのシェルが解釈する
- scp のリモートは sh 系のシェル（bash・zsh など）を前提にする
- 鍵か ssh-agent でパスワードなしに接続できること
- 初めてのホストは、一度手で `ssh <host>` して host key を登録しておく

## 入手
- [Releases](https://github.com/ryoheiszk/ssht/releases) の `ssht-<版>-windows-amd64.zip` を展開して `ssht.exe` を起動する
- 署名していないため、初回は SmartScreen が「Windows によって PC が保護されました」と出す。「詳細情報」→「実行」で起動できる
- zip と一緒に置いた `SHA256SUMS.txt` で改ざんを確かめられる: `Get-FileHash ssht-*.zip`

## ビルド
```powershell
./build.ps1
```
`dist/ssht.exe` ができる。Go は go.mod の版（1.27.3 以上）が自動で入る。

## 使い方
- トレイのアイコンをクリックすると画面が開く。ほかをクリックするか Esc で隠れる。右クリックで「開く」「終了」
- 画面は「ssh -L」（トンネル）と「scp」（転送）のタブで切り替える
- 追加: ホスト（入力すると ssh config から候補が出る）とポートを入れて「追加」。すぐ貼る
- ホストの候補は ↑↓ で選び、Tab か Enter で確定する
- 接続中の行の ↗ で `http://localhost:ポート` をブラウザーで開く
- スイッチで ON/OFF。ON の間は切れても 5 秒ごとに再接続。状態は「停止」「接続待ち」「接続中」
- 同じポートは 1 ホストだけ ON。別のホストで ON にすると前のは OFF になる
- アイコンは緑が接続中あり、灰色がなし
- ログイン時に起動: スタートアップフォルダにショートカットを置く（Mac は LaunchAgent）
- 設定: `%APPDATA%\ssht\tunnels.json`。ON だったトンネルは次の起動で貼り直す
- 2 回起動すると、動いている方の画面が開く

## scp
- ホストは ssh -L と同じく ssh config から選ぶ。トンネルは要らない
- 候補は ↑↓ でスクロールして全件をたどれる
- 上がリモートのパス、下がローカルのパス。間のボタンで向きを切り替える（↓ ダウンロード・↑ アップロード）。転送先はフォルダーを指す
- パスを打つと候補が出る。↑↓ で選び、Tab で確定（選んでいなければ一番上）。Enter か「転送」で始める
- リモートの候補は `find` でまとめて取る（最初は 3 階層、掘った先は裏で全階層）。隠しファイルは `.` を打ったときだけ出る
- 転送先に同名があれば始めない。複数を並行で走らせられ、一覧に % とバイト数が出る
- 「中止」は途中まで送った物を消す。失敗したときは残す。終わった行は「消す」で一覧から消す

## つながらないとき
- 「接続待ち」のままなら、手で `ssh -N -L 8766:127.0.0.1:8766 <host>` を打って原因を見る（host key 未登録・鍵・ポート使用中など）

## リリース
```powershell
./release.ps1 v0.1.0
```
手元でビルドし、zip と SHA256SUMS.txt を gh で Release に上げる（GitHub Actions は使わない）。

## テスト
```powershell
go test ./tests
```

## アイコン
[Lucide](https://lucide.dev) の cable（ISC License）。

---

本プロジェクトは H4H（Harness for Harness）で開発しており、仕様の一部は H4H に依存しています。詳しくは [.claude/rules/h4h_readme.md](.claude/rules/h4h_readme.md) を参照してください。
