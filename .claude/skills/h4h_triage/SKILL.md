---
name: h4h_triage
description: 改良ループ。backlog の issue を仕分け、半分以上を外す。案を表で示してユーザーが一括で承認する
---

# triage

## 前提
- 雑多で質の低い issue も入ってくる。大体半分以上は採用しないつもりで見る

## 調べ方
- issue の一覧: `python .claude/scripts/h4h_backlog.py list`。python が無ければ python3 か py

## やること
1. 一覧の全体を見て、issue ごとに「外す・残す」の案を表で示す。外すものには理由を添える。似た issue は片方を外す
2. ユーザーが一括で承認する。1 件ずつは聞かない。直したい行だけ言ってもらう
3. 外す: `h4h_backlog.py drop <issue>... --reason "<理由>"`。理由の例: 質が低い・重複: issue 3

## 終わり
- 残した issue を伝える。ここで止めて放っておいてもよい
- 次は rules の readme に従う
