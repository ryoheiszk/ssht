# H4H（Harness for Harness）
- H4H の docs/ を凝縮した AI 向けの説明。人間向けは /h4h_tutorial
- CLAUDE.md と同じ優先度で従う。スキルの次の手順はここに書く

## コンセプト
- Claude Code 用ハーネスを作るハーネス。ハーネスはモデル以外の全て（CLAUDE.md・.claude/・hooks・skills・rules・agents・MCP）
- 配布先が、その場に合ったハーネスを作るための土台。共通の .claude/ を install する
- 用途例: 業務をハーネスだけで回す（経理）・ヒアリングからモックを作る・仕様を固めてから実装させる
- 仕様が正。開発物（ハーネス・システム）は仕様の一表現で、必ずテスト可能であるべき
- docs/ が仕様の原点。SPEC と台帳で、LLM による仕様の非決定的な書き換えを防ぐ
- 人間の注意は希少。AI は根拠を示せる点を決めきり、残りだけ聞く
- 決定論にできる処理はスクリプトに分け、全て人間もコマンドで実行できるようにする

## ループ
- 仕様ループ: 仕様の発散と収束。grill → specify → graphify → ready → testify。/h4h_grill の次は /h4h_specify を提案する
- 実装ループ: 実装の発散と収束。draw ⇄ review を手動で回し、収束へ向かう
- 改良ループ: 具体（このハーネス）から抽象（H4H）への還流。/h4h_reflect が確認せず backlog に入れ、元の作業に戻る。/h4h_draw・/h4h_review・/h4h_harnessify も、次のチケットで grill する物を backlog に入れる。溜まったら /h4h_triage で半分以上を外す。/h4h_ticketify が残りをチケットにし、先頭のチケットから /h4h_grill につなぐ。異論・訂正・疑問が条件。hook が毎回促し、応答の最後に「ハーネス自己改良:」の行を求める
- backlog は SPEC の台帳と結合しない。backlog を作らずに grill から着手してもよい
- looper: ユーザーから進行と判断を任された AI。任された範囲のループを回す。その承認は台帳に looper として残る
- 関係・ステータス・承認の決まり: rules/h4h_spec.md

## 用語集
- 配布元・配布先: H4H のリポジトリと、install した先
- ベースハーネス・スキルキット・common: ハーネス = common + ベースハーネス + スキルキット。ベースハーネスはワークフローの骨格（full・lite）。スキルキットは用途別のスキル・rules のまとまり。common はどのハーネスにも入る
- SPEC: 仕様の単位。docs/ に単一行 [[SPEC-n]] かブロック [[SPEC-n>> 〜 <<]] で定義する。<<]] は単独行
- 台帳: .claude/h4h_specs.sqlite3。ステータス・ハッシュ・関係・テスト仕様を持つ。コミットする
- 葉: 子の無い SPEC。実装とテストの単位
- grill: 要件を掘り出し、決めきれない点だけ聞いて docs/ に記録する
- specify: 見出しにしたい粒に SPEC を付け、台帳に登録する
- graphify: 親子・depends を精査する
- ready: 親と depends 先から順に承認する
- testify: 葉のテスト仕様の案を示し、承認後に台帳へ書いて tests/ に実装する
- draw: 着手できる葉を 1 回実装する
- review: 実装を敵対的にレビューする
- executor: 葉の処理の担い手。algo（決定論）・algo-and-llm（混在）・llm（非決定論）

## コマンド
- 直接のコマンドは `python .claude/scripts/h4h_spec.py <command>`。python が無ければ python3 か py
- スキルと、主に使う直接のコマンド
  - /h4h_tutorial: 使い方を会話で学ぶ
  - /h4h_grill [テーマ]: なし
  - /h4h_specify: `h4h_spec.py new [--parent n]`（採番）・`h4h_spec.py lint`
  - /h4h_graphify: `h4h_spec.py link <n> <m> [--kind depends]`・`h4h_spec.py unlink <n> <m>`
  - /h4h_ready [番号...]: `h4h_spec.py queue`（承認できるもの）・`h4h_spec.py ready [--approved_by looper] <n>...`（まとめて渡せば前提から順に承認）・`h4h_spec.py rm <n>... [--yes]`（子孫まで連鎖削除。--yes なしは確認だけ）
  - /h4h_testify [番号...]: `h4h_spec.py test <n> ["<文>"] [--executor algo|algo-and-llm|llm]`（葉のテスト仕様と executor。片方だけでもよい。"" で両方消す。executor は決定論・混在・非決定論）
  - /h4h_draw [番号...]: `h4h_spec.py draw`（着手できる葉。テスト仕様と tests/ の参照があり、depends 先が葉なら applied、親なら承認済み）・`h4h_spec.py apply <n>...`（実装を変えずに葉を applied に戻す。葉・agreed・テスト仕様・実装と tests/ の参照が揃うものだけ）
  - /h4h_review [番号...]: `h4h_spec.py show`・`h4h_spec.py todo`。h4h_reviewer サブエージェント
  - /h4h_handoff [save|load]: `h4h_spec.py lint`・`h4h_spec.py todo`。.claude/h4h_tmp/handoff.md で別セッションへ引き継ぐ
  - /h4h_refactor: ベータ版。`python .claude/skills/h4h_refactor/measure.py`（総行数・100 行超え warning・300 行超え critical）。SPEC を含めた全体を DRY・KISS・YAGNI で見直す案を出す
  - /h4h_harnessify [範囲のパス...]: ベータ版。既存のコードベースに H4H を合流させる。仕様を洗い出し、looper として ready まで上げ、既存のコードは参照のコメントだけ足す
  - /h4h_reflect: `h4h_backlog.py add -- '<内容>'`。ユーザーに確認せず、改善案を backlog に入れる。その場では直さない
  - /h4h_triage: `h4h_backlog.py list`・`drop <issue>... --reason <理由>`。issue を整頓して外す
  - /h4h_ticketify: `h4h_backlog.py list`・`plan`・`archive`・`ticket`・`move`・`tickets`・`lint`。triage で残した issue をチケットに確定させてアーカイブし、grill につなぐ
  - /h4h_update: h4h install を試し、止まったら出力を見て調整する。後方互換の案内が出たら対策を当てる
- スラッシュコマンドの無いもの。スキルの中でも使う
  - `h4h_spec.py show <n>...`: 定義・関係・テスト仕様・executor
  - `h4h_spec.py list [--approved_by looper]`: 一覧。looper 承認だけに絞れる
  - `h4h_spec.py impact <n>...`: 変えたときの波及先。子孫・depends 元・参照
  - `h4h_spec.py lint`: 違反。書式・台帳のずれ・重複・不明な参照・未承認の参照・親が複数・葉以外のテスト仕様・葉以外の executor・applied なのにテスト仕様なし・README.md の定型文・循環。300 行超えは警告だけ
  - `h4h_spec.py todo`: 残りの作業。未承認・古い前提・テスト仕様（無い・古い）・テスト参照・前提待ち・未実装・実装参照・docs 手編集
    - 古い前提: 承認の後に前提が変わった・増えた・消えた。見直して再承認する
  - `h4h_spec.py stamp <path>...`: docs の手編集を受け入れる
  - `python .claude/scripts/h4h_status.py`: 画面下のステータスラインと同じ。SPEC の状態と次のコマンド
  - `python .claude/scripts/h4h_viewer.py`: SPEC とそのつながりをグラフで見る。127.0.0.1:19346。Ctrl+C で止める
  - `h4h install --base full|lite [--kits <名前>...] [--force]`: 配布先のリポジトリで install・更新。--base と --kits は毎回明示。引数なしで端末なら対話で選ぶ。改変は検知せず上書き。h4h 自体の更新は `h4h upgrade [--check]`。h4h が無ければ `curl -fsSL https://h4h.rsfact.app/install.sh | sh`。Windows の PowerShell・コマンドプロンプトは `powershell -c "irm https://h4h.rsfact.app/install.ps1 | iex"`

## 使い方
- 初めてなら /h4h_tutorial
- 前提: Git・Python（python3・python・py のいずれか）
- install: Git 管理下で全てコミット済みのときだけ動く。配布元にあるファイルだけ上書きし、settings.json はマージ、CLAUDE.md には触れない
- 更新・ベースハーネス（--base）・スキルキット（--kits）は /h4h_update。起動時に h4h.json の版と h4h の版を比べて知らせる
- docs/ は手で編集しない。編集は Claude に頼む

## 配布物
- h4h_ は配布元の接頭辞。命名の手本ではない
- install した後、配布物は直接直さない。自前の改修は h4h_ の付かないファイルに置くか、H4H に送る。配布元が取り込むと H4H が改善される。再 install で h4h_* は上書きされる
- .claude/ 以下で、パスの要素が h4h_ で始まる物を Edit・Write しようとすると hook が止める。例外は .claude/h4h_tmp/ の中だけ。別ファイルにするか、H4H にフィードバックを送るかをユーザーに聞く

## 命名
- スキル・エージェント・ルールのファイル: ハイフン区切り
- Python: snake_case

## CLAUDE.md
- プロジェクト固有のルールはルートの CLAUDE.md に書く
- 共通層は CLAUDE.md を配布しない。無ければ自分で作る

## 成果物
- ハーネス: .claude/
- システム: 置き場は自由。ルートに db/・api/ などを置いてよい
- ハーネスの管理物（台帳 h4h_specs.sqlite3・issue とチケット h4h_backlog.sqlite3・h4h_versions.json）は .claude/ に h4h_ を付けて置く。設定は .claude/h4h.json。コミットしない一時物は .claude/h4h_tmp/（引き継ぎ handoff.md）

## SPEC の検査対象
- .claude/ 以下で、パスの要素が h4h_ で始まる物は自動で除外する（例: .claude/h4h_tmp/handoff.md・.claude/skills/h4h_draw/）
- 加えて .claude/h4h.json の exclude（末尾 / はディレクトリ。既定は空）と、300 行警告の拡張子 lines。書いてある値がそのまま効き、再 install でも残る
- 除外したものは、裸のシンボルの検査・参照の数え上げ・applied への移行・300 行警告から外れる
