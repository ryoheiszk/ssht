import functools
import json
import subprocess

import h4h_db as db

LINES = [".py", ".md", ".ts", ".tsx", ".js", ".jsx"]
LIMIT = 300
RECORD = db.ROOT / ".claude" / "h4h.json"
DOCS = "docs/"
FREE = (DOCS, "tests/")


@functools.cache
def setting(key, default):
    try:
        data = json.loads(RECORD.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return list(default)
    found = data.get(key, default) if isinstance(data, dict) else default
    return list(found) if isinstance(found, list) and all(isinstance(s, str) for s in found) else list(default)


def exclude():
    return [p.replace("\\", "/").removeprefix("./") for p in setting("exclude", ())]


def excluded(path):
    head, *rest = path.split("/")
    if head == ".claude" and any(p.startswith("h4h_") for p in rest):
        return True
    return any(path == e or (e.endswith("/") and path.startswith(e)) for e in exclude())


def files():
    out = subprocess.run(
        ["git", "ls-files", "-z", "-co", "--exclude-standard"], cwd=db.ROOT, capture_output=True
    )
    if out.returncode:
        return [p for p in db.ROOT.rglob("*") if p.is_file() and ".git" not in p.parts]
    return [db.ROOT / name for name in out.stdout.decode("utf-8").split("\0") if name]


def texts():
    for path in files():
        try:
            yield path.relative_to(db.ROOT).as_posix(), path.read_text(encoding="utf-8")
        except (UnicodeDecodeError, OSError):
            continue


def refs():
    found = {}
    for path, text in texts():
        if not path.startswith(DOCS) and not excluded(path):
            for id in db.ids(text):
                found.setdefault(id, []).append(path)
    return found


def suffixes():
    return [s.lower() for s in setting("lines", tuple(LINES)) if s.startswith(".")]


def counted(path):
    return not excluded(path) and path.lower().endswith(tuple(suffixes()))


def long(path, text):
    if not counted(path):
        return None
    n = len(text.splitlines())
    return f"警告: {LIMIT} 行超え {path} {n} 行" if n > LIMIT else None


def warnings():
    return [w for w in (long(path, text) for path, text in texts()) if w]


def lint():
    lines = []
    for path, text in texts():
        if excluded(path):
            continue
        for n, line in enumerate(text.splitlines(), 1):
            if db.BARE.search(line):
                lines.append(f"[[ ]] なし: {path}:{n}")
    return lines
