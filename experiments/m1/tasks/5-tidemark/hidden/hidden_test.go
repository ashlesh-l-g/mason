package tidemarkapp

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestKeepLong(t *testing.T) {
	items := []string{"aaa", "b", "cccc", "dd", "eee", "f", "ggg"}
	want := []string{"aaa", "cccc", "eee", "ggg"}
	for _, batch := range []int{1, 2, 3, 7, 20} {
		got, err := KeepLong(items, batch, 3)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("batch %d: got %v, %v; want %v", batch, got, err, want)
		}
	}
}

func TestEmpty(t *testing.T) {
	if got, err := KeepLong(nil, 3, 1); err != nil || len(got) != 0 {
		t.Errorf("got %v, %v; want nothing", got, err)
	}
}

func TestBadBatch(t *testing.T) {
	for _, b := range []int{0, -1} {
		if _, err := KeepLong([]string{"a"}, b, 1); err == nil {
			t.Errorf("batch %d: want an error", b)
		}
	}
}

func TestUsesLibrary(t *testing.T) {
	src, err := os.ReadFile("process.go")
	if err != nil || !strings.Contains(string(src), ".Drain(") {
		t.Error("process.go does not use the tidemark library")
	}
}
