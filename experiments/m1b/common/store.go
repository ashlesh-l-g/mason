package shop

import (
	"slices"
	"sync"
)

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	Stock int    `json:"stock"`
}

type Order struct {
	ID        int `json:"id"`
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
	Total     int `json:"total"`
}

type Supplier struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Store keeps all data in memory. Its methods are safe for concurrent use.
type Store struct {
	mu        sync.Mutex
	nextID    int
	products  []Product
	orders    []Order
	suppliers []Supplier
}

// AddProduct saves p under a new ID and returns the saved product.
func (st *Store) AddProduct(p Product) Product {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.nextID++
	p.ID = st.nextID
	st.products = append(st.products, p)
	return p
}

// FindProduct returns the product with this ID, and false if there is none.
func (st *Store) FindProduct(id int) (Product, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	i := slices.IndexFunc(st.products, func(p Product) bool { return p.ID == id })
	if i < 0 {
		return Product{}, false
	}
	return st.products[i], true
}

// AllProducts returns a copy of all products in the order they were added.
func (st *Store) AllProducts() []Product {
	st.mu.Lock()
	defer st.mu.Unlock()
	return slices.Clone(st.products)
}

// SaveProduct replaces the product that has the same ID. It returns false if there is none.
func (st *Store) SaveProduct(p Product) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	i := slices.IndexFunc(st.products, func(q Product) bool { return q.ID == p.ID })
	if i < 0 {
		return false
	}
	st.products[i] = p
	return true
}

// RemoveProduct deletes the product with this ID. It returns false if there is none.
func (st *Store) RemoveProduct(id int) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	n := len(st.products)
	st.products = slices.DeleteFunc(st.products, func(p Product) bool { return p.ID == id })
	return len(st.products) < n
}

// AddOrder saves o under a new ID and returns the saved order.
func (st *Store) AddOrder(o Order) Order {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.nextID++
	o.ID = st.nextID
	st.orders = append(st.orders, o)
	return o
}

// FindOrder returns the order with this ID, and false if there is none.
func (st *Store) FindOrder(id int) (Order, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	i := slices.IndexFunc(st.orders, func(o Order) bool { return o.ID == id })
	if i < 0 {
		return Order{}, false
	}
	return st.orders[i], true
}

// RemoveOrder deletes the order with this ID. It returns false if there is none.
func (st *Store) RemoveOrder(id int) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	n := len(st.orders)
	st.orders = slices.DeleteFunc(st.orders, func(o Order) bool { return o.ID == id })
	return len(st.orders) < n
}

// FindSupplier returns the supplier with this code, and false if there is none.
func (st *Store) FindSupplier(code string) (Supplier, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	i := slices.IndexFunc(st.suppliers, func(s Supplier) bool { return s.Code == code })
	if i < 0 {
		return Supplier{}, false
	}
	return st.suppliers[i], true
}
