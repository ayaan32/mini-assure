// The API is the front door of the platform. People and scripts talk to it,
// and it talks to the audit database.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// writeJSON sends any value back as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("could not write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// getRun returns a handler that looks up one run and sends back its results.
func getRun(find findResults) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var runID pgtype.UUID
		if err := runID.Scan(id); err != nil {
			writeError(w, http.StatusBadRequest, "run id must be a UUID")
			return
		}

		// Give up after 5 seconds, so a stuck database cannot hang the caller.
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		results, err := find(ctx, runID)

		if err != nil {
			// The caller gets a short message. The real cause goes in our logs.
			log.Printf("could not read run %s: %v", id, err)
			writeError(w, http.StatusServiceUnavailable, "could not read from the audit database")
			return
		}
		if len(results) == 0 {
			writeError(w, http.StatusNotFound, "no such run")
			return
		}

		failed := 0
		for _, result := range results {
			if result.Status == "failed" {
				failed++
			}
		}
		// Send the counts too, so "nothing missed" is never confused with
		// "nothing checked".
		writeJSON(w, http.StatusOK, map[string]any{
			"run_id":  id,
			"total":   len(results),
			"failed":  failed,
			"results": results,
		})
	}
}

// postRun returns a handler that starts a run and sends back its id.
func postRun(start startRun) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// We choose the id, so we can tell the caller which run to ask for later.
		runID := uuid.New().String()

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := start(ctx, runID); err != nil {
			log.Printf("could not start run %s: %v", runID, err)
			writeError(w, http.StatusServiceUnavailable, "could not start the run")
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"run_id": runID})
	}
}

// healthz says the server is running. It does not check anything else.
func healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// newRouter connects each method and path to the function that handles it.
func newRouter(find findResults, start startRun) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /runs", postRun(start))
	mux.HandleFunc("GET /runs/{id}", getRun(find))
	mux.HandleFunc("GET /healthz", healthz)
	return mux
}

func main() {
	// The empty text means: read PGHOST, PGUSER, PGPASSWORD and PGDATABASE.
	pool, err := pgxpool.New(context.Background(), "")
	if err != nil {
		log.Fatalf("bad database settings: %v", err)
	}
	defer pool.Close()

	start := startRun(func(context.Context, string) error {
		return errors.New("not running inside Kubernetes")
	})
	// Uses the ServiceAccount token that Kubernetes puts in the pod.
	if config, err := rest.InClusterConfig(); err != nil {
		// In Docker Compose there is no Kubernetes, but reading results still works.
		log.Printf("cannot start runs: %v", err)
	} else {
		client, err := kubernetes.NewForConfig(config)
		if err != nil {
			log.Fatalf("bad Kubernetes settings: %v", err)
		}
		start = startInKubernetes(client, os.Getenv("POD_NAMESPACE"))
	}

	log.Println("API listening on port 8080")
	// ListenAndServe only returns if something goes wrong, such as a used port.
	log.Fatal(http.ListenAndServe(":8080", newRouter(findInPostgres(pool), start)))
}
