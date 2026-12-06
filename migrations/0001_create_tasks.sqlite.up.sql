-- Tasks, written by tenon gen resource for SQLite: each database has
-- its own file because the column types differ.
CREATE TABLE tasks (
	id VARCHAR(36) NOT NULL PRIMARY KEY,
	title TEXT NOT NULL,
	done BOOLEAN NOT NULL,
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL
);
CREATE INDEX tasks_created ON tasks (created_at);
