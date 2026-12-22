package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func TestServe_FinishesRequestsInFlightOnShutdown(t *testing.T) {
	ctx, shutdown := context.WithCancel(t.Context())
	defer shutdown()

	server := &http.Server{Addr: freeAddress(t), Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		shutdown()
		time.Sleep(100 * time.Millisecond)
		io.WriteString(w, "done")
	})}
	served := make(chan error, 1)
	go func() { served <- serve(ctx, server) }()

	var response *http.Response
	var err error
	for range 100 {
		if response, err = http.Get("http://" + server.Addr); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if body, err := io.ReadAll(response.Body); err != nil || string(body) != "done" {
		t.Errorf("request in flight = (%q, %v), want it to finish", body, err)
	}
	if err := <-served; err != nil {
		t.Errorf("serve() = %v, want nil after shutdown", err)
	}
}

func TestServe_ReportsAddressInUse(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	if err := serve(t.Context(), &http.Server{Addr: listener.Addr().String()}); err == nil {
		t.Error("serve() on a busy address = nil, want an error")
	}
}
