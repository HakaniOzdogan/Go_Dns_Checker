package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"dnschecker/resolver"
)

// GetPropagation, GET /api/propagation?domain=...&type=... isteğini işler.
func GetPropagation(w http.ResponseWriter, r *http.Request) {
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))
	recordType := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("type")))

	if domain == "" {
		writeError(w, http.StatusBadRequest, "domain parametresi zorunludur")
		return
	}
	if recordType == "" {
		recordType = "A"
	}
	if !resolver.IsSupportedType(recordType) {
		writeError(w, http.StatusBadRequest, "desteklenmeyen record type: "+recordType)
		return
	}

	resp := resolver.CheckPropagation(domain, recordType)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
