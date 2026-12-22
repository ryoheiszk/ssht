import argparse
import json
import sqlite3
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
PATH = ROOT / ".claude" / "h4h_backlog.sqlite3"
RECORD = ROOT / ".claude" / "h4h.json"
SCHEMA = """
CREATE TABLE IF NOT EXISTS issues (
  id INTEGER PRIMARY KEY,
  content TEXT NOT NULL,
  created_by_sub TEXT,
  harness_id TEXT,
  plan TEXT,
  is_archived INTEGER NOT NULL DEFAULT 0,
  dropped_reason TEXT
);
CREATE TABLE IF NOT EXISTS tickets (
  id INTEGER PRIMARY KEY,
  issue INTEGER NOT NULL REFERENCES issues(id),
  position INTEGER NOT NULL,
  content TEXT NOT NULL,
  is_closed INTEGER NOT NULL DEFAULT 0
);
"""


def connect():
    con = sqlite3.connect(PATH)
    con.executescript(SCHEMA)
    return con


def rows(query, *params):
    if not PATH.exists():
        return []
    con = connect()
    try:
        return con.execute(query, params).fetchall()
    finally:
        con.close()


def write(*statements):
    con = connect()
    try:
        cur = None
        for query, *params in statements:
            cur = con.execute(query, params)
        con.commit()
        return cur.lastrowid
    finally:
        con.close()


def record():
    try:
        data = json.loads(RECORD.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}
    return data if isinstance(data, dict) else {}


def marks(ids):
    return ",".join("?" * len(ids))


def known(table, ids):
    found = {id for (id,) in rows(f"SELECT id FROM {table} WHERE id IN ({marks(ids)})", *ids)}
    missing = [str(id) for id in ids if id not in found]
    if missing:
        sys.exit(f"{table} に無い番号: {', '.join(missing)}")


def count():
    return rows("SELECT COUNT(*) FROM tickets")[0][0] if PATH.exists() else 0


def within(position, top):
    if not 1 <= position <= top:
        sys.exit(f"position は 1 から {top} の間で指定する")


def add(args):
    harness = record().get("harness_id") if args.harness is None else args.harness or None
    print(f"issue {write(('INSERT INTO issues (content, created_by_sub, harness_id) VALUES (?, ?, ?)', args.content, args.sub, harness))}")


def issues(args):
    where = "" if args.all else " WHERE is_archived = 0"
    for id, content, plan, archived, reason in rows(f"SELECT id, content, plan, is_archived, dropped_reason FROM issues{where} ORDER BY id"):
        print(f"issue {id}{' [archived]' if archived else ''}: {content}" + (f"\n  plan: {plan}" if plan else "") + (f"\n  dropped: {reason}" if reason else ""))


def plan(args):
    known("issues", [args.issue])
    write(("UPDATE issues SET plan = ? WHERE id = ?", args.plan, args.issue))


def archive(args):
    known("issues", args.issue)
    write((f"UPDATE issues SET is_archived = 1 WHERE id IN ({marks(args.issue)})", *args.issue))


def drop(args):
    known("issues", args.issue)
    write((f"UPDATE issues SET is_archived = 1, dropped_reason = ? WHERE id IN ({marks(args.issue)})", args.reason, *args.issue))


def ticket(args):
    known("issues", [args.issue])
    top = count() + 1
    position = top if args.position is None else args.position
    within(position, top)
    id = write(
        ("UPDATE tickets SET position = position + 1 WHERE position >= ?", position),
        ("INSERT INTO tickets (issue, position, content) VALUES (?, ?, ?)", args.issue, position, args.content),
    )
    print(f"ticket {id}")


def move(args):
    known("tickets", [args.ticket])
    within(args.position, count())
    found = rows("SELECT position FROM tickets WHERE id = ?", args.ticket)
    write(
        ("UPDATE tickets SET position = position - 1 WHERE position > ?", found[0][0]),
        ("UPDATE tickets SET position = position + 1 WHERE position >= ? AND id != ?", args.position, args.ticket),
        ("UPDATE tickets SET position = ? WHERE id = ?", args.position, args.ticket),
    )


def close(args):
    known("tickets", args.ticket)
    write((f"UPDATE tickets SET is_closed = 1 WHERE id IN ({marks(args.ticket)})", *args.ticket))


def tickets(args):
    where = "" if args.all else " WHERE is_closed = 0"
    for position, id, issue, content, closed in rows(f"SELECT position, id, issue, content, is_closed FROM tickets{where} ORDER BY position"):
        print(f"{position}. ticket {id} (issue {issue}){' [closed]' if closed else ''}: {content}")


def lint(args):
    found = rows("SELECT id FROM issues WHERE is_archived = 0 ORDER BY id")
    for (id,) in found:
        print(f"未処理: issue {id}。チケットにしてアーカイブするか、drop で外す")
    sys.exit(1 if found else 0)


def parser():
    p = argparse.ArgumentParser(prog="h4h_backlog.py")
    sub = p.add_subparsers(dest="command", required=True)
    s = sub.add_parser("add")
    s.add_argument("content")
    s.add_argument("--sub")
    s.add_argument("--harness")
    sub.add_parser("list").add_argument("--all", action="store_true")
    s = sub.add_parser("plan")
    s.add_argument("issue", type=int)
    s.add_argument("plan")
    sub.add_parser("archive").add_argument("issue", type=int, nargs="+")
    s = sub.add_parser("drop")
    s.add_argument("issue", type=int, nargs="+")
    s.add_argument("--reason", required=True)
    s = sub.add_parser("ticket")
    s.add_argument("issue", type=int)
    s.add_argument("content")
    s.add_argument("--position", type=int)
    s = sub.add_parser("move")
    s.add_argument("ticket", type=int)
    s.add_argument("position", type=int)
    sub.add_parser("close").add_argument("ticket", type=int, nargs="+")
    sub.add_parser("tickets").add_argument("--all", action="store_true")
    sub.add_parser("lint")
    return p


COMMANDS = {"add": add, "list": issues, "plan": plan, "archive": archive, "drop": drop, "ticket": ticket, "move": move, "close": close, "tickets": tickets, "lint": lint}


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    args = parser().parse_args()
    COMMANDS[args.command](args)


if __name__ == "__main__":
    main()
