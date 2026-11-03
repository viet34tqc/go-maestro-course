package a11

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestDelegation(t *testing.T) {
	r, err := NewCountingReader(strings.NewReader("abc"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r)
	if err != nil || string(b) != "abc" || r.Bytes() != 3 {
		t.Fatal(string(b), r.Bytes(), err)
	}
	p := make([]byte, 1)
	if n, err := r.Read(p); n != 0 || err != io.EOF || r.Bytes() != 3 {
		t.Fatal(n, err)
	}
	if _, err := NewCountingReader(nil); err == nil {
		t.Fatal("nil reader")
	}
	s := &partialReader{}
	c, _ := NewCountingReader(s)
	n, err := c.Read(p)
	if n != 1 || !errors.Is(err, errRead) || c.Bytes() != 1 {
		t.Fatal(n, err)
	}
}

var errRead = errors.New("partial")

type partialReader struct{}

func (*partialReader) Read(p []byte) (int, error) { p[0] = 'x'; return 1, errRead }

func Example() {
	r, _ := NewCountingReader(strings.NewReader("abc"))
	_, _ = io.ReadAll(r)
	fmt.Println(r.Bytes())
	// Output:
	// 3
}
