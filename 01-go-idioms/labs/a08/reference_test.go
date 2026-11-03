package a08

import (
	"fmt"
	"testing"
)

func TestEndpoint(t *testing.T) {
	for _, s := range []string{"https://example.com/api", "http://localhost:8080"} {
		e, err := NewEndpoint(s)
		if err != nil || e.String() != s {
			t.Fatal(e, err)
		}
	}
	for _, s := range []string{"", "/relative", "ftp://example.com", "https://user:pass@example.com", "https://"} {
		if _, err := NewEndpoint(s); err == nil {
			t.Fatal("invalid endpoint", s)
		}
	}
}

func Example() {
	e, _ := NewEndpoint("https://example.com/api")
	fmt.Println(e.String())
	// Output:
	// https://example.com/api
}
