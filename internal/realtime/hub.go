// Package realtime реалізує WebSocket-чат на патерні Hub (broadcast).
package realtime

import (
	"context"
	"log"
)

// Message — повідомлення разом з відправником (йому воно не повертається).
type Message struct {
	From *Client
	Data []byte
}

// Hub — єдина горутина, що володіє списком клієнтів; уся взаємодія — через канали.
type Hub struct {
	clients    map[*Client]struct{}
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	done       chan struct{}
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]struct{}),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message),
		done:       make(chan struct{}),
	}
}

// Run обробляє події, доки не скасовано ctx. Запускається в окремій горутині.
func (h *Hub) Run(ctx context.Context) {
	defer func() {
		for c := range h.clients {
			close(c.send) // writePump надішле Close-кадр і завершиться
		}
		close(h.done)
	}()

	for {
		select {
		case <-ctx.Done():
			return

		case c := <-h.register:
			h.clients[c] = struct{}{}
			log.Printf("WS: клієнт підключився (усього: %d)", len(h.clients))

		case c := <-h.unregister:
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
				log.Printf("WS: клієнт відключився (усього: %d)", len(h.clients))
			}

		case m := <-h.broadcast:
			for c := range h.clients {
				if c == m.From {
					continue
				}
				select {
				case c.send <- m.Data:
				default:
					// клієнт не встигає читати — відключаємо, щоб не блокувати Hub
					delete(h.clients, c)
					close(c.send)
				}
			}
		}
	}
}

// Методи нижче не блокуються назавжди, якщо Hub уже зупинено.

func (h *Hub) Register(c *Client) {
	select {
	case h.register <- c:
	case <-h.done:
	}
}

func (h *Hub) Unregister(c *Client) {
	select {
	case h.unregister <- c:
	case <-h.done:
	}
}

func (h *Hub) Broadcast(m Message) {
	select {
	case h.broadcast <- m:
	case <-h.done:
	}
}
