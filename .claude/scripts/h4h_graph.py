KINDS = ("parent", "depends")


def link(con, src, dst, kind):
    con.execute("INSERT OR IGNORE INTO relations VALUES (?, ?, ?)", (src, dst, kind))


def unlink(con, src, dst):
    con.execute("DELETE FROM relations WHERE (src, dst) IN ((?, ?), (?, ?))", (src, dst, dst, src))


def targets(con, id, kind):
    return [r[0] for r in con.execute("SELECT dst FROM relations WHERE src = ? AND kind = ?", (id, kind))]


def parents(con, id):
    return targets(con, id, "parent")


def children(con, id):
    return [r[0] for r in con.execute("SELECT src FROM relations WHERE dst = ? AND kind = 'parent'", (id,))]


def leaf(con, id):
    return not children(con, id)


def known(con, id):
    return bool(con.execute("SELECT 1 FROM specs WHERE id = ?", (id,)).fetchone())


def related(con, id):
    rows = con.execute(
        "SELECT kind, dst FROM relations WHERE src = ? "
        "UNION SELECT kind || '<', src FROM relations WHERE dst = ? AND kind != 'parent'",
        (id, id),
    )
    return sorted(rows)


def waits(con, id):
    return parents(con, id) + targets(con, id, "depends")


def walk(con, start, step):
    out, todo = [], list(start)
    while todo:
        id = todo.pop(0)
        if id not in out:
            out.append(id)
            todo += step(con, id)
    return out


def reach(con, start):
    return walk(con, start, waits)


def tree(con, start):
    return walk(con, [id for id in start if known(con, id)], children)


def premises(con, id):
    out = walk(con, parents(con, id), parents)
    return out + [d for d in targets(con, id, "depends") if d not in out]


def lineage(con, start):
    seen, out = set(), []

    def up(id):
        if id in seen or not known(con, id):
            return
        seen.add(id)
        for p in parents(con, id):
            up(p)
        out.append(id)

    for id in start:
        up(id)
    for id in start:
        for dep in targets(con, id, "depends"):
            for p in [*parents(con, dep), dep]:
                if p not in seen and known(con, p):
                    seen.add(p)
                    out.append(p)
    return out
