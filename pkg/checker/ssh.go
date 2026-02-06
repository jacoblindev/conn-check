package checker

import (
	"context"
	"fmt"
	"os"
	"sftp-check/pkg/models"
	"time"

	"golang.org/x/crypto/ssh"
)

type SshChecker struct{}

func (c *SshChecker) Check(ctx context.Context, input models.Input) (*models.Output, error) {
	start := time.Now()
	timeout := time.Duration(input.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	config := &ssh.ClientConfig{
		User:            input.Username,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         timeout,
	}

	if input.Password != "" {
		config.Auth = []ssh.AuthMethod{
			ssh.Password(input.Password),
		}
	} else if input.PrivateKey != "" {
		keyBytes, err := os.ReadFile(input.PrivateKey)
		if err != nil {
			keyBytes = []byte(input.PrivateKey)
		}
		signer, err := ssh.ParsePrivateKey(keyBytes)
		if err != nil {
			return &models.Output{
				Status:       "Failure",
				Message:      "Failed to parse private key",
				LatencyMs:    0,
				ErrorDetails: err.Error(),
			}, nil
		}
		config.Auth = []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		}
	} else {
		return &models.Output{
			Status:       "Failure",
			Message:      "No authentication method provided",
			LatencyMs:    0,
			ErrorDetails: "Password or PrivateKey is required",
		}, nil
	}

	port := input.Port
	if port == 0 {
		port = 22
	}
	address := fmt.Sprintf("%s:%d", input.Host, port)

	// 1. Dial (Connect & Auth)
	client, err := ssh.Dial("tcp", address, config)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return &models.Output{
			Status:       "Failure",
			Message:      fmt.Sprintf("Failed to SSH into %s", address),
			LatencyMs:    latency,
			ErrorDetails: err.Error(),
		}, nil
	}
	defer client.Close()

	// 2. Open a session
	session, err := client.NewSession()
	if err != nil {
		return &models.Output{
			Status:       "Failure",
			Message:      "Authenticated, but failed to open session",
			LatencyMs:    latency,
			ErrorDetails: err.Error(),
		}, nil
	}
	defer session.Close()

	// 3. Try to run a command (The real test for Shell access)
	// The 'true' command exists on all POSIX systems, does nothing, and exits with 0.
	err = session.Run("true")
	if err != nil {
		// This is where SFTP-only servers will fail
		return &models.Output{
			Status:       "Failure",
			Message:      "Authenticated, but failed to execute command (Shell access denied)",
			LatencyMs:    latency,
			ErrorDetails: err.Error(),
		}, nil
	}

	return &models.Output{
		Status:    "Success",
		Message:   fmt.Sprintf("Successfully authenticated and executed command on %s", address),
		LatencyMs: latency,
	}, nil
}
