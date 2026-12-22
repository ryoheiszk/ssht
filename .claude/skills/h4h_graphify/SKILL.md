---
name: h4h_graphify
description: 仕様ループ。SPEC の親子・depends を精査し、グラフを整える。ユーザーに確認せず適用する
---

# graphify

## 関係
- parent: n の親が m。親は 1 つ。承認は親と depends 先から。文脈には親を根まで辿る
- depends: 別の枝の前提。文脈には依存先と、その親 1 つまで
  - 例: A の API が B の DB を読む

## やること
- `python .claude/scripts/h4h_spec.py list` で全体を見る
- h4h_reviewer サブエージェントに、関係の抜け・誤り・過剰を敵対的に指摘させる
  - 渡すもの: list の出力、上の関係の定義
- 指摘を吟味し、根拠のあるものだけ直す: `h4h_spec.py link <n> <m> [--kind depends]` / `h4h_spec.py unlink <n> <m>`
- 例外・上書きの SPEC は前提へ depends を張る。同じ親の子か depends にあれば矛盾しない。前提に SPEC が無ければ登録を提案する
- グラフはお任せ。ユーザーに確認せず適用する
- 結果として、変えた関係だけを示す

## 終わり
- /h4h_ready を提案する
