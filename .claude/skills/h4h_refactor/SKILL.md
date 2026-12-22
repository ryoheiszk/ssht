---
name: h4h_refactor
description: ベータ版。SPEC を含めた全体を DRY・KISS・YAGNI で見直し、行数を減らし結合度を下げ凝縮度を上げる案を出す。ファイルは変えない
argument-hint: "[--all]"
---

# refactor

## 最初に
- 毎回、冒頭で「/h4h_refactor はベータ版です。中身は今後変わります」と表示する

## 位置づけ
- /h4h_review は単一ワークフロー（葉）の動作チェック。/h4h_refactor は SPEC を含めた全体の見直し
- DRY・KISS・YAGNI を最も遵守すべき方針とする

## やること
1. 仕様から見る。DRY・KISS・YAGNI を阻害している SPEC を特定するところから始める
   - DRY: 同じ概念を複数の SPEC が持つ
   - KISS: 例外・特例・場合分け
   - YAGNI: 参照の少ない機能、使われていないオプション
   - 消したときの波及は `h4h_spec.py impact <n>...`
   - 葉の executor も見る（`h4h_spec.py list`）。algo が望ましい。algo-and-llm・llm の葉は、決定論にできる部分をスクリプトへ移す案を出す。モデルが十分に遂行できるなら llm でもよい
2. 測る: `python .claude/skills/h4h_refactor/measure.py [--all]`。総行数と、100 行超え（warning）・300 行超え（critical）。既定は上位 10 件。見直し後と比べるため、数字を示す
3. 実装から見る。重複・結合度（ファイルをまたぐ参照の数）・凝縮度（1 ファイルが持つ概念の数）・使われていないコード
4. 見る役は h4h_reviewer サブエージェント。問いは上の 1・3
5. 提案だけ出す。削れる行数の見込み付きで、優先順に並べる。ファイルは変えない
- H4H の配布物（.claude/ の h4h_）が出たら、自分で直さず /h4h_reflect へ回す。再 install で上書きされるため

## 終わり
- 仕様が変わるものは /h4h_grill、振る舞いを変えない実装の整理は /h4h_draw を勧める
