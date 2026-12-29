package shop

import "net/http"

// Server holds what the handlers need.
type Server struct {
	store *Store
}

// Routes connects each address to its handler.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /suppliers/{code}", s.getSupplier)
	mux.HandleFunc("DELETE /products/{id}", s.deleteProduct)
	return mux
}
