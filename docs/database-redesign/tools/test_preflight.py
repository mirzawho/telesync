"""Exercise the migration report against a disposable copy of the actual schema."""
import sqlite3
import subprocess
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parent
ROOT = TOOLS.parents[2]


class CategoryPreflight(unittest.TestCase):
    def test_report_distinguishes_exact_discovery_and_unsafe_rows(self):
        with tempfile.TemporaryDirectory() as tmp:
            fixture = Path(tmp) / "fresh"
            subprocess.run(["go", "run", str(TOOLS / "inspect.go"), "-fresh", str(fixture)],
                           cwd=ROOT, stdout=subprocess.DEVNULL, check=True)
            db = sqlite3.connect(fixture / "catalog.db")
            self.addCleanup(db.close)
            db.execute("PRAGMA foreign_keys=ON")
            db.executescript("""
                INSERT INTO users(fullname,username,password_hash,created_at,updated_at)
                  VALUES('test','test','unused','now','now');
                INSERT INTO telegram_accounts(id,owner_user_id,server_key,network_type,status,created_at,updated_at)
                  VALUES('a',1,'test','test','connected','now','now'),
                        ('b',1,'test','test','connected','now','now'),
                        ('q',NULL,'test','test','quarantined','now','now');
                INSERT INTO managed_channels(account_id,channel_id,client_key,peer_type,membership_status,created_at,updated_at,last_synced_at)
                  VALUES('a',42,'test','channel','member','now','now','now'),
                        ('b',42,'test','channel','member','now','now','now');
                INSERT INTO categories(name,owner_user_id,name_scope_user_id,created_at,updated_at)
                  VALUES('test',1,1,'now','now');
                INSERT INTO channel_categories(account_id,client_key,channel_id,category_id,created_at)
                  VALUES('a','test','42',1,'now'), ('b','test','42',1,'now'),
                        ('a','test','43',1,'now'), ('a','test','042',1,'now'),
                        ('q','old','42',1,'now');
            """)
            self.assertEqual(db.execute("PRAGMA foreign_key_check").fetchall(), [])
            # Run the same read-only statements an operator uses. Let SQLite
            # recognize statement boundaries (semicolons may occur in comments).
            statements = []
            sql = ""
            for line in (TOOLS / "preflight.sql").read_text().splitlines(True):
                sql += line
                if sqlite3.complete_statement(sql):
                    statements.append(sql)
                    sql = ""
            counts, exceptions = [db.execute(s).fetchall() for s in statements]
            counts = dict(counts)
            self.assertEqual(counts["assignments"], 5)
            self.assertEqual(counts["exact matches"], 2)
            self.assertEqual(counts["without registration (includes discovery)"], 3)
            self.assertEqual(counts["noncanonical positive int64"], 1)
            self.assertEqual(counts["category/account owner differs"], 1)
            self.assertEqual(counts["account quarantined or missing owner"], 1)
            self.assertEqual(counts["assignment route differs from account"], 1)
            self.assertEqual(counts["duplicate mapped local/category groups"], 0)
            self.assertEqual([row[0] for row in exceptions], [3, 4, 5])


if __name__ == "__main__":
    unittest.main()
