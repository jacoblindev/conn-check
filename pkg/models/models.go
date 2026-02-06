package models

type Protocol string

const (
	ProtocolTCP   Protocol = "tcp"
	ProtocolHTTP  Protocol = "http"
	ProtocolHTTPS Protocol = "https"
	ProtocolSSH   Protocol = "ssh"
	ProtocolFTP   Protocol = "ftp"
	ProtocolSFTP  Protocol = "sftp"
)

type Input struct {
	Protocol         Protocol `json:"protocol"`
	Host             string   `json:"host"`
	Port             int      `json:"port"`
	Username         string   `json:"username,omitempty"`
	Password         string   `json:"password,omitempty"`
	PrivateKey       string   `json:"private_key,omitempty"` // Path (CLI) or Content (Lambda)
	TimeoutSeconds   int      `json:"timeout_seconds"`
	CheckPermissions bool     `json:"check_permissions"`
	Path             string   `json:"path,omitempty"` // For HTTP path or File path
}

type Output struct {
	Status       string `json:"status"` // "Success" or "Failure"
	Message      string `json:"message"`
	LatencyMs    int64  `json:"latency_ms"`
	ErrorDetails string `json:"error_details,omitempty"`
	Permissions  string `json:"permissions,omitempty"`
}
