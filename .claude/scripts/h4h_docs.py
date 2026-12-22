import hashlib
import re
from pathlib import Path

import h4h_db as db

DIR = db.ROOT / "docs"
START = re.compile(r"\[\[SPEC-(\d+)>>")
SINGLE = re.compile(r"\[\[SPEC-(\d+)\]\]")
END = "<<]]"


def rel(path):
    return path.relative_to(db.ROOT).as_posix()


def digest(data):
    return hashlib.sha256(data).hexdigest()


def fingerprint(path):
    return digest(path.read_bytes().replace(b"\r\n", b"\n"))


def files():
    return sorted(p for p in DIR.rglob("*") if p.is_file())


def stamp(con, path):
    path = Path(path).resolve()
    if DIR not in path.parents:
        return
    if path.is_file():
        con.execute("INSERT OR REPLACE INTO hashes VALUES (?, ?)", (rel(path), fingerprint(path)))
    else:
        con.execute("DELETE FROM hashes WHERE path = ?", (rel(path),))


def edited(con, path):
    path = Path(path).resolve()
    if DIR not in path.parents:
        return False
    row = con.execute("SELECT hash FROM hashes WHERE path = ?", (rel(path),)).fetchone()
    if row is None:
        return path.is_file()
    return not path.is_file() or fingerprint(path) != row[0]


def changed(con):
    stored = dict(con.execute("SELECT path, hash FROM hashes"))
    current = {rel(p): fingerprint(p) for p in files()}
    lines = [f"手編集: {p}" for p, h in current.items() if p in stored and stored[p] != h]
    lines += [f"未登録: {p}" for p in current if p not in stored]
    lines += [f"削除: {p}" for p in stored if p not in current]
    return lines


def parse(path):
    found, errors, stack = {}, [], []
    for n, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        start = START.search(line)
        if start:
            stack.append((int(start.group(1)), n, []))
            continue
        if line.strip() == END:
            if not stack:
                errors.append(f"対応する開始がない {END}: {rel(path)}:{n}。{END} は単独行に置く")
                continue
            id, at, body = stack.pop()
            found.setdefault(id, []).append((f"{rel(path)}:{at}", "\n".join(body)))
            continue
        singles = SINGLE.findall(line)
        if stack and not singles:
            stack[-1][2].append(line)
        for id in singles:
            found.setdefault(int(id), []).append((f"{rel(path)}:{n}", SINGLE.sub("", line).strip()))
    errors += [f"閉じていないブロック: {rel(path)}:{n}。{END} は単独行に置く" for _, n, _ in stack]
    return found, errors


def split(lines, ids):
    kept, removed, depth, under, blank = [], [], 0, None, []
    for line in lines:
        start = START.search(line)
        indent = len(line) - len(line.lstrip())
        if under is not None and not line.strip():
            blank.append(line)
            continue
        if under is not None and indent > under:
            removed += blank + [line]
            blank = []
            continue
        kept += blank
        under, blank = None, []
        if depth:
            depth += bool(start) - (line.strip() == END)
            removed.append(line)
        elif start and int(start.group(1)) in ids:
            depth = 1
            removed.append(line)
        elif any(int(i) in ids for i in SINGLE.findall(line)):
            under = indent
            removed.append(line)
        else:
            kept.append(line)
    return kept + blank, removed


def cut(ids):
    for path in files():
        if path.suffix == ".md":
            kept, removed = split(path.read_bytes().decode("utf-8").splitlines(keepends=True), ids)
            if removed:
                yield path, kept, removed


def strip(ids):
    paths = []
    for path, kept, _ in cut(ids):
        path.write_bytes("".join(kept).encode("utf-8"))
        paths.append(path)
    return paths


def blocks():
    found, errors = {}, []
    for path in files():
        if path.suffix == ".md":
            f, e = parse(path)
            for id, items in f.items():
                found.setdefault(id, []).extend(items)
            errors += e
    return found, errors


def content(found, id):
    items = found.get(id, [])
    return items[0][1] if len(items) == 1 else None


def hash(text):
    return digest(text.encode("utf-8"))
