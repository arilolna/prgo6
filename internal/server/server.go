// Package server збирає маршрути HTTP-сервера.
package server

import (
	"net/http"
	"time"

	"prgo6/internal/metrics"
	"prgo6/internal/realtime"
	"prgo6/web"
)

func New(hub *realtime.Hub) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/metrics/stream", metrics.StreamHandler(time.Second))
	mux.HandleFunc("GET /api/v1/ws", realtime.Handler(hub))
	mux.Handle("GET /", http.FileServerFS(web.Assets)) // демонстраційна сторінка
	return mux
}
