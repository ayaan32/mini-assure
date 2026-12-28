// The API is the front door of the platform. People and scripts talk to it,
// and it talks to the audit database.
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON sends any value back as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("could not write response: %v", err)
	}
}

// getRun will return the results of one run. For now it only repeats the id.
func getRun(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	writeJSON(w, http.StatusOK, map[string]string{"run_id": id})
}

// healthz says the server is running. It does not check anything else.
func healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// newRouter connects each method and path to the function that handles it.
func newRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /runs/{id}", getRun)
	mux.HandleFunc("GET /healthz", healthz)
	return mux
}

func main() {
	log.Println("API listening on port 8080")
	// ListenAndServe only returns if something goes wrong, such as a used port.
	log.Fatal(http.ListenAndServe(":8080", newRouter()))
}
