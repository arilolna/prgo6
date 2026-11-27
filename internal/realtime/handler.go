package realtime

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Дозволяємо підключення з будь-якого походження (вимога лабораторної).
	// У production тут перевіряють список дозволених Origin.
	CheckOrigin: func(*http.Request) bool { return true },
}

// Handler апгрейдить HTTP-з'єднання до WebSocket і реєструє клієнта в Hub.
func Handler(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WS: помилка апгрейду: %v", err)
			return
		}
		c := &Client{hub: hub, conn: conn, send: make(chan []byte, sendBuffer)}
		hub.Register(c)
		go c.writePump()
		go c.readPump()
	}
}
