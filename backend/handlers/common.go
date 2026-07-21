package handlers

import (
	"encoding/json"
	"net/http"

	"dnschecker/models"
)

// writeError, standart hata formatında bir JSON cevap yazar.
func writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(models.ErrorResponse{
		Error: message,
		Code:  code,
	})
}
