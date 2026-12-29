package lru

import "testing"

func has(t *testing.T, c *Cache, key string, want int) {
	t.Helper()
	if got, ok := c.Get(key); !ok || got != want {
		t.Errorf("Get(%q) = %d, %v; want %d, true", key, got, ok, want)
	}
}

func gone(t *testing.T, c *Cache, key string) {
	t.Helper()
	if got, ok := c.Get(key); ok {
		t.Errorf("Get(%q) = %d, true; want it dropped", key, got)
	}
}

func TestGetRefreshes(t *testing.T) {
	c := New(2)
	c.Put("a", 1)
	c.Put("b", 2)
	has(t, c, "a", 1)
	c.Put("c", 3)
	gone(t, c, "b")
	has(t, c, "a", 1)
	has(t, c, "c", 3)
}

func TestPutExisting(t *testing.T) {
	c := New(2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("a", 10)
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2", c.Len())
	}
	c.Put("c", 3)
	gone(t, c, "b")
	has(t, c, "a", 10)
	has(t, c, "c", 3)
}

func TestLenBounded(t *testing.T) {
	c := New(1)
	for i, k := range []string{"a", "b", "c", "c"} {
		c.Put(k, i)
		if c.Len() != 1 {
			t.Fatalf("Len = %d after %q, want 1", c.Len(), k)
		}
	}
	gone(t, c, "a")
	has(t, c, "c", 3)
}
