package shop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func seeded() *Server {
	s := &Server{store: &Store{}}
	s.store.AddProduct(Product{Name: "Desk", Price: 9000, Stock: 3})
	s.store.AddProduct(Product{Name: "Lamp", Price: 2500, Stock: 0})
	s.store.AddProduct(Product{Name: "Chair", Price: 4000, Stock: 10})
	return s
}

func call(s *Server, method, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
	return rec
}

// check compares the status and the JSON body. An empty want means an empty body.
func check(t *testing.T, rec *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status %d, want %d; body %s", rec.Code, status, rec.Body)
		return
	}
	if want == "" {
		if rec.Body.Len() != 0 {
			t.Errorf("body %q, want none", rec.Body)
		}
		return
	}
	var g, x any
	if err := json.Unmarshal(rec.Body.Bytes(), &g); err != nil {
		t.Errorf("body is not JSON: %q", rec.Body)
		return
	}
	if err := json.Unmarshal([]byte(want), &x); err != nil {
		panic(err)
	}
	if !reflect.DeepEqual(g, x) {
		t.Errorf("body %s, want %s", strings.TrimSpace(rec.Body.String()), want)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type %q", ct)
	}
}

func fails(t *testing.T, rec *httptest.ResponseRecorder, status int, msg string) {
	t.Helper()
	check(t, rec, status, `{"error":"`+msg+`"}`)
}

var _ = http.StatusOK
