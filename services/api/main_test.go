package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// get sends a request to the router in memory, so no server is needed.
func get(path string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	newRouter().ServeHTTP(response, httptest.NewRequest("GET", path, nil))
	return response
}

func TestHealthz(t *testing.T) {
	response := get("/healthz")
	if response.Code != 200 {
		t.Fatalf("want status 200, got %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), `"status":"ok"`) {
		t.Errorf("unexpected body: %s", response.Body.String())
	}
}

func TestGetRunReadsIDFromPath(t *testing.T) {
	response := get("/runs/abc")
	if response.Code != 200 {
		t.Fatalf("want status 200, got %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), `"run_id":"abc"`) {
		t.Errorf("unexpected body: %s", response.Body.String())
	}
}
