-- +goose Up
CREATE TABLE sessions (
    id bytea PRIMARY KEY,
    "userId" uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    "createdAt" timestamptz NOT NULL DEFAULT now(),
    "expiresAt" timestamptz NOT NULL
);

CREATE INDEX sessions_user_id_idx ON sessions ("userId");

-- +goose Down
DROP TABLE sessions;
