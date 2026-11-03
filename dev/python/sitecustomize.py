"""Python 3.12+ sqlite3 rejects the App Engine dev server's :1 placeholders."""
import re
import sqlite3

_connect = sqlite3.connect


def _qmark(sql, parameters):
    # shortcut: rewrites every :N in the SQL text, including any inside literals; drop when the Cloud SDK emits ?
    if isinstance(parameters, (list, tuple)) and isinstance(sql, str):
        return re.sub(r":\d+", "?", sql)
    return sql


def connect(database, *args, **kwargs):
    factory = kwargs.get("factory", sqlite3.Connection)

    class Conn(factory):
        def execute(self, sql, parameters=()):
            return super().execute(_qmark(sql, parameters), parameters)

    kwargs["factory"] = Conn
    return _connect(database, *args, **kwargs)


sqlite3.connect = connect

if __name__ == "__main__":
    assert _qmark("WHERE a >= :1 AND a < :2", [b"a", b"b"]) == "WHERE a >= ? AND a < ?"
    assert _qmark("WHERE a = ?", (1,)) == "WHERE a = ?"
    assert _qmark("SELECT :1", {"1": 1}) == "SELECT :1"
    conn = sqlite3.connect(
        ":memory:", timeout=5.0, check_same_thread=False, factory=sqlite3.Connection)
    conn.execute("CREATE TABLE t (a BLOB)")
    conn.execute("SELECT a FROM t WHERE a >= :1 AND a < :2", (b"a", b"b")).fetchall()
