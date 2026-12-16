package proxy

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestServer_StopWaitsForInFlightRequests(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer upstream.Close()
	s := NewServer(Config{Port: "18082", APIURL: upstream.URL, Username: "user", Password: "pass", BearerToken: "token"}, log.New(io.Discard, "", 0))
	go func() { _ = s.Start(context.Background()) }()
	time.Sleep(100 * time.Millisecond)

	status := make(chan int, 1)
	go func() {
		req, _ := http.NewRequest("GET", "http://localhost:18082/api/servers", nil)
		req.SetBasicAuth("user", "pass")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Errorf("Request failed: %v", err)
			status <- 0
			return
		}
		resp.Body.Close()
		status <- resp.StatusCode
	}()
	time.Sleep(100 * time.Millisecond)

	if err := s.Stop(); err != nil {
		t.Errorf("Server.Stop() error = %v", err)
	}

	// The margin only covers the client reading the response
	select {
	case got := <-status:
		if got != http.StatusOK {
			t.Errorf("status = %d, want 200", got)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Stop() returned before the in-flight request completed")
	}
}
