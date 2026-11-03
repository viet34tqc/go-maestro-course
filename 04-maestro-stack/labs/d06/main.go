package main

import (
	"fmt"
	"sync"
)

type Hub struct {
	mu      sync.Mutex
	clients map[string]chan string
}

func NewHub() *Hub { return &Hub{clients: map[string]chan string{}} }
func (h *Hub) Join(id string, capacity int) <-chan string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if old, ok := h.clients[id]; ok {
		close(old)
	}
	ch := make(chan string, capacity)
	h.clients[id] = ch
	return ch
}
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, ch := range h.clients {
		close(ch)
		delete(h.clients, id)
	}
}
func (h *Hub) Publish(message string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	dropped := 0
	for id, ch := range h.clients {
		select {
		case ch <- message:
		default:
			close(ch)
			delete(h.clients, id)
			dropped++
		}
	}
	return dropped
}
func main() {
	h := NewHub()
	defer h.Close()
	h.Join("slow", 1)
	fmt.Println(h.Publish("one"), h.Publish("two"))
}
