package shop

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size := 1, 10
	var err error
	if v := q.Get("page"); v != "" {
		if page, err = strconv.Atoi(v); err != nil || page < 1 {
			writeError(w, 400, "invalid page")
			return
		}
	}
	if v := q.Get("size"); v != "" {
		if size, err = strconv.Atoi(v); err != nil || size < 1 {
			writeError(w, 400, "invalid size")
			return
		}
	}
	size = min(size, 100)
	search := strings.ToLower(q.Get("search"))
	items := []Product{}
	for _, p := range s.store.AllProducts() {
		if strings.Contains(strings.ToLower(p.Name), search) {
			items = append(items, p)
		}
	}
	slices.SortFunc(items, func(a, b Product) int {
		return cmp.Or(cmp.Compare(a.Price, b.Price), cmp.Compare(a.Name, b.Name))
	})
	total := len(items)
	start := min((page-1)*size, total)
	end := min(start+size, total)
	writeJSON(w, 200, map[string]any{"items": items[start:end], "page": page, "size": size, "total": total})
}
