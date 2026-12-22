import h4h_db as db
import h4h_docs as docs
import h4h_graph as graph
import h4h_scan as scan

OPEN = ("drafted", "changed")


def state(con, found, id):
    status, hash = db.get(con, id)
    text = docs.content(found, id)
    if status != "drafted" and text is not None and docs.hash(text) != hash:
        return "changed"
    return status


def approved(con, found, id):
    return bool(db.get(con, id)) and state(con, found, id) in ("agreed", "applied")


def queue(con):
    found, _ = docs.blocks()
    return [
        id
        for id in db.ledger(con)
        if (state(con, found, id) in OPEN or db.stale(con, id))
        and docs.content(found, id) is not None
        and all(approved(con, found, p) for p in graph.waits(con, id))
    ]


def blocker(con, found, id):
    if not db.get(con, id) or docs.content(found, id) is None:
        return "台帳か docs の定義が無い、または重複"
    for kind, ids in (("親", graph.parents(con, id)), ("depends 先", graph.targets(con, id, "depends"))):
        waiting = [f"[[SPEC-{p}]]" for p in ids if not approved(con, found, p)]
        if waiting:
            return f"{kind}が未承認: {', '.join(waiting)}"


def ready(con, targets, by):
    done, pending = [], list(dict.fromkeys(targets))
    found, _ = docs.blocks()
    while True:
        go = [id for id in pending if not blocker(con, found, id)]
        if not go:
            break
        for id in go:
            db.approve(con, id, docs.hash(docs.content(found, id)), by)
            db.rebase(con, id)
            done.append(id)
            pending.remove(id)
    return done, [f"[[SPEC-{id}]] {blocker(con, found, id)}" for id in pending]


def leaves(con):
    found, _ = docs.blocks()
    refs = scan.refs()
    for i in db.ledger(con):
        if graph.leaf(con, i):
            paths = refs.get(i, [])
            tests = any(p.startswith("tests/") for p in paths)
            code = any(not p.startswith("tests/") for p in paths)
            yield i, state(con, found, i), tests, code


def settled(con, found, id):
    deps = graph.targets(con, id, "depends")
    return all(state(con, found, d) == "applied" if graph.leaf(con, d) else approved(con, found, d) for d in deps)


def drawable(con):
    found, _ = docs.blocks()
    return [
        i
        for i, state, tests, _ in leaves(con)
        if db.test(con, i) and tests and state in ("agreed", "applied") and settled(con, found, i)
    ]


def refusal(con, found, info, id):
    if id not in info:
        return "葉ではない"
    state, tests, code = info[id]
    if state != "agreed":
        return f"agreed ではない（{state}）"
    if not db.test(con, id):
        return "テスト仕様なし"
    if not code:
        return "実装の参照なし"
    if not tests:
        return "tests/ の参照なし"
    if db.stale(con, id):
        return "古い前提。見直して ready し直す"
    return "" if settled(con, found, id) else "前提待ち"


def apply(con, ids):
    found, _ = docs.blocks()
    info = {i: (state, tests, code) for i, state, tests, code in leaves(con)}
    reasons = {id: refusal(con, found, info, id) for id in dict.fromkeys(ids)}
    done = [id for id, reason in reasons.items() if not reason]
    db.apply(con, done)
    return done, [f"[[SPEC-{id}]] {reason}" for id, reason in reasons.items() if reason]
