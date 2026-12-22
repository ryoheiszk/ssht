---
name: h4h_testify
description: 仕様ループ。葉の SPEC のテスト仕様を案として示し、承認後に台帳へ書いて tests/ に実装する
argument-hint: "[番号...]"
---

# testify

## やること
- 開発物はハーネスとシステムを区別せず、並列に扱う
- 対象: 引数の番号。無ければ `python .claude/scripts/h4h_spec.py todo` の「テスト仕様なし」「テスト仕様が古い」「テスト参照なし」
- `h4h_spec.py show <n>...` で SPEC と文脈を読む
- 方針: 自動か手動か、テストの粒度を番号付きで聞く
- 案: テスト仕様を会話に示すだけにする。台帳に書かない
- 承認後: `h4h_spec.py test <n> "<文>"` で台帳へ書く
  - 同時に executor を AI が決めて付ける。承認の対象にしない: `h4h_spec.py test <n> ["<文>"] --executor algo|algo-and-llm|llm`。algo は決定論、algo-and-llm は混在、llm は非決定論
- 実装: 承認済みのものだけ tests/ に書く。構成は自由
  - 確かめる SPEC を [[SPEC-n]] で参照する
  - 実装前なので、失敗してよい

## 終わり
- /h4h_draw に進む
