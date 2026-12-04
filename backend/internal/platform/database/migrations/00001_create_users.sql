-- +goose Up
CREATE TYPE role AS ENUM ('admin', 'member');

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    email text NOT NULL,
    name text NOT NULL,
    role role NOT NULL DEFAULT 'member',
    "passwordHash" text NOT NULL,
    "createdAt" timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

-- +goose Down
DROP TABLE users;
DROP TYPE role;
