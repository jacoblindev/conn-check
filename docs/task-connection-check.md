# Task Plan: Connection Checker

## Phase 1: Project Setup & Core Structure

### 1.1 Initialize Go Module
- **Action**: Run `go mod init`.
- **Details**: Initialize the project as a Go module.
- **Reason**: Essential for dependency management in Go.

### 1.2 Create Project Structure
- **Action**: Create directories `cmd/cli`, `cmd/lambda`, `pkg/checker`, and `pkg/models`.
- **Details**:
    - `cmd/cli`: Entry point for the local command-line tool.
    - `cmd/lambda`: Entry point for the AWS Lambda function.
    - `pkg/checker`: Core logic for different protocols.
    - `pkg/models`: Shared structs for Inputs and Outputs.
- **Reason**: Ensures a clean separation of concerns and allows sharing core logic between CLI and Lambda targets.

### 1.3 Define Shared Interfaces
- **Action**: Create `Checker` interface and shared data structs.
- **Details**: Define a `Check(ctx context.Context, input Input) (*Output, error)` interface. Define `Input` (Host, Port, Auth) and `Output` (Status, Message, Latency) structs.
- **Reason**: Polymorphism allows the main program to handle different protocols uniformly.

## Phase 2: Protocol Implementations

### 2.1 TCP Checker
- **Action**: Implement `TcpChecker`.
- **Details**: Use `net.DialTimeout` to attempt a raw TCP connection.
- **Reason**: Provides a baseline connectivity check to ensure the port is open and reachable.

### 2.2 HTTP/HTTPS Checker
- **Action**: Implement `HttpChecker`.
- **Details**: Use `net/http` client. Check for 2xx/3xx status codes. Handle timeouts.
- **Reason**: Verifies that web endpoints are up and serving requests correctly.

### 2.3 SSH Checker
- **Action**: Implement `SshChecker`.
- **Details**: Use `golang.org/x/crypto/ssh`. Perform SSH handshake and authentication (password or key).
- **Reason**: Verifies SSH access, credentials, and server availability.

### 2.4 FTP Checker
- **Action**: Implement `FtpChecker`.
- **Details**:
    - Use `github.com/jlaffaye/ftp`.
    - Implement connection and login.
    - **Permission Check**: If requested, attempt to `List` files, `Stor` a dummy file, and `Delete` it.
- **Reason**: Verifies FTP service, credentials, and specific read/write permissions.

### 2.5 SFTP Checker
- **Action**: Implement `SftpChecker`.
- **Details**:
    - Use `github.com/pkg/sftp` over an SSH connection.
    - Implement connection and login.
    - **Permission Check**: If requested, attempt to `ReadDir`, `Create` a dummy file, and `Remove` it.
- **Reason**: Verifies SFTP service (which differs from plain SSH), credentials, and file manipulation permissions.

## Phase 3: CLI Development (macOS)

### 3.1 Implement CLI Entry Point
- **Action**: Create `cmd/cli/main.go`.
- **Details**: Use `flag` package to parse command-line arguments (protocol, host, port, user, pass, key, check-permissions).
- **Reason**: Provides the interface for users to interact with the tool locally.

### 3.2 Integrate Checkers
- **Action**: Wire up flags to the specific `Checker` implementation.
- **Details**: Use a switch statement on the protocol flag to instantiate the correct checker and run it.
- **Reason**: Connects user input to the business logic.

### 3.3 Format Output
- **Action**: Implement result printing.
- **Details**: Print formatted text (or JSON if a flag is set) to `stdout`. Include status, latency, and error details.
- **Reason**: Ensures the user receives clear, actionable feedback.

## Phase 4: AWS Lambda Integration (Linux ARM64)

### 4.1 Implement Lambda Entry Point
- **Action**: Create `cmd/lambda/main.go`.
- **Details**: Use `github.com/aws/aws-lambda-go/lambda`. Define a handler function that accepts a JSON event.
- **Reason**: Required entry point for the code to run in the AWS Lambda environment.

### 4.2 Map Events
- **Action**: Implement JSON mapping.
- **Details**: Unmarshal the Lambda JSON event into the `Input` struct. Call the appropriate `Checker`. Marshal the `Output` struct to JSON for the response.
- **Reason**: AWS Lambda communicates via JSON events; this bridges the gap to our Go structs.

## Phase 5: Build & Test

### 5.1 Create Makefile
- **Action**: Write a `Makefile`.
- **Details**:
    - `build-cli`: Compiles for macOS (`GOOS=darwin`).
    - `build-lambda`: Compiles for Linux ARM64 (`GOOS=linux GOARCH=arm64`).
- **Reason**: Automates the build process, ensuring the correct binaries are generated for each target environment.

### 5.2 Unit Tests
- **Action**: Write unit tests.
- **Details**: Create `_test.go` files for checkers. Mock network connections where feasible to test logic without real servers.
- **Reason**: Ensures code stability and helps catch regressions during development.

## Phase 6: Documentation

### 6.1 Update README
- **Action**: Write comprehensive documentation.
- **Details**: Include installation steps, CLI usage examples, and a guide for deploying the Lambda function (zipping the binary, handler settings).
- **Reason**: Helps users (and the future maintainer) understand how to use and deploy the tool.
