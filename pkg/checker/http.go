package checker

import (
	"context"
	"fmt"
	"net/http"
	"sftp-check/pkg/models"
	"time"
)

type HttpChecker struct{}

func (c *HttpChecker) Check(ctx context.Context, input models.Input) (*models.Output, error) {
	start := time.Now()
	timeout := time.Duration(input.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	client := &http.Client{
		Timeout: timeout,
	}

	protocol := "http"
	if input.Protocol == models.ProtocolHTTPS {
		protocol = "https"
	}

	url := fmt.Sprintf("%s://%s", protocol, input.Host)
	if input.Port != 0 && input.Port != 80 && input.Port != 443 {
		url = fmt.Sprintf("%s:%d", url, input.Port)
	}
	if input.Path != "" {
		url = fmt.Sprintf("%s/%s", url, input.Path)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return &models.Output{
			Status:       "Failure",
			Message:      "Failed to create request",
			LatencyMs:    0,
			ErrorDetails: err.Error(),
		}, nil
	}

	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return &models.Output{
			Status:       "Failure",
			Message:      fmt.Sprintf("Failed to connect to %s", url),
			LatencyMs:    latency,
			ErrorDetails: err.Error(),
		}, nil
	}
	defer resp.Body.Close()

	status := "Success"
	message := fmt.Sprintf("Successfully connected to %s (Status: %s)", url, resp.Status)
	if resp.StatusCode >= 400 {
		status = "Failure"
		message = fmt.Sprintf("Received error status from %s (Status: %s)", url, resp.Status)
	}

	return &models.Output{
		Status:    status,
		Message:   message,
		LatencyMs: latency,
	}, nil
}
