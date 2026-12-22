import sys

import h4h_audit as audit
import h4h_db as db
import h4h_flow as flow


def step(con):
    if audit.lint(con):
        return "次: h4h_spec.py lint の違反を直す"
    kinds = {kind for kind, _ in audit.tasks(con)}
    for kind, text in (("docs", "docs の手編集をユーザーに確認"), ("ready", "/h4h_ready"), ("testify", "/h4h_testify"), ("draw", "/h4h_draw"), ("wait", "前提待ち。h4h_spec.py todo")):
        if kind in kinds:
            return f"次: {text}"
    return "done"


def line(con):
    states = [state for _, state, _, _ in flow.leaves(con)]
    summary = " ".join(f"{s} {states.count(s)}" for s in ("drafted", "changed", "agreed", "applied") if s in states)
    return f"SPEC {summary or 'none'} | {step(con)}"


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    con = db.connect()
    try:
        print(line(con))
    finally:
        con.close()


if __name__ == "__main__":
    main()
