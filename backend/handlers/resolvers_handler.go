package handlers

import (
	"encoding/json"
	"net/http"

	"dnschecker/config"
)

// GetResolvers, GET /api/resolvers isteğini işler; frontend'in kullanabileceği
// statik resolver listesini döner.
func GetResolvers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"resolvers": config.Resolvers,
	})
}
