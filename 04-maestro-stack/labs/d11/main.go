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

func NewRecorder() *Recorder { return &Recorder{Counts: map[string]int{}} }
func (r *Recorder) Observe(method string, status int) string {
	route := "other"
	switch method {
	case "/stack.v1.DeviceService/GetDevice":
		route = "get_device"
	case "/stack.v1.DeviceService/CreateAction":
		route = "create_action"
	}
	class := "5xx"
	if status >= 100 && status < 600 {
		class = fmt.Sprintf("%dxx", status/100)
	}
	key := route + ":" + class
	r.mu.Lock()
	r.Counts[key]++
	r.mu.Unlock()
	return key
}
func main() { r := NewRecorder(); fmt.Println(r.Observe("/devices/customer-secret", http.StatusOK)) }
