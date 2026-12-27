package app

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Healthcheck returns an error unless the server listening on listenAddr reports to be healthy.
func Healthcheck(listenAddr string) error {
	const timeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+listenAddr+"/healthz", http.NoBody)
	if err != nil {
		return err
	}
	// Never use a proxy from the environment to reach the local server.
	client := &http.Client{Transport: &http.Transport{}}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", res.Status)
	}
	return nil
}
