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
	newRouter(find, nil).ServeHTTP(response, httptest.NewRequest("GET", path, nil))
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

// post asks for a new run, with a fake in place of Kubernetes.
func post(start startRun) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	newRouter(nil, start).ServeHTTP(response, httptest.NewRequest("POST", "/runs", nil))
	return response
}

func TestStartRun(t *testing.T) {
	var started string
	response := post(func(_ context.Context, runID string) error {
		started = runID
		return nil
	})
	if response.Code != 202 {
		t.Errorf("want status 202, got %d", response.Code)
	}
	// The caller must get the same id as the Job, or they can never find the run.
	if want := `"run_id":"` + started + `"`; !strings.Contains(response.Body.String(), want) {
		t.Errorf("want %s in body, got: %s", want, response.Body.String())
	}
}

func TestStartRunFails(t *testing.T) {
	response := post(func(context.Context, string) error { return errors.New("forbidden") })
	if response.Code != 503 {
		t.Errorf("want status 503, got %d", response.Code)
	}
}
