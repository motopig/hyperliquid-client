package hyperliquid_client

import (
	"context"
	"testing"
	"time"
)

// TestIntegrationClientAndAgentManager tests integration between client and agent manager
func TestIntegrationClientAndAgentManager(t *testing.T) {
	// Skip if running in CI without real credentials
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Create client
	cfg := HyperliquidConfig{
		API:       "http://localhost:8080",
		IsTestnet: true,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// Create agent manager
	tempDir := t.TempDir()
	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	// Set up client with agent manager
	client.SetAgentManager(manager)

	// Create an agent
	userAddress := "0x1234567890123456789012345678901234567890"
	agent, err := manager.CreateAgent(userAddress, "test-agent")
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	// Verify agent via client
	err = client.VerifyUserHasAgent(userAddress)
	if err != nil {
		t.Errorf("VerifyUserHasAgent() error = %v", err)
	}

	// Set user address
	client.SetUserAddress(userAddress)

	// Verify agent properties
	if agent.UserAddress != userAddress {
		t.Error("Agent user address mismatch")
	}

	if agent.AgentAddress == "" {
		t.Error("Agent address is empty")
	}

	if agent.PrivateKey == "" {
		t.Error("Agent private key is empty")
	}
}

// TestIntegrationMultipleAgents tests managing multiple agents
func TestIntegrationMultipleAgents(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tempDir := t.TempDir()
	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	// Create multiple agents
	numAgents := 5
	agents := make([]*AgentWallet, numAgents)

	for i := 0; i < numAgents; i++ {
		utils := NewTestUtils()
		userAddress := utils.GenerateRandomAddress()

		agent, err := manager.CreateAgent(userAddress, "agent-"+string(rune(i)))
		if err != nil {
			t.Fatalf("Failed to create agent %d: %v", i, err)
		}

		agents[i] = agent
	}

	// Verify all agents can be retrieved
	allAgents := manager.ListAgents()
	if len(allAgents) != numAgents {
		t.Errorf("ListAgents() returned %d agents, expected %d", len(allAgents), numAgents)
	}

	// Delete an agent and verify
	if len(agents) > 0 {
		err := manager.DeleteAgent(agents[0].UserAddress)
		if err != nil {
			t.Fatalf("Failed to delete agent: %v", err)
		}

		// Should not be able to retrieve deleted agent
		_, err = manager.GetAgent(agents[0].UserAddress)
		if err == nil {
			t.Error("Expected error when getting deleted agent")
		}
	}
}

// TestIntegrationClientConfiguration tests various client configurations
func TestIntegrationClientConfiguration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tests := []struct {
		name string
		cfg  HyperliquidConfig
	}{
		{
			name: "Testnet client",
			cfg: HyperliquidConfig{
				API:       "https://api.hyperliquid-testnet.xyz/api/v1",
				IsTestnet: true,
			},
		},
		{
			name: "Mainnet client",
			cfg: HyperliquidConfig{
				API:       "https://api.hyperliquid.xyz/api/v1",
				IsTestnet: false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.cfg)
			if err != nil {
				t.Fatalf("Failed to create client: %v", err)
			}

			if client == nil {
				t.Error("Expected non-nil client")
			}
		})
	}
}

// TestIntegrationAgentPrivateKeyManagement tests agent private key operations
func TestIntegrationAgentPrivateKeyManagement(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tempDir := t.TempDir()
	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	userAddress := "0xabcdefabcdefabcdefabcdefabcdefabcdefabcd"
	_, err = manager.CreateAgent(userAddress, "test-agent")
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	// Get and parse agent private key
	privateKey, err := manager.GetAgentPrivateKey(userAddress)
	if err != nil {
		t.Fatalf("Failed to get agent private key: %v", err)
	}

	if privateKey == nil {
		t.Error("Private key is nil")
	}

	// Verify we can derive an address from it
	address := GetAddressFromPrivateKey(privateKey)
	if address.Hex() == "0x0000000000000000000000000000000000000000" {
		t.Error("Got zero address from private key")
	}
}

// TestIntegrationContextHandling tests context handling in various scenarios
func TestIntegrationContextHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	cfg := HyperliquidConfig{
		API: "https://api.hyperliquid-testnet.xyz/api/v1",
	}

	_, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tests := []struct {
		name    string
		ctxFunc func() context.Context
	}{
		{
			name: "Background context",
			ctxFunc: func() context.Context {
				return context.Background()
			},
		},
		{
			name: "Context with timeout",
			ctxFunc: func() context.Context {
				ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
				return ctx
			},
		},
		{
			name: "Context with deadline",
			ctxFunc: func() context.Context {
				ctx, _ := context.WithDeadline(
					context.Background(),
					time.Now().Add(5*time.Second),
				)
				return ctx
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.ctxFunc()

			// Test context is valid
			select {
			case <-ctx.Done():
				// Context is already done
				t.Log("Context already done")
			default:
				// Context is still valid
				t.Log("Context is valid")
			}
		})
	}
}

// TestIntegrationAddresHandling tests address handling with case normalization
func TestIntegrationAddressHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tempDir := t.TempDir()
	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	// Create agent with uppercase address
	userAddress := "0xABCDEFABCDEFABCDEFABCDEFABCDEFABCDEFABCD"
	_, err = manager.CreateAgent(userAddress, "test-agent")
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	// Try to retrieve with lowercase
	lowercaseAddr := "0xabcdefabcdefabcdefabcdefabcdefabcdefabcd"
	agent, err := manager.GetAgent(lowercaseAddr)
	if err != nil {
		t.Fatalf("Failed to get agent with lowercase address: %v", err)
	}

	if agent == nil {
		t.Error("Agent is nil")
	}

	// Try to retrieve with mixed case
	mixedCaseAddr := "0xAbCdEfAbCdEfAbCdEfAbCdEfAbCdEfAbCdEfAbCd"
	agent, err = manager.GetAgent(mixedCaseAddr)
	if err != nil {
		t.Fatalf("Failed to get agent with mixed case address: %v", err)
	}

	if agent == nil {
		t.Error("Agent is nil with mixed case")
	}
}

// TestIntegrationUtilityFunctions tests utility functions
func TestIntegrationUtilityFunctions(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	utils := NewTestUtils()

	// Test address generation
	addr1 := utils.GenerateRandomAddress()
	addr2 := utils.GenerateRandomAddress()

	if addr1 == addr2 {
		t.Error("Generated same address twice")
	}

	if len(addr1) != 42 { // 0x + 40 hex chars
		t.Errorf("Invalid address length: %d", len(addr1))
	}

	// Test asset ID generation
	id1 := utils.GenerateRandomAssetID()
	id2 := utils.GenerateRandomAssetID()

	if id1 < 0 || id1 >= 1000 {
		t.Errorf("Invalid asset ID: %d", id1)
	}

	if id2 < 0 || id2 >= 1000 {
		t.Errorf("Invalid asset ID: %d", id2)
	}

	// Test price generation
	price := utils.GenerateRandomPrice(100, 1000)
	if price < 100 || price > 1000 {
		t.Errorf("Price out of range: %f", price)
	}

	// Test size generation
	size := utils.GenerateRandomSize(1, 100)
	if size < 1 || size > 100 {
		t.Errorf("Size out of range: %f", size)
	}

	// Test address comparison
	sameAddr := "0xABCDEF1234567890ABCDEF1234567890ABCDEF12"
	lowerAddr := "0xabcdef1234567890abcdef1234567890abcdef12"

	if !CompareAddresses(sameAddr, lowerAddr) {
		t.Error("Address comparison failed for equivalent addresses")
	}

	differentAddr := "0x0000000000000000000000000000000000000000"
	if CompareAddresses(sameAddr, differentAddr) {
		t.Error("Address comparison succeeded for different addresses")
	}
}
