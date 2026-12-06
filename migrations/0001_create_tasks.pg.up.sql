-- Tasks, written by tenon gen resource for PostgreSQL: each database has
-- its own file because the column types differ.
CREATE TABLE tasks (
	id UUID NOT NULL PRIMARY KEY,
	title VARCHAR(255) NOT NULL,
	done BOOLEAN NOT NULL,
	created_at TIMESTAMPTZ NOT NULL,
	updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX tasks_created ON tasks (created_at);
