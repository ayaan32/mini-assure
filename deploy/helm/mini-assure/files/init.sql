-- Creates the audit table and its two users.
-- Postgres runs this file once, the first time it starts with an empty volume.

-- Copy the passwords from environment variables, so they are not in Git.
\getenv runner_password RUNNER_DB_PASSWORD
\getenv api_password API_DB_PASSWORD

CREATE TABLE results (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id        uuid NOT NULL,
    time          timestamptz NOT NULL,
    kind          text NOT NULL,
    prompt        text NOT NULL,
    -- These can be empty (NULL), because a failed step has no reply or score.
    reply         text,
    prompt_score  double precision,
    reply_score   double precision,
    model_version text,
    status        text NOT NULL CHECK (status IN ('ok', 'failed')),
    error         text
);

-- The API will look results up by run, so index that column.
CREATE INDEX results_run_id ON results (run_id);

-- A new user can log in, but cannot touch the table until we allow it.
CREATE USER runner PASSWORD :'runner_password';
CREATE USER api PASSWORD :'api_password';

GRANT INSERT ON results TO runner;
GRANT SELECT ON results TO api;
