package config

import (
	"errors"
	"io"
	"maps"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParseValid(t *testing.T) {
	got, err := Parse(strings.NewReader("\n  # note\n name = Mason \nurl=a=b=c\nempty=\n"))
	want := map[string]string{"name": "Mason", "url": "a=b=c", "empty": ""}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("got %v, %v; want %v", got, err, want)
	}
}

func TestParseEmpty(t *testing.T) {
	got, err := Parse(strings.NewReader(""))
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want empty non-nil map", got, err)
	}
}

func TestParseErrors(t *testing.T) {
	for in, want := range map[string]string{
		"a=1\n\n# c\nbroken\n": "line 4",
		"a=1\n = 2\n":          "line 2",
		"a=1\nb=2\n a =3\n":    "line 3",
	} {
		got, err := Parse(strings.NewReader(in))
		if err == nil || got != nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, %v; want nil map and error with %q", in, got, err, want)
		}
	}
}

func TestParseReadError(t *testing.T) {
	boom := errors.New("boom")
	got, err := Parse(io.MultiReader(strings.NewReader("a=1\n"), iotest.ErrReader(boom)))
	if err == nil || got != nil {
		t.Errorf("got %v, %v; want nil map and an error", got, err)
	}
}
