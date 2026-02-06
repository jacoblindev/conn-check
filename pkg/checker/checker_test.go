package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sftp-check/pkg/models"
	"testing"
)

func TestHttpChecker_Success(t *testing.T) {
	// Start a local test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Parse the URL to get host and port (ignoring protocol part for simplicity in this specific test setup if needed,
	// but our checker takes host and port separately or constructs URL.
	// Actually, our checker constructs URL from Host + Port.
	// httptest.NewServer gives "http://127.0.0.1:54321".

	// Let's parse it manually or just pass the full host string if our checker supports it?
	// Our checker logic: url := fmt.Sprintf("%s://%s", protocol, input.Host)
	// So we need to strip "http://" from server.URL

	host := server.URL[7:] // remove http://

	input := models.Input{
		Protocol:       models.ProtocolHTTP,
		Host:           host,
		TimeoutSeconds: 2,
	}

	chk := &HttpChecker{}
	result, err := chk.Check(context.Background(), input)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result.Status != "Success" {
		t.Errorf("Expected status Success, got %s", result.Status)
	}
}

func TestHttpChecker_Failure(t *testing.T) {
	// Point to a non-existent port
	input := models.Input{
		Protocol:       models.ProtocolHTTP,
		Host:           "localhost:54321", // Assuming this port is closed
		TimeoutSeconds: 1,
	}

	chk := &HttpChecker{}
	result, err := chk.Check(context.Background(), input)

	if err != nil {
		t.Fatalf("Expected no error (handled internally), got %v", err)
	}
	if result.Status != "Failure" {
		t.Errorf("Expected status Failure, got %s", result.Status)
	}
}
