import h4h_db as db
import h4h_docs as docs
import h4h_flow as flow
import h4h_graph as graph
import h4h_scan as scan


def brief(con, start):
    found, _ = docs.blocks()
    return " ".join(f"[[SPEC-{id}]][{flow.state(con, found, id)}]" for id in graph.lineage(con, start))


def render(con, start):
    found, _ = docs.blocks()
    lines = []
    for id in graph.lineage(con, start):
        rel = ", ".join(f"{k}: [[SPEC-{o}]]" for k, o in graph.related(con, id))
        lines.append(f"[[SPEC-{id}]] [{flow.state(con, found, id)}] {rel}".rstrip())
        for at, text in found.get(id, []):
            lines.append(f"  {at}")
            lines += [f"    {t}" for t in text.splitlines()]
        test = db.test(con, id)
        if test:
            lines.append(f"  テスト: {test}")
        executor = db.executor(con, id)
        if executor:
            lines.append(f"  executor: {executor}")
    return "\n".join(lines)


def ids(targets):
    return " ".join(f"[[SPEC-{id}]]" for id in targets)


def spread(con, targets):
    refs = scan.refs()
    users = [(o, id) for id in targets for k, o in graph.related(con, id) if k == "depends<" and o not in targets]
    paths = [(p, id) for id in targets for p in refs.get(id, [])]
    return users, paths


def impact(con, start):
    targets = graph.tree(con, start)
    users, paths = spread(con, targets)
    lines = [f"波及: {ids(targets)}"]
    lines += [f"  depends 元: [[SPEC-{o}]] → [[SPEC-{id}]]" for o, id in users]
    lines += [f"  参照: {p} → [[SPEC-{id}]]" for p, id in paths]
    return lines


def removal(con, start):
    targets = graph.tree(con, start)
    lines = [f"削除: {ids(targets)}"]
    for path, _, removed in docs.cut(set(targets)):
        lines.append(f"  {docs.rel(path)}")
        lines += [f"    {line.rstrip()}" for line in removed]
    users, paths = spread(con, targets)
    lines += [f"  depends 元が残る: [[SPEC-{o}]]" for o in dict(users)]
    lines += [f"  参照が残る: {p}" for p, _ in paths]
    return targets, lines
