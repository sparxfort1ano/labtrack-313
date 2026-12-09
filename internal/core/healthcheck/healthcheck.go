package healthcheck

import (
	"fmt"
	"net"
	"net/http"
	"time"
)

const Path = "/health"

func Handler(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprint(w, "ok")
}

// Probe requests the local /health endpoint. Used by the `-healthcheck` flag,
// because the distroless image has no wget/curl.
func Probe(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("parse addr %q: %w", addr, err)
	}

	client := http.Client{
		Timeout: 2 * time.Second,
	}
	resp, err := client.Get("http://" + net.JoinHostPort("127.0.0.1", port) + Path)
	if err != nil {
		return fmt.Errorf("probe: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return nil
}
