---
name: h4h_ready
description: 仕様ループ。docs/ の SPEC を親と depends 先から順に示し、承認して仕様を収束させる。任された範囲では looper として承認する
argument-hint: "[番号...]"
---

# ready

## 引数あり
- `python .claude/scripts/h4h_spec.py ready $ARGUMENTS` を実行し、結果を伝える。looper として承認するときは `h4h_spec.py ready --approved_by looper $ARGUMENTS`
- 親か depends 先が未承認のものは失敗する。前提から承認するよう伝える

## 引数なし
- `python .claude/scripts/h4h_spec.py queue` で承認できる SPEC を出す。親と depends 先が承認済みのものだけ出る
  - todo で「古い前提」の SPEC も出る。変わった前提と見比べ、見直してから再承認を聞く
  - 古い前提の applied の葉は、再承認すると agreed に戻り、/h4h_draw で描き直す。そう伝えてから聞く
- 出力をそのまま示し、承認する番号をユーザーに聞く
- 承認後、子が承認可能になるので queue を繰り返す
- 任された範囲では、ユーザーに聞かず、queue を looper として `ready --approved_by looper <番号>...` で自分で承認して進める。古い前提も見直してから承認する

## 削除
- 削除を指示されたら `python .claude/scripts/h4h_spec.py rm <番号>...` で、消える子孫と、残る depends 元・参照を示す
- 確認が取れたら `--yes` を付けて実行する
- 残る depends 元・参照は、ユーザーに対処を聞く

## 代理
- ユーザーが明示的に承認を指示した番号だけ、代わりに実行してよい
- 自分の判断で承認しない。ただし進行と判断を任された範囲では、looper として `ready --approved_by looper <番号>...` で承認してよい
- looper 承認の残りは `h4h_spec.py list --approved_by looper` で出る。ユーザーが見直したら、--approved_by を付けずに ready <番号> で承認し直す

## 終わり
- queue が空になったら README.md の書き直しを提案し、/h4h_testify に進む
