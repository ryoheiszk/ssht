import os
import sqlite3


class Lazy(sqlite3.Connection):
    path = None

    def commit(self):
        pending = self.in_transaction
        super().commit()
        if pending and not create(self):
            merge(self)


def connect(path):
    con = sqlite3.connect(":memory:", factory=Lazy)
    con.path = path
    return con


def create(con):
    tmp = con.path.with_name(f"{con.path.name}.{os.getpid()}")
    disk = sqlite3.connect(tmp)
    try:
        con.backup(disk)
    finally:
        disk.close()
    try:
        os.link(tmp, con.path)
        return True
    except FileExistsError:
        return False
    finally:
        tmp.unlink()


def merge(con):
    con.execute("ATTACH DATABASE ? AS disk", (str(con.path),))
    for (table,) in con.execute("SELECT name FROM main.sqlite_master WHERE type = 'table'").fetchall():
        cols = ", ".join(r[1] for r in con.execute(f"PRAGMA main.table_info({table})"))
        con.execute(f"INSERT OR REPLACE INTO disk.{table} ({cols}) SELECT {cols} FROM main.{table}")
    sqlite3.Connection.commit(con)
    con.execute("DETACH DATABASE disk")
