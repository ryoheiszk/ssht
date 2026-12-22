# SPEC

## 何
- 用語・ループ・コマンドは rules/h4h_readme.md
- シンボルは見出しにしたい粒だけ。それ以外は詳細
- docs 以外（コード等）のシンボルは参照。実装・テストした箇所に付ける
  - コードはその言語のコメントで書く。Markdown は行末
- 葉は実装と tests/ の両方から参照される。親は子が全て満たせば満たす
- テスト仕様は葉だけに書く。葉では必須

## ステータス
- drafted: 未承認
- agreed: 承認済み。未実装か、描き直し待ち。古い前提の葉は、再承認すると applied から戻る。/h4h_draw の中で描き直す。実装がそのままでよければ、`h4h_spec.py apply <n>...` で applied に戻す
- applied: docs・tests・除外したもの以外でシンボルを含む編集をすると自動で移る
  - SPEC 参照を含む編集は Edit・Write で行う。Bash の編集では applied に移らない
- changed: 承認後に docs の定義が変わった。再承認が要る

## ワークフロー
- 承認は親と depends 先から順。ユーザーの指示なしに承認しない。進行と判断を任された範囲に限り、looper として承認してよい
- docs・実装・tests の変更は、対応するスキル（grill・specify・ready・testify・draw）を起動してから行う。スキルの外では変えない

## 関係
- parent: 分解。親は 1 つ。承認は親と depends 先から。文脈には親を根まで辿る
- depends: 別の枝の前提。親子だけでは文脈に入らないため置く。例: A の API が B の DB を読む
  - 文脈には依存先と、その親 1 つまで
- Read・編集時、登場する SPEC に上の範囲を足して文脈へ渡す

## 自動
- .claude/h4h_specs.sqlite3 の Edit・Write は拒否される。Bash でも書き換えない
- [[ ]] の無いシンボルを含む編集は拒否される。除外したもの（rules/h4h_readme.md）は対象外
- 応答終了時・コミット時、lint 違反で止める
- 起動時・入力時、docs の手編集を検知して知らせる。起動時は looper 承認の残りも知らせる
