package metrics

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCollect(t *testing.T) {
	s := Collect()
	if s.Goroutines < 1 {
		t.Fatalf("очікувалась хоча б одна горутина, отримано %d", s.Goroutines)
	}
	if s.AllocMB <= 0 {
		t.Fatalf("очікувався додатний обсяг пам'яті, отримано %v", s.AllocMB)
	}
	if _, err := time.Parse(time.RFC3339, s.Time); err != nil {
		t.Fatalf("некоректний час: %v", err)
	}
}

func TestStreamSendsEvents(t *testing.T) {
	srv := httptest.NewServer(StreamHandler(10 * time.Millisecond))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q", ct)
	}

	count := 0
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() && count < 3 {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var s Snapshot
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &s); err != nil {
			t.Fatalf("некоректний JSON у події: %v", err)
		}
		count++
	}
	if count < 3 {
		t.Fatalf("отримано %d подій, очікувалось 3", count)
	}
}
