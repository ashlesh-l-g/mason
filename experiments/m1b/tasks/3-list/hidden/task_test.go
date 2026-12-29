package shop

import (
	"fmt"
	"testing"
)

const (
	desk  = `{"id":1,"name":"Desk","price":9000,"stock":3}`
	lamp  = `{"id":2,"name":"Lamp","price":2500,"stock":0}`
	chair = `{"id":3,"name":"Chair","price":4000,"stock":10}`
	clamp = `{"id":4,"name":"Clamp","price":2500,"stock":1}`
)

func result(items string, page, size, total int) string {
	return fmt.Sprintf(`{"items":[%s],"page":%d,"size":%d,"total":%d}`, items, page, size, total)
}

func TestList(t *testing.T) {
	s := seeded()
	s.store.AddProduct(Product{Name: "Clamp", Price: 2500, Stock: 1})
	for _, c := range []struct{ query, want string }{
		{"", result(clamp+","+lamp+","+chair+","+desk, 1, 10, 4)},
		{"?page=&size=&search=", result(clamp+","+lamp+","+chair+","+desk, 1, 10, 4)},
		{"?size=3", result(clamp+","+lamp+","+chair, 1, 3, 4)},
		{"?size=3&page=2", result(desk, 2, 3, 4)},
		{"?page=3&size=3", result("", 3, 3, 4)},
		{"?size=500", result(clamp+","+lamp+","+chair+","+desk, 1, 100, 4)},
		{"?search=LAM", result(clamp+","+lamp, 1, 10, 2)},
		{"?search=lam&size=1&page=2", result(lamp, 2, 1, 2)},
		{"?search=sofa", result("", 1, 10, 0)},
	} {
		t.Run(c.query, func(t *testing.T) { check(t, call(s, "GET", "/products"+c.query, ""), 200, c.want) })
	}
}

func TestListErrors(t *testing.T) {
	for _, v := range []string{"0", "-2", "x"} {
		fails(t, call(seeded(), "GET", "/products?page="+v, ""), 400, "invalid page")
		fails(t, call(seeded(), "GET", "/products?size="+v, ""), 400, "invalid size")
	}
}

func TestListNoProducts(t *testing.T) {
	check(t, call(&Server{store: &Store{}}, "GET", "/products", ""), 200, result("", 1, 10, 0))
}
