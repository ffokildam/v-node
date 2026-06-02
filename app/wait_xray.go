package app

import (
	"context"
	"net"
	"time"
)

func waitForXray(
	ctx context.Context,
) error {

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:

			conn, err := net.DialTimeout(
				"tcp",
				"127.0.0.1:10085",
				time.Second,
			)

			if err == nil {
				_ = conn.Close()
				return nil
			}
		}
	}
}
