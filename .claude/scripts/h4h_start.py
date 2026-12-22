import h4h_db as db
import h4h_docs as docs


def manual(con):
    lines = docs.changed(con)
    return ["docs の手編集を検知。ユーザーに確認し、h4h_spec.py stamp で受け入れる", *lines] if lines else []


def looper(con):
    ids = db.by(con, "looper")
    if not ids:
        return []
    return [f"looper 承認: {len(ids)} 件。h4h_spec.py list --approved_by looper で確認し、ユーザーが見直したら ready で承認し直す"]


def run(con):
    return manual(con) + looper(con)
