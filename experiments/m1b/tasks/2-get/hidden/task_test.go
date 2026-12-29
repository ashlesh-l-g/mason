package shop

import "testing"

func TestGet(t *testing.T) {
	s := seeded()
	full := `{"id":2,"name":"Lamp","price":2500,"stock":0}`
	check(t, call(s, "GET", "/products/2", ""), 200, full)
	check(t, call(s, "GET", "/products/2?view=full", ""), 200, full)
	check(t, call(s, "GET", "/products/2?view=", ""), 200, full)
	check(t, call(s, "GET", "/products/2?view=summary", ""), 200, `{"id":2,"name":"Lamp"}`)
}

func TestGetErrors(t *testing.T) {
	s := seeded()
	for _, id := range []string{"abc", "0", "-1", "1.5"} {
		fails(t, call(s, "GET", "/products/"+id, ""), 400, "invalid id")
	}
	fails(t, call(s, "GET", "/products/2?view=tiny", ""), 400, "unknown view")
	fails(t, call(s, "GET", "/products/99?view=tiny", ""), 400, "unknown view")
	fails(t, call(s, "GET", "/products/99", ""), 404, "product not found")
}
