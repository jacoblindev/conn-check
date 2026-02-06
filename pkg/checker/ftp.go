package checker

import (
	"context"
	"fmt"
	"path/filepath"
	"sftp-check/pkg/models"
	"strings"
	"time"

	"github.com/jlaffaye/ftp"
)

type FtpChecker struct{}

func (c *FtpChecker) Check(ctx context.Context, input models.Input) (*models.Output, error) {
	start := time.Now()
	timeout := time.Duration(input.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	port := input.Port
	if port == 0 {
		port = 21
	}
	address := fmt.Sprintf("%s:%d", input.Host, port)

	conn, err := ftp.Dial(address, ftp.DialWithTimeout(timeout))
	if err != nil {
		return &models.Output{
			Status:       "Failure",
			Message:      fmt.Sprintf("Failed to connect to FTP server %s", address),
			LatencyMs:    time.Since(start).Milliseconds(),
			ErrorDetails: err.Error(),
		}, nil
	}
	defer conn.Quit()

	if input.Username != "" {
		err = conn.Login(input.Username, input.Password)
		if err != nil {
			return &models.Output{
				Status:       "Failure",
				Message:      "Failed to login to FTP server",
				LatencyMs:    time.Since(start).Milliseconds(),
				ErrorDetails: err.Error(),
			}, nil
		}
	}

	latency := time.Since(start).Milliseconds()
	output := &models.Output{
		Status:    "Success",
		Message:   fmt.Sprintf("Successfully connected to FTP on %s", address),
		LatencyMs: latency,
	}

	// Check Permissions if requested
	if input.CheckPermissions {
		permMsg := ""
		checkPath := input.Path
		if checkPath == "" {
			checkPath = "."
		}

		// Check Read (List)
		_, err := conn.List(checkPath)
		if err != nil {
			permMsg += fmt.Sprintf("Read: Failed (%v); ", err)
		} else {
			permMsg += "Read: OK; "
		}

		// Check Write (Stor & Delete)
		testFileName := fmt.Sprintf("ftp-check-%d.txt", time.Now().Unix())
		testFilePath := filepath.Join(checkPath, testFileName)
		// filepath.Join might use backslashes on Windows, but FTP usually expects forward slashes.
		// A simple replace can help if running on Windows against Linux, though standard filepath.Join on *nix is fine.
		// For safety in this context (assuming *nix environment for Lambda/Mac), we can just use string concatenation if needed,
		// but let's stick to filepath and maybe normalize separators if we were being super strict.
		// For now, let's just use the filename if path is "."
		if checkPath == "." {
			testFilePath = testFileName
		} else {
			// Ensure forward slashes for FTP
			testFilePath = strings.TrimRight(checkPath, "/") + "/" + testFileName
		}

		data := strings.NewReader("test connection")
		err = conn.Stor(testFilePath, data)
		if err != nil {
			permMsg += fmt.Sprintf("Write: Failed (%v); ", err)
		} else {
			// Clean up
			err = conn.Delete(testFilePath)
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
