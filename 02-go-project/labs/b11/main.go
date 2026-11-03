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

func Probe(h *Health, kind string) int {
	if h == nil {
		return http.StatusServiceUnavailable
	}
	switch kind {
	case "live":
		return http.StatusOK
	case "startup":
		if h.Started.Load() {
			return http.StatusOK
		}
	case "ready":
		if h.Started.Load() && h.Ready.Load() && !h.Draining.Load() {
			return http.StatusOK
		}
	default:
		return http.StatusNotFound
	}
	return http.StatusServiceUnavailable
}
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
