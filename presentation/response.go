package presentation

import (
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteErrors(w http.ResponseWriter, status int, errs ...string) {
	WriteJSON(w, status, map[string][]string{"errors": errs})
}
