# prgo6 — Практична робота № 6: SSE та WebSocket у Go

**Виконала:** Гільманова Орина Артемівна, КН-43

Сервер реального часу: потік системних метрик через Server-Sent Events (SSE) та WebSocket-чат на патерні Hub (broadcast). Бібліотека WebSocket — `gorilla/websocket`.

## Можливості
- **SSE** `GET /api/v1/metrics/stream`: щосекунди подія `data: {"time","goroutines","alloc_mb"}`; перша подія надходить одразу; потік завершується, коли клієнт відключився (`r.Context().Done()`), таймер зупиняється через `defer ticker.Stop()`.
- **WebSocket** `GET /api/v1/ws`: Hub із каналами `register`, `unregister`, `broadcast` та оператором `select`; кожен клієнт має горутини `readPump` і `writePump` та буферизований канал `send` (256).
- Повідомлення розсилається **усім, крім відправника**. Повільний клієнт, у якого переповнився буфер, відключається, щоб не блокувати Hub.
- Ping/pong, ліміт розміру повідомлення (4 КБ) і таймаути запису.
- Демонстраційна сторінка `http://localhost:8080/` (метрики в реальному часі й чат між вкладками браузера).
- Коректна зупинка за `Ctrl+C`: SSE-потоки та WebSocket-з'єднання закриваються.

## Структура
```
prgo6
├── cmd/server/main.go            запуск, graceful shutdown
├── internal/
│   ├── metrics/                  збір метрик (collector.go), SSE-обробник (stream.go), тести
│   ├── realtime/                 hub.go, client.go, handler.go (апгрейд), тести Hub
│   └── server/server.go          маршрути
├── web/                          вбудована сторінка index.html
├── go.mod
└── go.sum
```

## Запуск
```bash
go mod tidy
go run ./cmd/server          # інша адреса: -addr :9090 або змінна ADDR
go test ./...
```

## Перевірка
**SSE** (потік щосекунди; зупинка — `Ctrl+C`):
```bash
curl -N http://localhost:8080/api/v1/metrics/stream
```
У PowerShell: `curl.exe -N http://localhost:8080/api/v1/metrics/stream`

Приклад події:
```text
data: {"time":"2026-11-19T21:48:10+02:00","goroutines":5,"alloc_mb":0.28}
```

**WebSocket / broadcast** — у двох терміналах:
```bash
npx wscat -c ws://localhost:8080/api/v1/ws
```
Повідомлення, введене в першому терміналі, з'явиться в другому. Те саме можна перевірити у двох вкладках браузера на `http://localhost:8080/`.

## SSE і WebSocket
| Характеристика | SSE | WebSocket |
|---|---|---|
| Напрямок | сервер → клієнт | в обидва боки |
| Протокол | звичайний HTTP | апгрейд до WebSocket |
| Дані | текст (`text/event-stream`) | текст і бінарні дані |
| Автоперепідключення | вбудоване в `EventSource` | потрібно реалізовувати вручну |
| Типове застосування | метрики, сповіщення, стрічки | чати, ігри, інтерактивні системи |
