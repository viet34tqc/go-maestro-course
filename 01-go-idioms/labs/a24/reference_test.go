package a24

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

type finalReader struct {
	done bool
	err  error
}

func (r *finalReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	copy(p, "x")
	return 1, r.err
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestBounded(t *testing.T) {
	for _, tc := range []struct {
		input string
		max   int64
		out   string
		large bool
	}{{"abc", 3, "abc", false}, {"abcd", 3, "abc", true}, {"", 0, "", false}, {"x", 0, "", true}, {"ab", 3, "ab", false}} {
		var dst bytes.Buffer
		n, err := CopyBounded(&dst, strings.NewReader(tc.input), tc.max)
		if n != int64(len(tc.out)) || dst.String() != tc.out || errors.Is(err, ErrTooLarge) != tc.large || (err != nil && !tc.large) {
			t.Fatal(tc, n, err, dst.String())
		}
	}
	var dst bytes.Buffer
	n, err := CopyBounded(&dst, &finalReader{err: io.EOF}, 4)
	if n != 1 || err != nil || dst.String() != "x" {
		t.Fatal(n, err, dst.String())
	}
	boom := errors.New("read failed")
	dst.Reset()
	n, err = CopyBounded(&dst, &finalReader{err: boom}, 4)
	if n != 1 || !errors.Is(err, boom) {
		t.Fatal(n, err)
	}
	if _, err := CopyBounded(shortWriter{}, strings.NewReader("xx"), 4); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if _, err := CopyBounded(io.Discard, strings.NewReader(""), -1); err == nil {
		t.Fatal("negative accepted")
	}
	if _, err := CopyBounded(nil, strings.NewReader(""), 1); err == nil {
		t.Fatal("nil accepted")
	}
	if _, err := CopyBounded(io.Discard, nil, 1); err == nil {
		t.Fatal("nil reader accepted")
	}
}

func Example() {
	var dst bytes.Buffer
	n, err := CopyBounded(&dst, strings.NewReader("abcdef"), 3)
	fmt.Println(n, dst.String(), errors.Is(err, ErrTooLarge))
	// Output:
	// 3 abc true
}

type countedReader struct {
	r                *strings.Reader
	consumed, closes int
}

func (r *countedReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.consumed += n
	return n, err
}
func (r *countedReader) Close() error { r.closes++; return nil }

type failedWriter struct {
	err    error
	closes int
}

func (w *failedWriter) Write(p []byte) (int, error) { return 0, w.err }
func (w *failedWriter) Close() error                { w.closes++; return nil }
func TestBoundedConsumptionAndOwnership(t *testing.T) {
	r := &countedReader{r: strings.NewReader("abcdefgh")}
	var out bytes.Buffer
	n, err := CopyBounded(&out, r, 3)
	if n != 3 || !errors.Is(err, ErrTooLarge) || r.consumed != 4 || r.closes != 0 {
		t.Fatal(n, err, r)
	}
	failure := errors.New("disk full")
	w := &failedWriter{err: failure}
	r = &countedReader{r: strings.NewReader("abcdefgh")}
	n, err = CopyBounded(w, r, 3)
	if n != 0 || !errors.Is(err, failure) || w.closes != 0 || r.closes != 0 || r.consumed > 3 {
		t.Fatal(n, err, w, r)
	}
}
