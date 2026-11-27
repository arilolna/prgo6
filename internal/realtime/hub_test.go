package realtime

import (
	"context"
	"testing"
	"time"
)

func TestBroadcastSkipsSender(t *testing.T) {
	hub := NewHub()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	a := &Client{send: make(chan []byte, 4)}
	b := &Client{send: make(chan []byte, 4)}
	hub.Register(a)
	hub.Register(b)
	hub.Broadcast(Message{From: a, Data: []byte("hi")})

	select {
	case got := <-b.send:
		if string(got) != "hi" {
			t.Fatalf("отримано %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("другий клієнт не отримав повідомлення")
	}

	select {
	case got := <-a.send:
		t.Fatalf("відправник отримав власне повідомлення: %q", got)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestUnregisterClosesChannel(t *testing.T) {
	hub := NewHub()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	c := &Client{send: make(chan []byte, 1)}
	hub.Register(c)
	hub.Unregister(c)

	select {
	case _, ok := <-c.send:
		if ok {
			t.Fatal("канал send мав бути закритий")
		}
	case <-time.After(time.Second):
		t.Fatal("канал send не закрито")
	}
}
