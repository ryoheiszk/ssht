import re
import sqlite3
from pathlib import Path

import h4h_graph as graph
import h4h_lazy as lazy

ROOT = Path(__file__).resolve().parents[2]
PATH = ROOT / ".claude" / "h4h_specs.sqlite3"
PATTERN = re.compile(r"\[\[SPEC-(\d+)(?:\]\]|>>)")
BARE = re.compile(r"(?<!\[\[)\bSPEC-\d+\b(?!\]\]|>>)")
BY = ("user", "looper")
EXECUTORS = ("algo", "algo-and-llm", "llm")
SCHEMA = f"""
CREATE TABLE IF NOT EXISTS specs (
  id INTEGER PRIMARY KEY,
  status TEXT NOT NULL DEFAULT 'drafted',
  hash TEXT,
  test TEXT,
  approved_by TEXT NOT NULL DEFAULT 'user' CHECK (approved_by IN {BY}),
  executor TEXT CHECK (executor IN {EXECUTORS})
);
CREATE TABLE IF NOT EXISTS relations (
  src INTEGER NOT NULL REFERENCES specs(id),
  dst INTEGER NOT NULL REFERENCES specs(id),
  kind TEXT NOT NULL CHECK (kind IN {graph.KINDS}),
  PRIMARY KEY (src, dst, kind)
);
CREATE TABLE IF NOT EXISTS seq (
  n INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS hashes (
  path TEXT PRIMARY KEY,
  hash TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS basis (
  id INTEGER NOT NULL,
  src INTEGER NOT NULL,
  hash TEXT,
  PRIMARY KEY (id, src)
);
CREATE TABLE IF NOT EXISTS tested (
  id INTEGER PRIMARY KEY,
  hash TEXT
);
"""


def connect(readonly=False):
    if readonly:
        return sqlite3.connect(f"{PATH.as_uri()}?mode=ro", uri=True) if PATH.exists() else None
    con = sqlite3.connect(PATH) if PATH.exists() else lazy.connect(PATH)
    con.executescript(SCHEMA)
    backfill(con)
    return con


def by(con, who):
    return [r[0] for r in con.execute("SELECT id FROM specs WHERE approved_by = ? AND status != 'drafted'", (who,))]


def ids(text):
    return sorted({int(i) for i in PATTERN.findall(text)})


def get(con, id):
    return con.execute("SELECT status, hash FROM specs WHERE id = ?", (id,)).fetchone()


def ledger(con):
    return {r[0]: r[1:] for r in con.execute("SELECT id, status, hash FROM specs")}


def create(con):
    last = con.execute("SELECT max(coalesce((SELECT max(n) FROM seq), 0), coalesce((SELECT max(id) FROM specs), 0))")
    id = last.fetchone()[0] + 1
    con.execute("DELETE FROM seq")
    con.execute("INSERT INTO seq VALUES (?)", (id,))
    con.execute("INSERT INTO specs (id) VALUES (?)", (id,))
    return id


def column(con, id, name):
    row = con.execute(f"SELECT {name} FROM specs WHERE id = ?", (id,)).fetchone()
    return row[0] if row else None


def test(con, id):
    return column(con, id, "test")


def executor(con, id):
    return column(con, id, "executor")


def write_executor(con, id, value):
    con.execute("UPDATE specs SET executor = ? WHERE id = ?", (value, id))


def write_test(con, id, text):
    con.execute("UPDATE specs SET test = ? WHERE id = ?", (text, id))
    if text is None:
        con.execute("DELETE FROM tested WHERE id = ?", (id,))
    else:
        con.execute("INSERT OR REPLACE INTO tested SELECT id, hash FROM specs WHERE id = ?", (id,))


def stale_test(con, id):
    row = con.execute(
        "SELECT s.hash IS NOT t.hash FROM specs s JOIN tested t USING (id) WHERE id = ? AND s.test IS NOT NULL", (id,)
    ).fetchone()
    return bool(row and row[0])


def remove(con, ids):
    for id in ids:
        con.execute("DELETE FROM relations WHERE src = ? OR dst = ?", (id, id))
        con.execute("DELETE FROM specs WHERE id = ?", (id,))
        con.execute("DELETE FROM basis WHERE id = ?", (id,))
        con.execute("DELETE FROM tested WHERE id = ?", (id,))


def approve(con, id, hash, by):
    status, old = get(con, id)
    redraw = graph.leaf(con, id) and stale(con, id)
    status = "applied" if status == "applied" and old == hash and not redraw else "agreed"
    con.execute("UPDATE specs SET status = ?, hash = ?, approved_by = ? WHERE id = ?", (status, hash, by, id))


def apply(con, found):
    for id in found:
        con.execute("UPDATE specs SET status = 'applied' WHERE id = ? AND status = 'agreed'", (id,))


def rebase(con, id):
    con.execute("DELETE FROM basis WHERE id = ?", (id,))
    rows = [(id, p, (get(con, p) or (None, None))[1]) for p in graph.premises(con, id)]
    con.executemany("INSERT INTO basis VALUES (?, ?, ?)", rows)


def resync(con, ids):
    for id in ids:
        keep = graph.premises(con, id)
        con.execute(
            f"DELETE FROM basis WHERE id = ? AND src IN (SELECT id FROM specs) AND src NOT IN ({','.join('?' * len(keep))})",
            (id, *keep),
        )
        con.executemany("INSERT OR IGNORE INTO basis VALUES (?, ?, NULL)", [(id, p) for p in keep])


def stale(con, id):
    rows = con.execute(
        "SELECT b.src FROM basis b LEFT JOIN specs s ON s.id = b.src WHERE b.id = ? AND s.hash IS NOT b.hash", (id,)
    )
    return [r[0] for r in rows]


def backfill(con):
    tests = con.execute("SELECT id FROM specs WHERE test IS NOT NULL AND id NOT IN (SELECT id FROM tested)").fetchall()
    rows = con.execute(
        "SELECT id FROM specs WHERE status IN ('agreed', 'applied') AND id NOT IN (SELECT id FROM basis) "
        "AND id IN (SELECT src FROM relations)"
    ).fetchall()
    if not tests and not rows:
        return
    con.executemany("INSERT INTO tested SELECT id, hash FROM specs WHERE id = ?", tests)
    for (id,) in rows:
        rebase(con, id)
    con.commit()
