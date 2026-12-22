---
name: h4h_review
description: 実装ループの収束。実装を h4h_reviewer サブエージェントで敵対的にレビューする
argument-hint: "[番号...]"
---

# review

## やること
- 対象: 引数の番号。無ければ applied の SPEC
- h4h_reviewer サブエージェントを起動する
  - 関連の強い SPEC はまとめて 1 体に渡してよい。目安は 3〜5 体
  - 渡すもの: `python .claude/scripts/h4h_spec.py show <n>` の出力、実装と tests/ の場所
  - 問い: SPEC の通りか。抜け・過剰・矛盾はないか。コーディング原則と開発環境・運用の不備も見る
  - 生成物・秘密情報が .gitignore に入っているかも見る
- 指摘をまとめてユーザーに示す
- 最後に `h4h_spec.py todo`

## 終わり
- 指摘を種類で分けて示し、どれから進めるかを聞く
  - 実装の不具合（承認済み SPEC の通りでない）→ /h4h_draw
  - SPEC の抜け・矛盾 → `python .claude/scripts/h4h_backlog.py add -- 'review: <内容>'` で backlog に入れ、このシーケンスを終える。本文の ' は '\'' に置き換える。/h4h_ticketify でチケットにしてから /h4h_grill で進める
  - テストの抜け → /h4h_testify
- 指摘が無ければ合格と伝える
