
CREATE TABLE teams (
    team_name TEXT PRIMARY KEY
);

CREATE TABLE users (
    user_id   TEXT PRIMARY KEY,
    username  TEXT NOT NULL,
    team_name TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    CONSTRAINT fk_users_team
        FOREIGN KEY (team_name) REFERENCES teams(team_name)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);

CREATE TABLE pull_requests (
    pull_request_id    TEXT PRIMARY KEY,
    pull_request_name  TEXT NOT NULL,
    author_id          TEXT NOT NULL,
    status             TEXT NOT NULL,
    assigned_reviewers JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at         TIMESTAMPTZ NOT NULL,
    merged_at          TIMESTAMPTZ,

    CONSTRAINT fk_pull_requests_author
        FOREIGN KEY (author_id) REFERENCES users(user_id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,

    CONSTRAINT chk_pull_request_status
        CHECK (status IN ('OPEN', 'MERGED'))
);

CREATE INDEX idx_pull_requests_assigned_reviewers_gin
    ON pull_requests
    USING GIN (assigned_reviewers);
