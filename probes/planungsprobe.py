"""Lokaler SQLite-Versuch für Planung, konkurrierende Geräte und Sicherung.

Ausführen mit python probes/planungsprobe.py aus dem Verzeichnis app.
Jeder Fall verwendet eine eigene temporäre Datenbank mit künstlichen Minutenwerten.
"""

from contextlib import closing
from pathlib import Path
import sqlite3
import tempfile
import unittest


class Planungsprobe(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.path = Path(directory.name) / "probe.sqlite"
        self.db = sqlite3.connect(self.path)
        self.addCleanup(self.db.close)
        self.assertEqual(self.db.execute("PRAGMA journal_mode=WAL").fetchone(), ("wal",))
        self.db.executescript("""
            CREATE TABLE task(id INTEGER PRIMARY KEY, wanted_day TEXT,
                              remaining INTEGER, deadline INTEGER);
            CREATE TABLE block(id INTEGER PRIMARY KEY, task INTEGER, start INTEGER,
                               finish INTEGER, state TEXT, revision INTEGER);
            CREATE TABLE operation(id TEXT PRIMARY KEY, resulting_revision INTEGER);
            INSERT INTO task VALUES(1, 'Donnerstag', 120, 2000);
        """)

    def missing_minutes(self, now=0):
        remaining, deadline = self.db.execute(
            "SELECT remaining, deadline FROM task WHERE id=1"
        ).fetchone()
        windows = self.db.execute("""
            SELECT start, finish FROM block WHERE task=1 AND state='reserved'
            AND finish > ? AND start < ? ORDER BY start, finish
        """, (now, deadline))
        covered = 0
        end_counted = now
        for start, finish in windows:
            end = min(finish, deadline)
            covered += max(0, end - max(start, end_counted))
            end_counted = max(end_counted, end)
        return max(0, remaining - covered)

    def test_vormerkung_reservierung_absage(self):
        self.assertEqual(self.missing_minutes(), 120)
        self.db.execute("INSERT INTO block VALUES(1,1,600,660,'reserved',1)")
        self.assertEqual(self.missing_minutes(), 60)
        self.db.execute("UPDATE block SET finish=720 WHERE id=1")
        self.assertEqual(self.missing_minutes(), 0)
        self.db.execute("UPDATE block SET state='cancelled' WHERE id=1")
        self.assertEqual(self.missing_minutes(), 120)
        self.assertEqual(self.db.execute("SELECT deadline FROM task").fetchone(), (2000,))

    def test_ueberlappung_und_fristgrenze(self):
        self.db.executemany("INSERT INTO block VALUES(?,1,?,?,'reserved',1)",
                            [(1, 1900, 1970), (2, 1950, 2040)])
        self.assertEqual(self.missing_minutes(), 20)
        self.assertEqual(self.missing_minutes(now=1940), 60)

    def test_konkurrierende_version_und_wiederholung(self):
        self.db.execute("INSERT INTO block VALUES(1,1,600,720,'reserved',1)")
        self.db.commit()
        with closing(sqlite3.connect(self.path)) as other:
            baseline = other.execute("SELECT revision FROM block").fetchone()[0]
            with self.db:
                self.db.execute("UPDATE block SET start=660, finish=780, revision=2 WHERE id=1")
                self.db.execute("INSERT INTO operation VALUES('move-a',2)")
            with other:
                applied = other.execute(
                    "UPDATE block SET start=900, finish=1020, revision=revision+1 "
                    "WHERE id=1 AND revision=?", (baseline,)
                )
                self.assertEqual(applied.rowcount, 0)
                self.assertEqual(other.execute(
                    "SELECT resulting_revision FROM operation WHERE id='move-a'"
                ).fetchone(), (2,))
                self.assertEqual(other.execute("SELECT start, finish, revision FROM block").fetchone(),
                                 (660, 780, 2))

    def test_sicherung_bei_offener_aenderung(self):
        self.db.execute("INSERT INTO block VALUES(1,1,600,720,'reserved',1)")
        self.db.commit()
        backup_path = self.path.with_name("snapshot.sqlite")
        with closing(sqlite3.connect(self.path)) as writer:
            writer.execute("UPDATE task SET remaining=30")
            with closing(sqlite3.connect(backup_path)) as snapshot:
                self.db.backup(snapshot)
            writer.commit()
        with closing(sqlite3.connect(backup_path)) as saved, closing(sqlite3.connect(":memory:")) as restored:
            saved.backup(restored)
            self.assertEqual(restored.execute("PRAGMA integrity_check").fetchone(), ("ok",))
            self.assertEqual(restored.execute("SELECT remaining, deadline FROM task").fetchone(), (120, 2000))
            self.assertEqual(restored.execute("SELECT start, finish FROM block").fetchone(), (600, 720))
        self.assertEqual(self.db.execute("SELECT remaining FROM task").fetchone(), (30,))


if __name__ == "__main__":
    print(f"SQLite {sqlite3.sqlite_version}")
    unittest.main(verbosity=2)
