package handlers

import (
	"net/http"
)

func (h *HandlerFacade) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := map[string]string{
		"status": "healthy",
	}

	h.writeJSON(w, http.StatusOK, response)
}
