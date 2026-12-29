package shop

import (
	"net/http"
	"strconv"
)

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, 400, "invalid id")
		return
	}
	view := r.URL.Query().Get("view")
	if view != "" && view != "full" && view != "summary" {
		writeError(w, 400, "unknown view")
		return
	}
	p, ok := s.store.FindProduct(id)
	if !ok {
		writeError(w, 404, "product not found")
		return
	}
	if view == "summary" {
		writeJSON(w, 200, map[string]any{"id": p.ID, "name": p.Name})
		return
	}
	writeJSON(w, 200, p)
}
