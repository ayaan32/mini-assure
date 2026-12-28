package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Result is one row of the audit table.
// A * means the value can be empty: NULL in Postgres, null in JSON.
type Result struct {
	Time         time.Time `db:"time" json:"time"`
	Kind         string    `db:"kind" json:"kind"`
	Prompt       string    `db:"prompt" json:"prompt"`
	Reply        *string   `db:"reply" json:"reply"`
	PromptScore  *float64  `db:"prompt_score" json:"prompt_score"`
	ReplyScore   *float64  `db:"reply_score" json:"reply_score"`
	ModelVersion *string   `db:"model_version" json:"model_version"`
	Status       string    `db:"status" json:"status"`
	Error        *string   `db:"error" json:"error"`
}

// findResults is any function that can look up the results of a run.
// The server uses Postgres. The tests use a fake, so they need no database.
type findResults func(ctx context.Context, runID pgtype.UUID) ([]Result, error)

// findInPostgres returns a findResults that reads from the audit table.
func findInPostgres(pool *pgxpool.Pool) findResults {
	return func(ctx context.Context, runID pgtype.UUID) ([]Result, error) {
		// $1 is a placeholder, like %(run_id)s in the runner.
		rows, err := pool.Query(ctx, `
			SELECT time, kind, prompt, reply, prompt_score, reply_score,
			       model_version, status, error
			FROM results WHERE run_id = $1 ORDER BY id`, runID)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowToStructByName[Result])
	}
}
