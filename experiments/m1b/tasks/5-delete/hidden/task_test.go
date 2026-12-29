package shop

import "testing"

func TestDelete(t *testing.T) {
	for _, c := range []struct {
		target string
		id     int
	}{{"/products/2", 2}, {"/products/1?force=true", 1}} {
		s := seeded()
		check(t, call(s, "DELETE", c.target, ""), 204, "")
		if _, ok := s.store.FindProduct(c.id); ok || len(s.store.AllProducts()) != 2 {
			t.Errorf("%s: product not removed, or too many removed", c.target)
		}
	}
}

func TestDeleteErrors(t *testing.T) {
	s := seeded()
	fails(t, call(s, "DELETE", "/products/x", ""), 400, "invalid id")
	fails(t, call(s, "DELETE", "/products/0", ""), 400, "invalid id")
	fails(t, call(s, "DELETE", "/products/99", ""), 404, "product not found")
	fails(t, call(s, "DELETE", "/products/1", ""), 409, "product still in stock")
	fails(t, call(s, "DELETE", "/products/1?force=yes", ""), 409, "product still in stock")
	if len(s.store.AllProducts()) != 3 {
		t.Error("a product was removed")
	}
}
