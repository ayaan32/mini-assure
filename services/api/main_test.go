package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

const someRun = "/runs/11111111-1111-1111-1111-111111111111"

// fakeFind stands in for Postgres and always gives the same answer.
func fakeFind(results []Result, err error) findResults {
	return func(context.Context, pgtype.UUID) ([]Result, error) {
		return results, err
	}
}

// check sends a request in memory, then checks the status code and the body.
func check(t *testing.T, find findResults, path string, wantStatus int, wantBody string) {
	t.Helper()
	response := httptest.NewRecorder()
	newRouter(find).ServeHTTP(response, httptest.NewRequest("GET", path, nil))
	if response.Code != wantStatus {
		t.Errorf("want status %d, got %d", wantStatus, response.Code)
	}
	if !strings.Contains(response.Body.String(), wantBody) {
		t.Errorf("want %s in body, got: %s", wantBody, response.Body.String())
	}
}

func TestHealthz(t *testing.T) {
	check(t, fakeFind(nil, nil), "/healthz", 200, `"status":"ok"`)
}

func TestRunFound(t *testing.T) {
	results := []Result{{Status: "ok"}, {Status: "failed"}}
	check(t, fakeFind(results, nil), someRun, 200, `"failed":1`)
}

func TestRunNotFound(t *testing.T) {
	check(t, fakeFind(nil, nil), someRun, 404, `"error"`)
}

func TestDatabaseDown(t *testing.T) {
	check(t, fakeFind(nil, errors.New("connection refused")), someRun, 503, `"error"`)
}

func TestBadRunID(t *testing.T) {
	check(t, fakeFind(nil, nil), "/runs/abc", 400, `"error"`)
}
