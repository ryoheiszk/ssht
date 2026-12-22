import h4h_db as db
import h4h_docs as docs
import h4h_flow as flow
import h4h_graph as graph
import h4h_scan as scan
import h4h_view as view


NOTICE = (
    "本プロジェクトは H4H（Harness for Harness）で開発しており、仕様の一部は H4H に依存しています。"
    "詳しくは [.claude/rules/h4h_readme.md](.claude/rules/h4h_readme.md) を参照してください。"
)


def notice():
    path = db.ROOT / "README.md"
    if scan.excluded(path.name):
        return []
    if path.is_file() and NOTICE in path.read_text(encoding="utf-8"):
        return []
    return [f"README.md に定型文が無い。末尾に --- を付けて書き足す。README.md が無ければ作る: {NOTICE}"]


def unapproved(con, found, refs):
    for i, paths in refs.items():
        code = [p for p in paths if not p.startswith("tests/")]
        if code and db.get(con, i) and flow.state(con, found, i) == "drafted":
            yield f"未承認の参照: [[SPEC-{i}]] {', '.join(code)}"


def cyclic(con, id):
    return id in graph.reach(con, graph.waits(con, id))


def lint(con):
    found, lines = docs.blocks()
    ledger = db.ledger(con)
    refs = scan.refs()
    lines += [f"定義なし: [[SPEC-{i}]]" for i in ledger if i not in found]
    lines += [f"台帳なし: [[SPEC-{i}]] {found[i][0][0]}" for i in found if i not in ledger]
    lines += [f"重複定義: [[SPEC-{i}]] {', '.join(a for a, _ in v)}" for i, v in found.items() if len(v) > 1]
    lines += [f"不明な参照: [[SPEC-{i}]] {', '.join(p)}" for i, p in refs.items() if i not in ledger]
    lines += unapproved(con, found, refs)
    lines += [f"循環: [[SPEC-{i}]] 承認か着手が自分を待つ" for i in ledger if cyclic(con, i)]
    for i in ledger:
        leaf = graph.leaf(con, i)
        if len(graph.parents(con, i)) > 1:
            lines.append(f"親が複数: [[SPEC-{i}]]")
        if not leaf and db.test(con, i):
            lines.append(f"葉以外のテスト仕様: [[SPEC-{i}]]")
        if not leaf and db.executor(con, i):
            lines.append(f"葉以外の executor: [[SPEC-{i}]]")
        if leaf and not db.test(con, i) and flow.state(con, found, i) == "applied":
            lines.append(f"applied なのにテスト仕様なし: [[SPEC-{i}]]")
    return lines + scan.lint() + notice()


def tasks(con):
    found, _ = docs.blocks()
    states = {i: flow.state(con, found, i) for i in db.ledger(con)}
    out = [("ready", f"未承認の変更: [[SPEC-{i}]]") for i, s in states.items() if s == "changed"]
    out += [("ready", f"未承認: [[SPEC-{i}]]") for i, s in states.items() if s == "drafted"]
    stale = {}
    for i, s in states.items():
        old = db.stale(con, i) if s not in flow.OPEN else []
        if old:
            stale.setdefault(view.ids(old), []).append(i)
    out += [("ready", f"古い前提: {view.ids(ids)} 変わった前提: {old}") for old, ids in stale.items()]
    for i, state, tests, code in flow.leaves(con):
        if state in flow.OPEN:
            continue
        if db.stale_test(con, i):
            out.append(("testify", f"テスト仕様が古い: [[SPEC-{i}]]"))
        if not db.test(con, i):
            out.append(("testify", f"テスト仕様なし: [[SPEC-{i}]]"))
        elif not tests:
            out.append(("testify", f"テスト参照なし: [[SPEC-{i}]]"))
        elif state == "agreed" and not flow.settled(con, found, i):
            out.append(("wait", f"前提待ち: [[SPEC-{i}]]"))
        elif state == "agreed":
            out.append(("draw", f"未実装: [[SPEC-{i}]]"))
        elif not code:
            out.append(("draw", f"実装参照なし: [[SPEC-{i}]]"))
    return out + [("docs", line) for line in docs.changed(con)]


def todo(con):
    return [line for _, line in tasks(con)]
