import sqlite3
from pathlib import Path

connection = sqlite3.connect(Path(__file__).with_name("users.db"))
cursor = connection.cursor()

cursor.execute("""
    CREATE TABLE IF NOT EXISTS users (
        user                       TEXT PRIMARY KEY NOT NULL,
        create_date                DATE,
        password_change_date       DATE,
        days_since_password_change INTEGER,
        account_last_access_date   DATE,
        days_since_last_access     INTEGER,
        mfa                        BOOLEAN NOT NULL CHECK (mfa IN (0, 1))
    )
""")

users = [
    ("Foo Bar1", "2020-10-01", "2021-10-01", 1325, "2025-01-04", 134, True),
    ("Foo1 Bar1", "2019-09-20", "2019-09-23", 2064, "2025-02-08", 99, False),
    ("Foo2 Bar2", "2022-02-03", "2022-02-03", 1200, "2025-02-12", 95, False),
    ("Foo3 Bar3", "2023-03-07", "2023-03-09", 801, "2022-01-03", 1232, True),
    ("Foo Bar4", "2018-04-08", "2020-04-12", 1862, "2022-10-04", 956, False),
    ("Human1", "2018-04-08", "2024-06-02", 350, "2025-01-03", 100, True),
    ("Human2", "2018-04-08", "2022-08-22", 1000, "2025-05-03", 70, False),
    ("Human3", "2025-04-08", "2024-06-02", 350, "2025-05-23", 70, True),
    ("Cyrus", "2026-12-21", "2026-12-21", None, "2026-12-22", None, True)
]

cursor.executemany("INSERT OR IGNORE INTO users VALUES (?, ?, ?, ?, ?, ?, ?)", users)

connection.commit()
connection.close()
