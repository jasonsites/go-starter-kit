package runtime

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestShutdown(t *testing.T) {
	for _, force := range []bool{false, true} {
		name := "drain"
		if force {
			name = "deadline"
		}
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			t.Cleanup(func() { slog.SetDefault(previous) })
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			started, release := make(chan struct{}), make(chan struct{})
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				close(started)
				select {
				case <-release:
					w.WriteHeader(204)
				case <-r.Context().Done():
				}
			})
			done := make(chan error, 1)
			grace := 2 * time.Second
			if force {
				grace = 50 * time.Millisecond
			}
			go func() { done <- serve(ctx, l, handler, grace) }()
			response := make(chan int, 1)
			go func() {
				client := http.Client{Timeout: 4 * time.Second}
				res, err := client.Get("http://" + l.Addr().String())
				if err != nil {
					response <- 0
					return
				}
				res.Body.Close()
				response <- res.StatusCode
			}()
			select {
			case <-started:
			case <-ctx.Done():
				t.Fatal("Handler did not start")
			}
			cancel()
			if !force {
				close(release)
			}
			err = <-done
			status := <-response
			if force && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("Expected deadline, got %v", err)
			}
			if !force && (err != nil || status != 204) {
				t.Fatalf("Shutdown: %v; status %d", err, status)
			}
			if !strings.Contains(logs.String(), "Graceful shutdown started") ||
				strings.Contains(logs.String(), "HTTP server drained") == force ||
				strings.Contains(logs.String(), "forcing HTTP connections closed") != force {
				t.Fatalf("Unexpected shutdown logs: %s", logs.String())
			}
		})
	}
}

func TestListenerFailure(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
	if err := serve(t.Context(), l, http.NotFoundHandler(), time.Second); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("Unexpected serve error: %v", err)
	}
}
