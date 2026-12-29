package shop

import "net/http"

// getSupplier handles GET /suppliers/{code}.
func (s *Server) getSupplier(w http.ResponseWriter, r *http.Request) {
	supplier, ok := s.store.FindSupplier(r.PathValue("code"))
	if !ok {
		writeError(w, http.StatusNotFound, "supplier not found")
		return
	}
	writeJSON(w, http.StatusOK, supplier)
}
