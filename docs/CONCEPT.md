# CONCEPT

[[SPEC-1>>
## ssht
- 名前は ssht。画面のタイトル・リポジトリも ssht（pocket-tunnel はやめた）
- SSH トンネルを貼る常駐アプリ。めっちゃシンプルに
- 接続先との間で、scp でファイル・フォルダーをダウンロード・アップロードすることもできる
- `PORT=8766;ssh -N -L "$PORT:127.0.0.1:$PORT" d00-rsf002a` のような操作を、~/.ssh/config を読みつつマウスでポチポチできるようにする
- MyGo（github.com/egoist/mygo）で作る。メニューだけでなく GUI を持ち、MyGo の持ち味を活かす
- 対象は Windows と Mac
<<]]
