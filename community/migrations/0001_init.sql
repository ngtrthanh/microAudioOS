PRAGMA foreign_keys=ON;
CREATE TABLE posts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  parent_id INTEGER REFERENCES posts(id),
  category TEXT NOT NULL CHECK(category IN ('listening','research','hardware','project')),
  author TEXT NOT NULL,
  title TEXT NOT NULL,
  body TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected')),
  stage TEXT NOT NULL DEFAULT 'new' CHECK(stage IN ('new','review','accepted','testing','done','declined')),
  review_note TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  CHECK(parent_id IS NULL OR title='')
);
CREATE INDEX posts_public ON posts(parent_id,status,category,id);
CREATE INDEX posts_moderation ON posts(status,id);
CREATE TABLE pledges (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  author TEXT NOT NULL,
  kind TEXT NOT NULL CHECK(kind IN ('ai','time','hardware','funds')),
  amount INTEGER NOT NULL CHECK(amount BETWEEN 1 AND 1000000000),
  details TEXT NOT NULL,
  contact TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected','fulfilled')),
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE INDEX pledges_moderation ON pledges(status,id);
CREATE INDEX pledges_ledger ON pledges(status,kind);
CREATE TABLE audit (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  entity TEXT NOT NULL CHECK(entity IN ('posts','pledges')),
  entity_id INTEGER NOT NULL,
  action TEXT NOT NULL,
  old_value TEXT NOT NULL,
  new_value TEXT NOT NULL,
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
