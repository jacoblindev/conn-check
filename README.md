# Connection Checker (Go)

A versatile connectivity and permission testing tool written in Go. It supports **dual-mode execution** (Local CLI & AWS Lambda) to verify connections to remote servers using various protocols (TCP, HTTP/S, SSH, FTP, SFTP) and check file permissions.

## 🚀 Features

*   **Multi-Protocol Support**: TCP, HTTP, HTTPS, SSH, FTP, SFTP.
*   **Permission Checks**: Verifies Read/Write/Delete permissions for FTP and SFTP.
*   **Strict SSH Check**: Verifies not just authentication, but also **Shell access** (executing commands).
*   **Dual Mode**:
    *   **Local CLI**: Run directly on your machine (macOS/Linux/Windows).
    *   **AWS Lambda**: Deploy as a serverless function (Linux ARM64).
*   **Detailed Output**: Provides status, latency, and specific error messages.

---

## 🛠️ Local CLI Usage

### Build

Use the provided `Makefile` to build the binary for macOS (ARM64):

```bash
make build-cli
```

This creates the executable at `bin/conn-check`.

### Flags Reference

| Flag                  | Description                                                      | Required | Default          |
|:----------------------|:-----------------------------------------------------------------|:---------|:-----------------|
| `--protocol`          | Protocol to check (`tcp`, `http`, `https`, `ssh`, `ftp`, `sftp`) | Yes      | -                |
| `--host`              | Hostname or IP address                                           | Yes      | -                |
| `--port`              | Port number                                                      | No       | Protocol default |
| `--user`              | Username (SSH/FTP/SFTP)                                          | No       | -                |
| `--pass`              | Password (SSH/FTP/SFTP)                                          | No       | -                |
| `--key`               | Path to private key file (SSH/SFTP)                              | No       | -                |
| `--timeout`           | Connection timeout in seconds                                    | No       | 10               |
| `--check-permissions` | Check Read/Write permissions (FTP/SFTP)                          | No       | false            |
| `--path`              | Path for HTTP request or File check                              | No       | -                |
| `--json`              | Output result as JSON                                            | No       | false            |

---

## 📖 Usage Examples

### 1. TCP (Basic Port Check)
Check if a specific port is open (e.g., checking if a database port is reachable).

```bash
./bin/conn-check --protocol tcp --host google.com --port 80
```

### 2. HTTP / HTTPS (Web Endpoint)
Check if a website is up and returning 2xx/3xx status codes.

```bash
# HTTP
./bin/conn-check --protocol http --host example.com

# HTTPS with specific path
./bin/conn-check --protocol https --host httpbin.org --path /get
```

### 3. SSH (Shell Access)
Check if you can authenticate **AND** execute commands via SSH.
> **Note**: If the user is restricted to SFTP-only (no shell), this check will **fail**. Use the `sftp` protocol for those cases.

```bash
# Using Password
./bin/conn-check --protocol ssh --host 192.168.1.100 --user myuser --pass mypassword

# Using Private Key
./bin/conn-check --protocol ssh --host 192.168.1.100 --user myuser --key ~/.ssh/id_rsa
```

### 4. FTP (File Transfer)
Check connection and verify Read/Write permissions (List, Upload, Delete).

```bash
./bin/conn-check --protocol ftp \
  --host ftp.example.com \
  --user myuser \
  --pass mypassword \
  --check-permissions
```

### 5. SFTP (Secure File Transfer)
Check connection over SSH and verify Read/Write permissions.
> **Note**: This works even if the user does not have Shell access (SFTP-only accounts).

```bash
./bin/conn-check --protocol sftp \
  --host sftp.example.com \
  --user myuser \
  --pass mypassword \
  --check-permissions
```

### 6. JSON Output
Add `--json` to any command to get the output in JSON format (useful for parsing scripts).

```bash
./bin/conn-check --protocol https --host google.com --json
```

---

## ☁️ AWS Lambda Deployment

This project is optimized for **AWS Lambda (Amazon Linux 2023)** on **ARM64** architecture.

### 1. Build & Package

Run the following command to build the binary and create the deployment zip:

```bash
make build-lambda
```

This creates `bin/lambda/function.zip`.

### 2. AWS Console Setup

1.  **Create Function**:
    *   **Runtime**: `Amazon Linux 2023` (or `Provided.al2023`)
    *   **Architecture**: `arm64`
2.  **Upload Code**: Upload `bin/lambda/function.zip`.
3.  **Handler**: The handler name doesn't strictly matter for the `provided` runtime (it uses the `bootstrap` binary), but you can leave it as default.

### 3. Test Event (JSON)

Use the following JSON format to test the function:

```json
{
  "protocol": "sftp",
  "host": "sftp.example.com",
  "username": "myuser",
  "password": "mypassword",
  "check_permissions": true
}
```

### 4. Response Format

The Lambda function returns a JSON object:

```json
{
  "status": "Success",
  "message": "Successfully connected to SFTP on sftp.example.com:22",
  "latency_ms": 150,
  "permissions": "Read: OK; Write: OK; "
}
```

---

## 🧪 Development

### Project Structure

*   `cmd/cli`: CLI entry point.
*   `cmd/lambda`: AWS Lambda entry point.
*   `pkg/checker`: Protocol implementation logic.
*   `pkg/models`: Shared data structures.

### Running Tests

```bash
# Run Unit Tests
make test

# Run Integration Tests (requires Docker)
make up
make test-local
make down
```
