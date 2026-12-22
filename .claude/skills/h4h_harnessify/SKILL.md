---
name: h4h_harnessify
description: ベータ版。full を install した既存のコードベースを H4H に合流させる。仕様を docs/ に洗い出し、looper として ready まで上げ、既存のコードと tests/ に SPEC 参照を付ける周回を回す
argument-hint: "[範囲のパス...]"
---

# harnessify

## 最初に
- 毎回、冒頭で「/h4h_harnessify はベータ版です。中身は今後変わります」と表示する
- 全てコミット済みでなければ止める。作業ブランチを切るよう勧める
- 引数のパスがあれば、その範囲だけを扱う
- looper として進めてよいか・範囲・コミットするかを、1 回だけ確かめる。スキルの起動は判断の承認ではないため

## 決まり
- 任された範囲は looper として進める。承認は `ready --approved_by looper`
- 既存のコードは変えない。例外は SPEC 参照のコメントを足すことだけ
- テストは足してよい。落ちたテストはコードを直さず `python .claude/scripts/h4h_backlog.py add -- 'harnessify: <内容>'` で backlog に入れる。本文の ' は '\'' に置き換える

## 周回
1. 洗い出す: /h4h_grill を looper が答えて回し、README・構成・コード・tests/ から仕様を docs/ に書く
2. /h4h_specify・/h4h_graphify
3. looper として /h4h_ready
4. /h4h_draw で、既存のコードと tests/ の該当箇所に SPEC 参照を付ける
5. /h4h_testify。テストの抜けを足す
6. `h4h_spec.py todo` と、参照の無いファイルを見て、次の周で粒度を直す
- 新しい SPEC が出なくなるか、3 周で止める

## 終わり
- 参照の付いたファイルの割合と、`h4h_spec.py list --approved_by looper` を示す
- 洗い出した仕様は推測なので、/h4h_grill でユーザーが見直すよう勧める
