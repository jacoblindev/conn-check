package main

import (
	"context"
	"fmt"
	"sftp-check/pkg/checker"
	"sftp-check/pkg/models"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
)

func handleRequest(ctx context.Context, input models.Input) (models.Output, error) {
	// Validation
	if input.Host == "" {
		return models.Output{
			Status:       "Failure",
			Message:      "Validation Error",
			ErrorDetails: "Host is required",
		}, nil
	}
	if input.Protocol == "" {
		return models.Output{
			Status:       "Failure",
			Message:      "Validation Error",
			ErrorDetails: "Protocol is required",
		}, nil
	}

	// Select Checker
	var chk checker.Checker
	switch models.Protocol(strings.ToLower(string(input.Protocol))) {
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
		return models.Output{
			Status:       "Failure",
			Message:      "Validation Error",
			ErrorDetails: fmt.Sprintf("Unsupported protocol '%s'", input.Protocol),
		}, nil
	}

	// Run Check
	result, err := chk.Check(ctx, input)
	if err != nil {
		return models.Output{
			Status:       "Failure",
			Message:      "Internal Error",
			ErrorDetails: err.Error(),
		}, nil
	}

	return *result, nil
}

func main() {
	lambda.Start(handleRequest)
}
