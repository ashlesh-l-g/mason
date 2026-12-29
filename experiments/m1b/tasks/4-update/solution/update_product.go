package shop

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) updateProduct(w http.ResponseWriter, r *http.Request) {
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
	var in struct {
		Name  *string `json:"name"`
		Price *int    `json:"price"`
		Stock *int    `json:"stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, 400, "invalid JSON")
		return
	}
	if in.Name == nil && in.Price == nil && in.Stock == nil {
		writeError(w, 400, "nothing to update")
		return
	}
	if in.Name != nil {
		if p.Name = strings.TrimSpace(*in.Name); p.Name == "" {
			writeError(w, 400, "name is required")
			return
		}
	}
	if in.Price != nil {
		if p.Price = *in.Price; p.Price <= 0 {
			writeError(w, 400, "price must be positive")
			return
		}
	}
	if in.Stock != nil {
		if p.Stock = *in.Stock; p.Stock < 0 {
			writeError(w, 400, "stock must not be negative")
			return
		}
	}
	s.store.SaveProduct(p)
	writeJSON(w, 200, p)
}
