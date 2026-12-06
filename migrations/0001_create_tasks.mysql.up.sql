-- Tasks, written by tenon gen resource for MySQL: each database has
-- its own file because the column types differ.
CREATE TABLE tasks (
	id VARCHAR(36) NOT NULL PRIMARY KEY,
	title VARCHAR(255) NOT NULL,
	done BOOLEAN NOT NULL,
	created_at DATETIME(6) NOT NULL,
	updated_at DATETIME(6) NOT NULL
);
CREATE INDEX tasks_created ON tasks (created_at);
