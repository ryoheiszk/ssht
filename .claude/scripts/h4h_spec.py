import argparse
import sys

import h4h_audit as audit
import h4h_db as db
import h4h_docs as docs
import h4h_flow as flow
import h4h_graph as graph
import h4h_scan as scan
import h4h_view as view


def ref(text):
    return int(text.strip("[]").removeprefix("SPEC-"))


def parser():
    p = argparse.ArgumentParser(prog="spec")
    sub = p.add_subparsers(dest="cmd", required=True)
    sub.add_parser("new").add_argument("--parent", type=ref)
    s = sub.add_parser("link")
    s.add_argument("src", type=ref)
    s.add_argument("dst", type=ref)
    s.add_argument("--kind", choices=graph.KINDS, default="parent")
    s = sub.add_parser("unlink")
    s.add_argument("src", type=ref)
    s.add_argument("dst", type=ref)
    sub.add_parser("show").add_argument("ids", type=ref, nargs="+")
    sub.add_parser("apply").add_argument("ids", type=ref, nargs="+")
    s = sub.add_parser("ready")
    s.add_argument("ids", type=ref, nargs="+")
    s.add_argument("--approved_by", choices=db.BY, default="user")
    sub.add_parser("impact").add_argument("ids", type=ref, nargs="+")
    s = sub.add_parser("test")
    s.add_argument("id", type=ref)
    s.add_argument("text", nargs="?")
    s.add_argument("--executor", choices=db.EXECUTORS)
    s = sub.add_parser("rm")
    s.add_argument("ids", type=ref, nargs="+")
    s.add_argument("--yes", action="store_true")
    sub.add_parser("stamp").add_argument("paths", nargs="+")
    sub.add_parser("list").add_argument("--approved_by", choices=db.BY)
    for name in ("queue", "lint", "todo", "draw"):
        sub.add_parser(name)
    return p


def targets(a):
    return [getattr(a, k) for k in ("parent", "src", "dst", "id") if getattr(a, k, None)] + getattr(a, "ids", [])


def moved(head, done, errors):
    return ([f"{head}: {view.ids(done)}"] if done else []) + errors, bool(errors)


def run(con, a):
    if a.cmd != "ready":
        missing = [f"[[SPEC-{i}]]" for i in targets(a) if not db.get(con, i)]
        if missing:
            sys.exit("存在しない SPEC: " + ", ".join(missing))
    if a.cmd == "new":
        id = db.create(con)
        if a.parent:
            graph.link(con, id, a.parent, "parent")
        return [f"[[SPEC-{id}]] を docs/ に置く"], False
    if a.cmd == "link":
        if a.src == a.dst:
            sys.exit("自分自身とは関係を張れない")
        if a.kind == "parent" and set(graph.parents(con, a.src)) - {a.dst}:
            sys.exit("親は 1 つ。別の枝は --kind depends")
        if a.src in graph.reach(con, [a.dst]):
            sys.exit("循環する。承認か着手が互いを待って進めなくなる")
        graph.link(con, a.src, a.dst, a.kind)
        db.resync(con, graph.tree(con, [a.src, a.dst]))
        return [view.render(con, [a.src])], False
    if a.cmd == "unlink":
        graph.unlink(con, a.src, a.dst)
        db.resync(con, graph.tree(con, [a.src, a.dst]))
        return [view.render(con, [a.src, a.dst])], False
    if a.cmd == "show":
        return [view.render(con, a.ids)], False
    if a.cmd == "impact":
        return view.impact(con, a.ids), False
    if a.cmd == "test":
        if (a.text or a.executor) and not graph.leaf(con, a.id):
            sys.exit(f"[[SPEC-{a.id}]] は葉ではない。消すなら test {a.id} \"\"")
        if a.text is None and a.executor is None:
            sys.exit("テスト仕様の文か --executor を渡す")
        if a.text == "" and a.executor:
            sys.exit("\"\" はテスト仕様と executor を消す。--executor と併用できない")
        if a.text is not None:
            db.write_test(con, a.id, a.text or None)
        if a.executor or a.text == "":
            db.write_executor(con, a.id, a.executor)
        return [view.render(con, [a.id])], False
    if a.cmd == "ready":
        return moved("承認", *flow.ready(con, a.ids, a.approved_by))
    if a.cmd == "apply":
        return moved("applied に戻した", *flow.apply(con, a.ids))
    if a.cmd == "rm":
        ids, lines = view.removal(con, a.ids)
        edited = [docs.rel(path) for path, _, _ in docs.cut(set(ids)) if docs.edited(con, path)]
        if edited:
            sys.exit("手編集あり。ユーザーに確認し、stamp してから消す: " + ", ".join(edited))
        if not a.yes:
            return lines + ["--yes で実行"], False
        db.remove(con, ids)
        for path in docs.strip(set(ids)):
            docs.stamp(con, path)
        return lines, False
    if a.cmd == "list":
        return [view.ids(db.by(con, a.approved_by)) or "none" if a.approved_by else view.render(con, list(db.ledger(con)))], False
    if a.cmd == "queue":
        return [view.render(con, flow.queue(con))], False
    if a.cmd == "stamp":
        for path in a.paths:
            docs.stamp(con, path)
        return docs.changed(con), False
    if a.cmd == "draw":
        return [view.ids(flow.drawable(con)) or "none"], False
    if a.cmd == "lint":
        lines = audit.lint(con)
        return (lines or ["passed"]) + scan.warnings(), bool(lines)
    lines = audit.todo(con)
    return lines, bool(lines)


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    sys.stderr.reconfigure(encoding="utf-8")
    a = parser().parse_args()
    con = db.connect()
    try:
        lines, failed = run(con, a)
        con.commit()
    finally:
        con.close()
    print("\n".join(line for line in lines if line) or "none")
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
