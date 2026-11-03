package a18

import (
	"fmt"
	"testing"
)

func TestParsePort(t *testing.T) {
	for _, in := range []any{1, int64(65535), "443"} {
		got, err := ParsePort(in)
		if err != nil || got == 0 {
			t.Errorf("%v: %d %v", in, got, err)
		}
	}
	if got, err := ParsePort("443"); got != 443 || err != nil {
		t.Fatal(got, err)
	}
	for _, in := range []any{0, -1, int64(65536), "65536", " 80", "1.5", "999999999999999999999", float64(80), uint16(80), nil} {
		if _, err := ParsePort(in); err == nil {
			t.Errorf("accepted %T %v", in, in)
		}
	}
}

func Example() {
	port, err := ParsePort("443")
	fmt.Println(port, err)
	_, err = ParsePort(int64(65536))
	fmt.Println(err != nil)
	// Output:
	// 443 <nil>
	// true
}

func TestPortBoundaries(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want uint16
	}{{int(1), 1}, {int64(65535), 65535}, {"+80", 80}, {"00080", 80}} {
		got, err := ParsePort(tc.in)
		if err != nil || got != tc.want {
			t.Fatal(tc, got, err)
		}
	}
	type customInt int
	if _, err := ParsePort(customInt(80)); err == nil {
		t.Fatal("named type accepted")
	}
}
