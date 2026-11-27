package metrics

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// StreamHandler віддає потік Server-Sent Events: один знімок метрик щоінтервалу.
// Перший знімок надсилається одразу, без очікування першого тіку.
func StreamHandler(interval time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		h := w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache")
		h.Set("Connection", "keep-alive")
		h.Set("X-Accel-Buffering", "no") // не буферизувати потік у проксі
		h.Set("Access-Control-Allow-Origin", "*")

		// send повертає false, якщо записати в з'єднання не вдалося.
		send := func() bool {
			payload, err := json.Marshal(Collect())
			if err != nil {
				return true
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
				return false
			}
			flusher.Flush()
			return true
		}

		if !send() {
			return
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop() // звільняємо таймер при виході

		for {
			select {
			case <-r.Context().Done():
				log.Printf("SSE: клієнт %s відключився, потік зупинено", r.RemoteAddr)
				return
			case <-ticker.C:
				if !send() {
					return
				}
			}
		}
	}
}
