package shop

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (s *Server) registerOrders(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders", s.createOrder)
	mux.HandleFunc("GET /orders/{id}", s.getOrder)
	mux.HandleFunc("DELETE /orders/{id}", s.deleteOrder)
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeError(w, 400, "invalid JSON")
		return
	}
	if o.Quantity < 1 {
		writeError(w, 400, "quantity must be at least 1")
		return
	}
	p, ok := s.store.FindProduct(o.ProductID)
	if !ok {
		writeError(w, 404, "product not found")
		return
	}
	if o.Quantity > p.Stock {
		writeError(w, 409, "not enough stock")
		return
	}
	p.Stock -= o.Quantity
	s.store.SaveProduct(p)
	o.Total = p.Price * o.Quantity
	writeJSON(w, 201, s.store.AddOrder(o))
}

func (s *Server) findOrder(w http.ResponseWriter, r *http.Request) (Order, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, 400, "invalid id")
		return Order{}, false
	}
	o, ok := s.store.FindOrder(id)
	if !ok {
		writeError(w, 404, "order not found")
	}
	return o, ok
}

func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) {
	if o, ok := s.findOrder(w, r); ok {
		writeJSON(w, 200, o)
	}
}

func (s *Server) deleteOrder(w http.ResponseWriter, r *http.Request) {
	o, ok := s.findOrder(w, r)
	if !ok {
		return
	}
	if p, ok := s.store.FindProduct(o.ProductID); ok {
		p.Stock += o.Quantity
		s.store.SaveProduct(p)
	}
	s.store.RemoveOrder(o.ID)
	w.WriteHeader(204)
}
