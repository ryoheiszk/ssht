---
name: h4h_ticketify
description: 改良ループ。アーカイブしていない issue を、既存のチケットとの整合性を全体で確かめたうえで、ユーザーと会話しながら plan と並び順付きのチケットに確定させ、grill につなぐ
---

# ticketify

## 調べ方
- issue の一覧: `python .claude/scripts/h4h_backlog.py list`。python が無ければ python3 か py
- チケットの並び: `h4h_backlog.py tickets`

## やること
1. 既存のチケットとの整合性を全体で確かめる。重なり・矛盾・前後関係を見る
2. issue ごとの優先度と必要性の判断を示す
3. ユーザーと会話しながら決める
   - 方針: `h4h_backlog.py plan <issue> "<plan>"`
   - チケット: `h4h_backlog.py ticket <issue> "<内容>" [--position n]`。並び順は backlog 全体の通し番号で、ユーザーと議論する。並べ替えは `move <ticket> <position>`
4. チケットにした issue は `h4h_backlog.py archive <issue>...`。チケットにしないと決めたものは `drop <issue>... --reason "<理由>"` で外す。残る issue は無い
5. `h4h_backlog.py lint` で、アーカイブしていない issue が残っていないか確かめて終える

## 終わり
- 先頭のチケットから grill につなぐ。grill が終わったら `h4h_backlog.py close <ticket>` で閉じる
- 次は rules の readme に従う
