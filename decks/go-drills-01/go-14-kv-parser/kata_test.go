package kata

import (
	"errors"
	"io"
	"maps"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParse(t *testing.T) {
	in := "# comment\n\n a = 1 \nurl=x?y=z\na=2\nempty=\n"
	got, err := Parse(strings.NewReader(in))
	want := map[string]string{"a": "2", "url": "x?y=z", "empty": ""}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("Parse = %v %v, want %v", got, err, want)
	}
}

func TestParseRejectsLineWithoutSeparator(t *testing.T) {
	if _, err := Parse(strings.NewReader("a=1\nbroken\n")); err == nil {
		t.Fatal("want an error")
	}
}

func TestParseReportsReadError(t *testing.T) {
	boom := errors.New("boom")
	r := io.MultiReader(strings.NewReader("a=1\n"), iotest.ErrReader(boom))
	if _, err := Parse(r); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}
