import json
import os
import sys
from pathlib import Path

import h4h_audit as audit
import h4h_db as db
import h4h_docs as docs
import h4h_scan as scan
import h4h_start as start
import h4h_view as view

OPEN = ("h4h_tmp", "worktrees")
SHIPPED_REASON = "H4H の配布物は直接直さない。再 install で上書きされる。編集の許可ではなく、次のどちらにするかをユーザーに聞く: 1. h4h_ の付かない別ファイルに置く 2. H4H にフィードバックを送る（/h4h_reflect で backlog に入れ、/h4h_ticketify で送る）"


def out(event, message=None, **fields):
    body = {"systemMessage": message} if message else {}
    if fields:
        body["hookSpecificOutput"] = {"hookEventName": event, **fields}
    print(json.dumps(body, ensure_ascii=False))


def context(event, con, found, extra=None):
    text = view.brief(con, found)
    lines = [f"関連 SPEC: {text} 本文: h4h_spec.py show <n>"] if text else []
    lines += [extra] if extra else []
    if lines:
        out(event, additionalContext="\n".join(lines))


def size(tool_input, rel):
    try:
        return scan.long(rel, Path(target(tool_input)).read_text(encoding="utf-8"))
    except (OSError, UnicodeDecodeError):
        return None


def same(a, b):
    return os.path.normcase(Path(a).resolve()) == os.path.normcase(b.resolve())


def target(tool_input):
    return tool_input.get("file_path") or tool_input.get("notebook_path", "")


def where(tool_input):
    path = Path(target(tool_input)).resolve()
    return path.relative_to(db.ROOT).as_posix() if db.ROOT in path.parents else ""


def written(tool_input):
    edits = [e.get("new_string", "") for e in tool_input.get("edits", [])]
    fields = [tool_input.get(k, "") for k in ("content", "new_string", "new_source")]
    return "\n".join([*fields, *edits])


def deny(reason):
    out("PreToolUse", permissionDecision="deny", permissionDecisionReason=reason)


def shipped(rel):
    parts = os.path.normcase(rel).replace("\\", "/").split("/")
    return len(parts) > 1 and parts[0] == ".claude" and parts[1] not in OPEN and any(p.startswith("h4h_") for p in parts[1:])


def pre(data, con):
    tool_input = data["tool_input"]
    if same(target(tool_input), db.PATH):
        return deny("SPEC は h4h_spec.py 経由でのみ変更する")
    if shipped(where(tool_input)):
        return deny(SHIPPED_REASON)
    if docs.edited(con, target(tool_input)):
        return deny("docs の手編集あり。ユーザーに確認し、h4h_spec.py stamp で受け入れてから編集する")
    if db.BARE.search(written(tool_input)) and not scan.excluded(where(tool_input)):
        deny("シンボルは [[SPEC-n]] か [[SPEC-n>> 〜 <<]] の形で書く。SPEC を参照するなら [[ ]] で囲む")


def post(data, con):
    tool_input = data["tool_input"]
    if data["tool_name"] == "Bash":
        return tell("PostToolUse", start.manual(con))
    if data["tool_name"] == "Read":
        try:
            text = Path(target(tool_input)).read_text(encoding="utf-8", errors="ignore")
        except OSError:
            return
        return context("PostToolUse", con, db.ids(text))
    found = db.ids(written(tool_input))
    rel = where(tool_input)
    if rel and not rel.startswith(scan.FREE) and not scan.excluded(rel):
        db.apply(con, found)
    docs.stamp(con, target(tool_input))
    context("PostToolUse", con, found, size(tool_input, rel) if rel else None)


def tell(event, lines, message=None):
    if lines or message:
        out(event, message, **({"additionalContext": "\n".join(lines)} if lines else {}))


def prompt(data, con):
    tell("UserPromptSubmit", start.manual(con))


def stop(data, con):
    lines = audit.lint(con)
    if lines and not data.get("stop_hook_active"):
        print(json.dumps({"decision": "block", "reason": "lint 違反を直す\n" + "\n".join(lines)}, ensure_ascii=False))


def session(data, con):
    tell("SessionStart", start.run(con))


HANDLERS = {
    "SessionStart": session,
    "UserPromptSubmit": prompt,
    "PreToolUse": pre,
    "PostToolUse": post,
    "Stop": stop,
}


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    data = json.loads(sys.stdin.buffer.read().decode("utf-8"))
    con = db.connect()
    try:
        HANDLERS[data["hook_event_name"]](data, con)
        con.commit()
    finally:
        con.close()


if __name__ == "__main__":
    main()
