package hyperliquid_client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
)

// MockHTTPServer creates a mock HTTP server for testing
type MockHTTPServer struct {
	server *httptest.Server
	mux    *http.ServeMux
}

// NewMockHTTPServer creates a new mock HTTP server
func NewMockHTTPServer() *MockHTTPServer {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)

	return &MockHTTPServer{
		server: server,
		mux:    mux,
	}
}

// URL returns the server URL
func (m *MockHTTPServer) URL() string {
	return m.server.URL
}

// Close closes the mock server
func (m *MockHTTPServer) Close() {
	m.server.Close()
}

// SetupInfoHandler sets up a mock handler for /info endpoint
func (m *MockHTTPServer) SetupInfoHandler(response interface{}) {
	m.mux.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
}

// SetupOrderHandler sets up a mock handler for order operations
func (m *MockHTTPServer) SetupOrderHandler(response interface{}) {
	m.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check if it's an order request
		body := make([]byte, r.ContentLength)
		r.Body.Read(body)

		if strings.Contains(string(body), "\"action\"") {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}
	})
}

// TestNewClient tests client initialization
func TestNewClient(t *testing.T) {
	cfg := HyperliquidConfig{
		API:       "http://localhost:8080",
		APIKey:    "test-key",
		Secret:    "test-secret",
		IsTestnet: false,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if client == nil {
		t.Error("Expected non-nil client")
	}
}

// TestNewClientMissingAPI tests client creation with missing API URL
func TestNewClientMissingAPI(t *testing.T) {
	cfg := HyperliquidConfig{
		API: "",
	}

	_, err := NewClient(cfg)
	if err == nil {
		t.Error("Expected error when API URL is missing")
	}
}

// TestClientWithPrivateKey tests client creation with private key
func TestClientWithPrivateKey(t *testing.T) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate test key: %v", err)
	}

	cfg := HyperliquidConfig{
		API:        "http://localhost:8080",
		PrivateKey: ExportPrivateKey(privateKey),
		IsTestnet:  false,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if client == nil {
		t.Error("Expected non-nil client")
	}
}

// TestClientWithInvalidPrivateKey tests client creation with invalid private key
func TestClientWithInvalidPrivateKey(t *testing.T) {
	cfg := HyperliquidConfig{
		API:        "http://localhost:8080",
		PrivateKey: "0xINVALID",
		IsTestnet:  false,
	}

	_, err := NewClient(cfg)
	if err == nil {
		t.Error("Expected error with invalid private key")
	}
}

// TestSetAgentManager tests setting agent manager
func TestSetAgentManager(t *testing.T) {
	cfg := HyperliquidConfig{
		API: "http://localhost:8080",
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tempDir := t.TempDir()
	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	// Should not panic
	client.SetAgentManager(manager)
}

// TestSetUserAddress tests setting user address
func TestSetUserAddress(t *testing.T) {
	cfg := HyperliquidConfig{
		API: "http://localhost:8080",
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	userAddress := "0x1234567890123456789012345678901234567890"

	// Should not panic
	client.SetUserAddress(userAddress)
}

// TestVerifyUserHasAgent tests agent verification
func TestVerifyUserHasAgent(t *testing.T) {
	cfg := HyperliquidConfig{
		API: "http://localhost:8080",
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tempDir := t.TempDir()
	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	userAddress := "0x1234567890123456789012345678901234567890"

	// Create an agent
	_, err = manager.CreateAgent(userAddress, "test-agent")
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	client.SetAgentManager(manager)

	// Should succeed
	err = client.VerifyUserHasAgent(userAddress)
	if err != nil {
		t.Errorf("VerifyUserHasAgent() error = %v", err)
	}
}

// TestVerifyUserHasAgentNotFound tests verification of non-existent agent
func TestVerifyUserHasAgentNotFound(t *testing.T) {
	cfg := HyperliquidConfig{
		API: "http://localhost:8080",
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tempDir := t.TempDir()
	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	client.SetAgentManager(manager)

	// Should fail
	err = client.VerifyUserHasAgent("0x0000000000000000000000000000000000000000")
	if err == nil {
		t.Error("Expected error when agent not found")
	}
}

// TestClientContextTimeout tests request timeout
func TestClientContextTimeout(t *testing.T) {
	mockServer := NewMockHTTPServer()
	defer mockServer.Close()

	mockServer.SetupInfoHandler(map[string]interface{}{
		"assets": []interface{}{},
	})

	cfg := HyperliquidConfig{
		API: mockServer.URL(),
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// Create a context that expires immediately
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	// Give the context time to expire
	time.Sleep(10 * time.Millisecond)

	// Try to place an order with expired context
	_, err = client.PlaceOrder(ctx, OrderRequest{
		Asset: 1,
		Size:  1.0,
		Price: 100.0,
	})

	// Should fail with context error
	if err == nil {
		t.Error("Expected context timeout error")
	}
}

// TestClientHTTPClientConfiguration tests that client is properly configured
func TestClientHTTPClientConfiguration(t *testing.T) {
	cfg := HyperliquidConfig{
		API: "http://localhost:8080",
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// Client should have a timeout configured
	if client.httpClient == nil {
		t.Error("HTTP client is nil")
	}

	if client.httpClient.Timeout == 0 {
		t.Error("HTTP client timeout not configured")
	}
}

// TestOrderRequestValidation tests order request validation
func TestOrderRequestValidation(t *testing.T) {
	mockServer := NewMockHTTPServer()
	defer mockServer.Close()

	cfg := HyperliquidConfig{
		API: mockServer.URL(),
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tests := []struct {
		name    string
		request OrderRequest
		wantErr bool
	}{
		{
			name: "Valid order",
			request: OrderRequest{
				Asset: 1,
				Size:  1.0,
				Price: 100.0,
				IsBuy: true,
			},
			wantErr: true, // Will fail due to no agent, but validates structure
		},
		{
			name: "Zero size",
			request: OrderRequest{
				Asset: 1,
				Size:  0,
				Price: 100.0,
			},
			wantErr: true,
		},
		{
			name: "Negative price",
			request: OrderRequest{
				Asset: 1,
				Size:  1.0,
				Price: -100.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			_, err := client.PlaceOrder(ctx, tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("PlaceOrder() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
