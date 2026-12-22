---
name: h4h_draw
description: 実装ループ。承認済みの SPEC に忠実に 1 回実装する
argument-hint: "[番号...]"
---

# draw

## 調べ方
- 一覧: `python .claude/scripts/h4h_spec.py list`
- 対象と親: `h4h_spec.py show <n>...`
- 着手できる葉: `h4h_spec.py draw`
- 残りの作業: `h4h_spec.py todo`

## やること
- `h4h_spec.py draw` に出る葉だけを実装する。引数があればその中の番号だけ
- 出ない葉には着手せず、`h4h_spec.py todo` に従って /h4h_ready か /h4h_testify を勧める
- 生成物・秘密情報が .gitignore に入っているかを git status で確かめる。要るものはプロジェクトによる
- SPEC に忠実に実装する。SPEC に無い判断が要れば着手せず、`python .claude/scripts/h4h_backlog.py add -- 'draw: <内容>'` で backlog に入れてこのシーケンスを終える。本文の ' は '\'' に置き換える。/h4h_ticketify でチケットにしてから /h4h_grill で進める
- 実装した箇所に [[SPEC-n]] を付ける。編集すると applied に移る
- 古い前提などで agreed に戻った葉は、実装と tests/ を見直す。そのままでよければ編集せず `h4h_spec.py apply <n>...` で applied に戻す。断られたら理由に従う
- tests/ を実行する

## 終わり
- /h4h_review を提案する
