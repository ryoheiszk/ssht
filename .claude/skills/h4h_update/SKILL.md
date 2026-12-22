---
name: h4h_update
description: H4H の配布物を更新する。h4h install を試し、止まったら出力を見て LLM が調整する
---

# update

## やること
- 配布先のリポジトリで `h4h install --base <base> --kits <kits...>` を実行し、出力をそのまま示す。--base と --kits は .claude/h4h.json の base・kits を読んで同じ値を渡す。--base は必須。h4h.json に base が無ければ、lite か full をユーザーに選んでもらう。kits が無ければ --kits は省く
  - h4h が無ければ、`curl -fsSL https://h4h.rsfact.app/install.sh | sh`（Windows の PowerShell・コマンドプロンプトは `powershell -c "irm https://h4h.rsfact.app/install.ps1 | iex"`）で入れ、`h4h login <token>` で認証するよう案内する。install.sh が足した PATH は今のセッションには効かないので、Claude Code を再起動してから続ける。入っているのに「h4h が無い」と出るのも同じ理由。install するのは 1 人でよく、他のメンバーには h4h は要らない
  - 新しい H4H を取るには、先に `h4h upgrade` で h4h 自体を更新する。SessionStart の「/h4h_update でハーネス性能を向上させられます。」は、入っている h4h の版と配布先の版が違うこと
  - 2 回目以降は更新。h4h の版と h4h.json の版が同じで、ベースハーネス・スキルキットも同じなら「既に最新です」と出て、フルセットでは pre-commit だけ設置する。配布先で足したファイルは残る。install はファイルを消さない。廃止したファイルは後方互換の案内の対策に従って消す
- 通れば完了
- 後方互換の案内が出たら、install は止まらず記録を進めている。出力に出た対策を、書かれた順にこの応答の中で当てる。判定し直さない。判定は install だけが行う
- h4h install を直接打って対策を当て損ねたら、h4h.json の版が進んでいて二度と出ない。git で install の前に戻し、/h4h_update からやり直す
- 止まったら、出力を見ながらじっくり調整する。未コミットなら、コミットするよう案内して止まる。配布物の h4h_* は検知せず上書きされる。h4h_* に自前の改修が混ざっていたら git diff で見つけ、h4h_ の付かないファイルへ移すか、H4H への改善提案にする
- スキルキット（用途別のスキル・rules のまとまり）を足すなら、今の kits に足して `--kits <名前>...`。一覧は `h4h install -h`。スキルキットだけ（ベースハーネス無し）では入らない
- スキルキットを外すなら、今の kits から除いて install し、そのスキルキットのファイル（.claude/skills/h4h_<スキルキット名>_*・.claude/rules/h4h_<スキルキット名>_*・.claude/scripts/h4h_<スキルキット名>_*）を消す。そのスキルキットの rules に外し方があれば従う。ファイルを消すだけでは記録に残り、次の更新で戻る
- スキルキットを足す・外す install は止まらずに通っても、配布物の h4h_* は上書きされる。前後で git diff を見て、自前の改修は h4h_ の付かないファイルへ移す
- ベースハーネス（ワークフローの骨格）を変えるなら `--base <名前>`（full・lite）。どちら向きでもよい。Lite は普段使いの初心者向け軽量セット、full は上級者向けフルセット。移った後は、hooks を効かせるため Claude Code を再起動するよう伝える

## 終わり
- 改変の記録など、次は rules の readme に従う
