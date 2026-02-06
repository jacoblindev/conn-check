# Product Requirements Document: Connection Checker

## 1. Overview
The Connection Checker is a lightweight utility designed to diagnose connection issues with remote servers. It supports multiple protocols including FTP, SFTP, SSH, HTTP/S, and raw TCP. The tool is designed to be versatile, running both as a local Command Line Interface (CLI) tool on macOS and as a serverless function on AWS Lambda (Linux ARM64).

## 2. Objectives
- Provide a quick and reliable way to verify connectivity to remote servers.
- Support common file transfer, remote access, and web protocols.
- Verify permissions (Read/Write) for file transfer protocols.
- Enable usage in different environments: local debugging (macOS) and cloud-based monitoring (AWS Lambda ARM64).

## 3. Supported Protocols
- **FTP**: File Transfer Protocol
- **SFTP**: SSH File Transfer Protocol
- **SSH**: Secure Shell (Login check)
- **HTTP/HTTPS**: Web endpoint connectivity and status codes
- **TCP**: Generic TCP port connectivity

## 4. Functional Requirements

### 4.1. Input Parameters
The tool should accept the following inputs (via flags for CLI or JSON payload for Lambda):
- **Protocol**: (Required) `ftp`, `sftp`, `ssh`, `http`, `https`, or `tcp`.
- **Host**: (Required) The hostname or IP address of the remote server (or URL for HTTP).
- **Port**: (Optional) The port number. Defaults applied based on protocol.
- **Username**: (Optional) User for authentication (FTP/SFTP/SSH).
- **Password**: (Optional) Password for authentication.
- **Private Key**: (Optional) Path to private key file (CLI) or key content (Lambda) for SSH/SFTP.
- **Timeout**: (Optional) Connection timeout in seconds.
- **Check Permissions**: (Optional, Boolean) If true, attempts to list, write, and delete a test file for FTP/SFTP.
- **Path**: (Optional) Specific path to check permissions on or HTTP path.

### 4.2. Output
The tool should return:
- **Status**: Success or Failure.
- **Message**: A descriptive message indicating the result.
- **Latency**: Time taken to establish connection.
- **Permission Details**: (If applicable) Read/Write status (e.g., "Read: OK, Write: Failed").
- **Error Details**: Specific error messages (e.g., "Connection timed out", "Authentication failed", "Permission denied").

### 4.3. Execution Modes

#### 4.3.1. Local CLI
- **Target OS**: macOS.
- Run as a standalone binary.
- Accept arguments via command-line flags.
- Example: `./conn-check --protocol sftp --host example.com --user myuser --check-permissions`

#### 4.3.2. AWS Lambda
- **Target OS**: Linux (ARM64).
- Run as a Go Lambda function.
- Accept input via JSON event.
- Return result as JSON response.

## 5. Non-Functional Requirements
- **Performance**: Checks should be fast and respect the timeout.
- **Security**: Sensitive information (passwords, keys) must be handled securely.
- **Build Targets**:
    - Local: macOS (Darwin)
    - Cloud: Linux ARM64 (AWS Lambda)

## 6. Technical Stack
- **Language**: Go (Golang)
- **Libraries**:
    - `golang.org/x/crypto/ssh` for SSH and SFTP.
    - `github.com/pkg/sftp` for SFTP support.
    - `github.com/jlaffaye/ftp` for FTP.
    - Standard `net/http` and `net` packages.
    - `github.com/aws/aws-lambda-go` for Lambda integration.
