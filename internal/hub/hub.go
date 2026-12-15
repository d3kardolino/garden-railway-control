// Package hub broadcasts JSON messages to every connected browser. It knows
// nothing about the domain.
package hub

import "sync"

// Hub is a fan-out of messages to subscribers.
type Hub struct {
	mu      sync.RWMutex
	clients map[int]chan any
	nextID  int
}

// New creates an empty hub.
func New() *Hub { return &Hub{clients: map[int]chan any{}} }

// Subscribe registers a client and returns its channel plus a cleanup func.
func (h *Hub) Subscribe() (<-chan any, func()) {
	ch := make(chan any, 256)
	h.mu.Lock()
	id := h.nextID
	h.nextID++
	h.clients[id] = ch
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		if c, ok := h.clients[id]; ok {
			delete(h.clients, id)
			close(c)
		}
		h.mu.Unlock()
	}
}

// Broadcast sends a message to everyone. A client that cannot keep up drops
// the message rather than stalling the bus.
func (h *Hub) Broadcast(msg any) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}

// Count reports how many clients are connected.
func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
