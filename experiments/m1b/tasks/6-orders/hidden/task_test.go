package shop

import "testing"

func stock(s *Server, id int) int {
	p, _ := s.store.FindProduct(id)
	return p.Stock
}

func TestOrderLifecycle(t *testing.T) {
	s := seeded()
	want := `{"id":4,"product_id":3,"quantity":10,"total":40000}`
	check(t, call(s, "POST", "/orders", `{"product_id":3,"quantity":10,"total":1}`), 201, want)
	if n := stock(s, 3); n != 0 {
		t.Errorf("stock %d after ordering, want 0", n)
	}
	check(t, call(s, "GET", "/orders/4", ""), 200, want)
	check(t, call(s, "DELETE", "/orders/4", ""), 204, "")
	if n := stock(s, 3); n != 10 {
		t.Errorf("stock %d after cancelling, want 10", n)
	}
	fails(t, call(s, "GET", "/orders/4", ""), 404, "order not found")
}

func TestCancelWithoutProduct(t *testing.T) {
	s := seeded()
	o := s.store.AddOrder(Order{ProductID: 99, Quantity: 1, Total: 5})
	check(t, call(s, "DELETE", "/orders/4", ""), 204, "")
	if _, ok := s.store.FindOrder(o.ID); ok {
		t.Error("order not removed")
	}
}

func TestOrderErrors(t *testing.T) {
	s := seeded()
	fails(t, call(s, "POST", "/orders", `{`), 400, "invalid JSON")
	fails(t, call(s, "POST", "/orders", `{"product_id":99,"quantity":0}`), 400, "quantity must be at least 1")
	fails(t, call(s, "POST", "/orders", `{"product_id":99,"quantity":1}`), 404, "product not found")
	fails(t, call(s, "POST", "/orders", `{"product_id":1,"quantity":4}`), 409, "not enough stock")
	if n := stock(s, 1); n != 3 {
		t.Errorf("stock changed to %d", n)
	}
	for _, m := range []string{"GET", "DELETE"} {
		fails(t, call(s, m, "/orders/x", ""), 400, "invalid id")
		fails(t, call(s, m, "/orders/0", ""), 400, "invalid id")
		fails(t, call(s, m, "/orders/99", ""), 404, "order not found")
	}
}
