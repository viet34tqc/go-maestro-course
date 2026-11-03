//go:build exercise

package main

import (
	"fmt"
	"net/http"
	"sync"
)

type Recorder struct {
	mu     sync.Mutex
	Counts map[string]int
}

func NewRecorder() *Recorder                                 { return &Recorder{Counts: map[string]int{}} }
func (r *Recorder) Observe(method string, status int) string { panic("exercise not implemented") }
func main()                                                  { r := NewRecorder(); fmt.Println(r.Observe("/devices/customer-secret", http.StatusOK)) }

var (
	_ = fmt.Sprint
	_ = http.StatusOK
	_ = sync.Mutex{}
)
