package a15

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestPortJSON(t *testing.T) {
	for _, s := range []string{"443", `"443"`, " 443 "} {
		var p Port
		if err := json.Unmarshal([]byte(s), &p); err != nil || p != 443 {
			t.Fatal(p, err)
		}
		b, err := json.Marshal(p)
		if err != nil || string(b) != "443" {
			t.Fatal(string(b), err)
		}
	}
	for _, s := range []string{"0", "65536", "-1", "1.5", "null", `""`, "true", "{}", "1e2"} {
		p := Port(80)
		if err := json.Unmarshal([]byte(s), &p); err == nil || p != 80 {
			t.Fatal("must reject without mutation", s, p, err)
		}
	}
	if _, err := json.Marshal(Port(0)); err == nil {
		t.Fatal("invalid output")
	}
}

func Example() {
	var p Port
	_ = json.Unmarshal([]byte(`"443"`), &p)
	b, _ := json.Marshal(p)
	fmt.Println(string(b))
	// Output:
	// 443
}
