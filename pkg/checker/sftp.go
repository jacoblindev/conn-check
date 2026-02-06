package checker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sftp-check/pkg/models"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

type SftpChecker struct{}

func (c *SftpChecker) Check(ctx context.Context, input models.Input) (*models.Output, error) {
	start := time.Now()
	timeout := time.Duration(input.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	// 1. Setup SSH Connection
	config := &ssh.ClientConfig{
		User:            input.Username,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         timeout,
	}

	if input.Password != "" {
		config.Auth = []ssh.AuthMethod{ssh.Password(input.Password)}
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
				ErrorDetails: err.Error(),
			}, nil
		}
		config.Auth = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	} else {
		return &models.Output{
			Status:       "Failure",
			Message:      "No authentication method provided",
			ErrorDetails: "Password or PrivateKey is required",
		}, nil
	}

	port := input.Port
	if port == 0 {
		port = 22
	}
	address := fmt.Sprintf("%s:%d", input.Host, port)

	sshClient, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return &models.Output{
			Status:       "Failure",
			Message:      fmt.Sprintf("Failed to SSH into %s", address),
			LatencyMs:    time.Since(start).Milliseconds(),
			ErrorDetails: err.Error(),
		}, nil
	}
	defer sshClient.Close()

	// 2. Setup SFTP Client
	sftpClient, err := sftp.NewClient(sshClient)
	if err != nil {
		return &models.Output{
			Status:       "Failure",
			Message:      "Failed to create SFTP client",
			LatencyMs:    time.Since(start).Milliseconds(),
			ErrorDetails: err.Error(),
		}, nil
	}
	defer sftpClient.Close()

	latency := time.Since(start).Milliseconds()
	output := &models.Output{
		Status:    "Success",
		Message:   fmt.Sprintf("Successfully connected to SFTP on %s", address),
		LatencyMs: latency,
	}

	// 3. Check Permissions if requested
	if input.CheckPermissions {
		permMsg := ""

		// Check Read (List Directory)
		checkPath := input.Path
		if checkPath == "" {
			checkPath = "."
		}

		_, err := sftpClient.ReadDir(checkPath)
		if err != nil {
			permMsg += fmt.Sprintf("Read: Failed (%v); ", err)
		} else {
			permMsg += "Read: OK; "
		}

		// Check Write (Create & Delete File)
		testFile := filepath.Join(checkPath, fmt.Sprintf("sftp-check-%d.txt", time.Now().Unix()))
		f, err := sftpClient.Create(testFile)
		if err != nil {
			permMsg += fmt.Sprintf("Write: Failed (%v); ", err)
		} else {
			f.Close()
			// Clean up
			err = sftpClient.Remove(testFile)
			if err != nil {
				permMsg += fmt.Sprintf("Write: OK (Delete Failed: %v); ", err)
			} else {
				permMsg += "Write: OK; "
			}
		}
		output.Permissions = permMsg
	}

	return output, nil
}
