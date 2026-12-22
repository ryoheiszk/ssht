---
name: h4h_specify
description: 仕様ループ。grill で書いた docs/ に、見出しにしたい粒だけ SPEC シンボルを付け、.claude/h4h_specs.sqlite3 に登録する
---

# specify

## やること
- docs/ の決まったことに、見出しにしたい粒だけシンボルを付ける。推測は書かない
- 採番: `python .claude/scripts/h4h_spec.py new [--parent n]` が返すシンボルを置く
- 書式
  - 単一行: 行内に [[SPEC-n]]
  - ブロック: [[SPEC-n>> の行から <<]] の行まで。<<]] は単独行に置く。行末には書けない
    - 例: 1 行目に `[[SPEC-n>>`、次に見出しと本文、最後の行に `<<]]` だけ
- 関係はざっくりでよい。精査は /h4h_graphify
- 終わったら `h4h_spec.py lint` で書式と台帳の整合を確認

## 終わり
- /h4h_graphify を提案する
