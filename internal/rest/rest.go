package rest

import (
	"encoding/json"
	"net/http"
)

func ErrMethodNotAllowed(w http.ResponseWriter) {
	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

func ErrInternalServerError(w http.ResponseWriter, err error) {
	http.Error(w, "Internal Server Error: "+err.Error(), http.StatusInternalServerError)
}

func RespondJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(struct {
		StatusCode int `json:"statusCode"`
		Data       any `json:"data"`
	}{
		StatusCode: status,
		Data:       data,
	})
}
