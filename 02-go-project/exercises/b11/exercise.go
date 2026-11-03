// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Health struct {
	Started  atomic.Bool
	Ready    atomic.Bool
	Draining atomic.Bool
}

func Probe(h *Health, kind string) int { panic("exercise not implemented") }
func (h *Health) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := Probe(h, r.URL.Query().Get("kind"))
	w.WriteHeader(code)
	fmt.Fprintln(w, http.StatusText(code))
}
func main() {
	h := &Health{}
	h.Started.Store(true)
	h.Ready.Store(true)
	fmt.Println(Probe(h, "live"), Probe(h, "ready"))
	h.Draining.Store(true)
	fmt.Println(Probe(h, "ready"))
}
