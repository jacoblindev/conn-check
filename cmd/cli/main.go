package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sftp-check/pkg/checker"
	"sftp-check/pkg/models"
	"strings"
)

func main() {
	// Define flags
	protocolStr := flag.String("protocol", "", "Protocol to check (tcp, http, https, ssh, ftp, sftp)")
	host := flag.String("host", "", "Host or IP address (required)")
	port := flag.Int("port", 0, "Port number (optional, defaults based on protocol)")
	username := flag.String("user", "", "Username for authentication")
	password := flag.String("pass", "", "Password for authentication")
	privateKey := flag.String("key", "", "Path to private key file")
	timeout := flag.Int("timeout", 10, "Connection timeout in seconds")
	checkPerms := flag.Bool("check-permissions", false, "Check read/write permissions (FTP/SFTP)")
	path := flag.String("path", "", "Path for HTTP request or File check")
	jsonOutput := flag.Bool("json", false, "Output result as JSON")

	flag.Parse()

	// Validation
	if *host == "" {
		fmt.Fprintln(os.Stderr, "Error: --host is required")
		flag.Usage()
		os.Exit(1)
	}

	if *protocolStr == "" {
		fmt.Fprintln(os.Stderr, "Error: --protocol is required")
		flag.Usage()
		os.Exit(1)
	}

	input := models.Input{
		Protocol:         models.Protocol(strings.ToLower(*protocolStr)),
		Host:             *host,
		Port:             *port,
		Username:         *username,
		Password:         *password,
		PrivateKey:       *privateKey,
		TimeoutSeconds:   *timeout,
		CheckPermissions: *checkPerms,
		Path:             *path,
	}

	// Select Checker
	var chk checker.Checker
	switch input.Protocol {
	case models.ProtocolTCP:
		chk = &checker.TcpChecker{}
	case models.ProtocolHTTP, models.ProtocolHTTPS:
		chk = &checker.HttpChecker{}
	case models.ProtocolSSH:
		chk = &checker.SshChecker{}
	case models.ProtocolFTP:
		chk = &checker.FtpChecker{}
	case models.ProtocolSFTP:
		chk = &checker.SftpChecker{}
	default:
		fmt.Fprintf(os.Stderr, "Error: Unsupported protocol '%s'\n", input.Protocol)
		os.Exit(1)
	}

	// Run Check
	ctx := context.Background()
	result, err := chk.Check(ctx, input)
	if err != nil {
		// This case should ideally be handled inside Check returning a Failure status,
		// but if a checker returns a raw error, handle it here.
		result = &models.Output{
			Status:       "Failure",
			Message:      "Internal Error",
			ErrorDetails: err.Error(),
		}
	}

	// Output
	if *jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result); err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
			os.Exit(1)
		}
	} else {
		printTextOutput(result)
	}

	if result.Status == "Failure" {
		os.Exit(1)
	}
}

func printTextOutput(out *models.Output) {
	fmt.Printf("Status:      %s\n", out.Status)
	fmt.Printf("Message:     %s\n", out.Message)
	fmt.Printf("Latency:     %d ms\n", out.LatencyMs)
	if out.Permissions != "" {
		fmt.Printf("Permissions: %s\n", out.Permissions)
	}
	if out.ErrorDetails != "" {
		fmt.Printf("Error:       %s\n", out.ErrorDetails)
	}
}
