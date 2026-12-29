package shop

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, 400, "invalid JSON")
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	switch {
	case p.Name == "":
		writeError(w, 400, "name is required")
		return
	case len([]rune(p.Name)) > 50:
		writeError(w, 400, "name is too long")
		return
	case p.Price <= 0:
		writeError(w, 400, "price must be positive")
		return
	case p.Stock < 0:
		writeError(w, 400, "stock must not be negative")
		return
	}
	for _, q := range s.store.AllProducts() {
		if strings.EqualFold(q.Name, p.Name) {
			writeError(w, 409, "name already exists")
			return
		}
	}
	p = s.store.AddProduct(p)
	w.Header().Set("Location", fmt.Sprintf("/products/%d", p.ID))
	writeJSON(w, 201, p)
}
