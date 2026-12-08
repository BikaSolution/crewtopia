package main

import (
	"context"
	"net"
	"net/http"
	"time"
)

// healthcheck backs the container's HEALTHCHECK: the runtime image is
// distroless (no shell, no curl), so the binary probes itself. It returns a
// process exit code: 0 if GET /healthz on the loopback interface answers 200,
// 1 otherwise. listenAddr is the server's listen address, e.g. ":8080"; only
// its port is used.
func healthcheck(listenAddr string) int {
	_, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return 1
	}

	client := http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+net.JoinHostPort("127.0.0.1", port)+"/healthz", nil)
	if err != nil {
		return 1
	}
	resp, err := client.Do(req)
	if err != nil {
		return 1
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
