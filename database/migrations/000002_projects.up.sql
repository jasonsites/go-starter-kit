CREATE TABLE projects (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE tasks ADD COLUMN project_id uuid REFERENCES projects(id);
CREATE INDEX tasks_project_created_idx ON tasks (project_id, created_at DESC, id);
