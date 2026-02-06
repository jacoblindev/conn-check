package checker

import (
	"context"
	"fmt"
	"net"
	"sftp-check/pkg/models"
	"time"
)

type TcpChecker struct{}

func (c *TcpChecker) Check(ctx context.Context, input models.Input) (*models.Output, error) {
	start := time.Now()
	address := fmt.Sprintf("%s:%d", input.Host, input.Port)
	timeout := time.Duration(input.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	conn, err := net.DialTimeout("tcp", address, timeout)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return &models.Output{
			Status:       "Failure",
			Message:      fmt.Sprintf("Failed to connect to %s", address),
			LatencyMs:    latency,
			ErrorDetails: err.Error(),
		}, nil
	}
	defer conn.Close()

	return &models.Output{
		Status:    "Success",
		Message:   fmt.Sprintf("Successfully connected to %s", address),
		LatencyMs: latency,
	}, nil
}
