package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"dnschecker/models"
	"dnschecker/resolver"
)

// GetRecords, GET /api/records?domain=... isteğini işler.
func GetRecords(w http.ResponseWriter, r *http.Request) {
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))
	if domain == "" {
		writeError(w, http.StatusBadRequest, "domain parametresi zorunludur")
		return
	}

	records := resolver.GetAllRecords(r.Context(), domain)

	resp := models.RecordsResponse{
		Domain:  domain,
		Records: records,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
