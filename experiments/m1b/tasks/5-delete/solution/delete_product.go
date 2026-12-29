package shop

import (
	"net/http"
	"strconv"
)

func (s *Server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, 400, "invalid id")
		return
	}
	p, ok := s.store.FindProduct(id)
	if !ok {
		writeError(w, 404, "product not found")
		return
	}
	if p.Stock > 0 && r.URL.Query().Get("force") != "true" {
		writeError(w, 409, "product still in stock")
		return
	}
	s.store.RemoveProduct(id)
	w.WriteHeader(204)
}
