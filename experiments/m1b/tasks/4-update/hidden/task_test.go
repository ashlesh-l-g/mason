package shop

import "testing"

func TestUpdate(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{`{"stock":0}`, `{"id":1,"name":"Desk","price":9000,"stock":0}`},
		{`{"price":100}`, `{"id":1,"name":"Desk","price":100,"stock":3}`},
		{`{"name":" Table "}`, `{"id":1,"name":"Table","price":9000,"stock":3}`},
		{`{"name":"Table","price":1,"stock":2}`, `{"id":1,"name":"Table","price":1,"stock":2}`},
	} {
		s := seeded()
		check(t, call(s, "PATCH", "/products/1", c.body), 200, c.want)
		p, _ := s.store.FindProduct(1)
		rec := call(s, "PATCH", "/products/1", `{"stock":7}`)
		p.Stock = 7
		if q, _ := s.store.FindProduct(1); rec.Code != 200 || q != p {
			t.Errorf("%s: stored %v after a second change, want %v", c.body, q, p)
		}
	}
}

func TestUpdateErrors(t *testing.T) {
	for _, c := range []struct {
		id, body string
		code     int
		msg      string
	}{
		{"x", `{"price":1}`, 400, "invalid id"},
		{"0", `{"price":1}`, 400, "invalid id"},
		{"99", `{"price":1}`, 404, "product not found"},
		{"1", `{"price"`, 400, "invalid JSON"},
		{"1", `{}`, 400, "nothing to update"},
		{"1", `{"name":"  "}`, 400, "name is required"},
		{"1", `{"name":"New","price":0}`, 400, "price must be positive"},
		{"1", `{"price":5,"stock":-1}`, 400, "stock must not be negative"},
	} {
		s := seeded()
		fails(t, call(s, "PATCH", "/products/"+c.id, c.body), c.code, c.msg)
		if p, _ := s.store.FindProduct(1); p != (Product{1, "Desk", 9000, 3}) {
			t.Errorf("%s: stored product changed to %v", c.msg, p)
		}
	}
}
