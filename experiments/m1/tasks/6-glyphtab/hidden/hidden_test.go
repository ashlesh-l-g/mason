package report

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestStock(t *testing.T) {
	items := []Item{{"screw", 120}, {"bolt", 7}, {"nut", 30}}
	orig := slices.Clone(items)
	want := "Item  | Qty\nbolt  |   7\nnut   |  30\nscrew | 120\nTotal | 157\n"
	got, err := Stock(items)
	if err != nil || got != want {
		t.Errorf("got %v:\n%s\nwant:\n%s", err, got, want)
	}
	if !slices.Equal(items, orig) {
		t.Error("the caller's slice was reordered")
	}
}

func TestStockEmpty(t *testing.T) {
	want := "Item  | Qty\nTotal |   0\n"
	if got, err := Stock(nil); err != nil || got != want {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
}

func TestUsesLibrary(t *testing.T) {
	src, err := os.ReadFile("report.go")
	if err != nil || !strings.Contains(string(src), ".Press(") {
		t.Error("report.go does not use the glyphtab library")
	}
}
