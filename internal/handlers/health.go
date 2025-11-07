package handlers

import (
	"encoding/json"
	"net/http"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	resp := map[string]string{"status": "ok"}

	w.Header().Set("Content-Type", "application/json") // tell browser we’re returning JSON
	json.NewEncoder(w).Encode(resp)                    // convert our map into JSON and send to client
}
