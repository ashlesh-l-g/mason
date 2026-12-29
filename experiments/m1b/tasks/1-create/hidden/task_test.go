package shop

import (
	"strings"
	"testing"
)

func TestCreate(t *testing.T) {
	s := seeded()
	rec := call(s, "POST", "/products", `{"name":"  Shelf ","price":1500,"stock":0}`)
	check(t, rec, 201, `{"id":4,"name":"Shelf","price":1500,"stock":0}`)
	if l := rec.Header().Get("Location"); l != "/products/4" {
		t.Errorf("Location %q", l)
	}
	if p, ok := s.store.FindProduct(4); !ok || p.Name != "Shelf" {
		t.Errorf("stored %v, %v", p, ok)
	}
}

func TestCreateLongestName(t *testing.T) {
	if rec := call(seeded(), "POST", "/products", `{"name":"`+strings.Repeat("a", 50)+`","price":1,"stock":1}`); rec.Code != 201 {
		t.Errorf("50 characters: status %d", rec.Code)
	}
}

func TestCreateErrors(t *testing.T) {
	for _, c := range []struct {
		body string
		code int
		msg  string
	}{
		{`{"name":`, 400, "invalid JSON"},
		{`{"name":"   ","price":0,"stock":1}`, 400, "name is required"},
		{`{"name":"` + strings.Repeat("a", 51) + `","price":1,"stock":1}`, 400, "name is too long"},
		{`{"name":"Rug","price":0,"stock":-1}`, 400, "price must be positive"},
		{`{"name":"Rug","price":5,"stock":-1}`, 400, "stock must not be negative"},
		{`{"name":" dESK","price":5,"stock":1}`, 409, "name already exists"},
	} {
		s := seeded()
		fails(t, call(s, "POST", "/products", c.body), c.code, c.msg)
		if n := len(s.store.AllProducts()); n != 3 {
			t.Errorf("%s: %d products stored, want 3", c.msg, n)
		}
	}
}
