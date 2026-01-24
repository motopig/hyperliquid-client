package hyperliquid_client

import (
	"os"
	"testing"
)

// TestNewAgentManager tests agent manager creation
func TestNewAgentManager(t *testing.T) {
	tempDir := t.TempDir()

	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("NewAgentManager() error = %v", err)
	}

	if manager == nil {
		t.Error("Expected non-nil manager")
	}

	// Verify storage directory was created
	if info, err := os.Stat(tempDir); err != nil || !info.IsDir() {
		t.Error("Storage directory was not created")
	}
}

// TestNewAgentManagerEmptyPath tests agent manager with empty path
func TestNewAgentManagerEmptyPath(t *testing.T) {
	// Should use default path ./data/agents
	manager, err := NewAgentManager("")
	if err != nil {
		t.Fatalf("NewAgentManager() with empty path error = %v", err)
	}

	if manager == nil {
		t.Error("Expected non-nil manager")
	}

	// Clean up
	os.RemoveAll("./data")
}

// TestCreateAgent tests agent creation
func TestCreateAgent(t *testing.T) {
	tempDir := t.TempDir()

	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	userAddress := "0x1234567890123456789012345678901234567890"
	agentName := "test-agent"

	agent, err := manager.CreateAgent(userAddress, agentName)
	if err != nil {
		t.Fatalf("CreateAgent() error = %v", err)
	}

	// Verify agent properties
	if agent.UserAddress != userAddress {
		t.Errorf("User address mismatch: got %s, want %s", agent.UserAddress, userAddress)
	}

	if agent.AgentName != agentName {
		t.Errorf("Agent name mismatch: got %s, want %s", agent.AgentName, agentName)
	}

	if agent.AgentAddress == "" {
		t.Error("Agent address is empty")
	}

	if agent.PrivateKey == "" {
		t.Error("Private key is empty")
	}

	if agent.ApprovedAt.IsZero() {
		t.Error("ApprovedAt timestamp is zero")
	}
}

// TestGetAgent tests agent retrieval
func TestGetAgent(t *testing.T) {
	tempDir := t.TempDir()

	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	userAddress := "0x1234567890123456789012345678901234567890"
	agentName := "test-agent"

	// Create an agent
	createdAgent, err := manager.CreateAgent(userAddress, agentName)
	if err != nil {
		t.Fatalf("CreateAgent() error = %v", err)
	}

	// Retrieve the agent
	retrievedAgent, err := manager.GetAgent(userAddress)
	if err != nil {
		t.Fatalf("GetAgent() error = %v", err)
	}

	// Verify retrieved agent matches created agent
	if retrievedAgent.UserAddress != createdAgent.UserAddress {
		t.Error("User address mismatch")
	}

	if retrievedAgent.AgentAddress != createdAgent.AgentAddress {
		t.Error("Agent address mismatch")
	}

	if retrievedAgent.PrivateKey != createdAgent.PrivateKey {
		t.Error("Private key mismatch")
	}
}

// TestGetAgentNotFound tests retrieval of non-existent agent
func TestGetAgentNotFound(t *testing.T) {
	tempDir := t.TempDir()

	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	_, err = manager.GetAgent("0x0000000000000000000000000000000000000000")
	if err == nil {
		t.Error("Expected error when getting non-existent agent")
	}
}

// TestMultipleAgents tests creating multiple agents
func TestMultipleAgents(t *testing.T) {
	tempDir := t.TempDir()

	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	// Create multiple agents for different users
	addresses := []string{
		"0x1111111111111111111111111111111111111111",
		"0x2222222222222222222222222222222222222222",
		"0x3333333333333333333333333333333333333333",
	}

	for i, addr := range addresses {
		_, err := manager.CreateAgent(addr, "agent-"+string(rune(i)))
		if err != nil {
			t.Fatalf("CreateAgent() error = %v", err)
		}
	}

	// Verify each agent can be retrieved
	for _, addr := range addresses {
		agent, err := manager.GetAgent(addr)
		if err != nil {
			t.Fatalf("GetAgent() error = %v", err)
		}

		if agent.UserAddress != addr {
			t.Error("Agent user address mismatch")
		}
	}
}

// TestAgentPersistence tests that agents are persisted to disk
func TestAgentPersistence(t *testing.T) {
	tempDir := t.TempDir()

	// Create manager and agent
	manager1, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	userAddress := "0x5555555555555555555555555555555555555555"
	agentName := "persistent-agent"

	createdAgent, err := manager1.CreateAgent(userAddress, agentName)
	if err != nil {
		t.Fatalf("CreateAgent() error = %v", err)
	}

	// Create new manager instance with same storage path
	manager2, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create second manager: %v", err)
	}

	// Retrieve agent from new manager instance
	retrievedAgent, err := manager2.GetAgent(userAddress)
	if err != nil {
		t.Fatalf("GetAgent() error = %v", err)
	}

	// Verify agent data persisted correctly
	if retrievedAgent.AgentAddress != createdAgent.AgentAddress {
		t.Error("Agent address not persisted")
	}

	if retrievedAgent.PrivateKey != createdAgent.PrivateKey {
		t.Error("Private key not persisted")
	}

	if retrievedAgent.AgentName != agentName {
		t.Error("Agent name not persisted")
	}
}

// TestAgentAddressNormalization tests case-insensitive address handling
func TestAgentAddressNormalization(t *testing.T) {
	tempDir := t.TempDir()

	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	userAddress := "0xAbCdEf1234567890AbCdEf1234567890AbCdEf12"
	agentName := "case-test"

	// Create agent with mixed case address
	agent, err := manager.CreateAgent(userAddress, agentName)
	if err != nil {
		t.Fatalf("CreateAgent() error = %v", err)
	}

	// Try to retrieve with lowercase
	retrievedAgent, err := manager.GetAgent("0xabcdef1234567890abcdef1234567890abcdef12")
	if err != nil {
		t.Fatalf("GetAgent() with lowercase error = %v", err)
	}

	if retrievedAgent.AgentAddress != agent.AgentAddress {
		t.Error("Failed to retrieve agent with normalized address")
	}
}

// TestListAgents tests listing all agents
func TestListAgents(t *testing.T) {
	tempDir := t.TempDir()

	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	// Create multiple agents
	userAddresses := []string{
		"0x1111111111111111111111111111111111111111",
		"0x2222222222222222222222222222222222222222",
		"0x3333333333333333333333333333333333333333",
	}

	for _, addr := range userAddresses {
		_, err := manager.CreateAgent(addr, "agent")
		if err != nil {
			t.Fatalf("CreateAgent() error = %v", err)
		}
	}

	// List agents
	agents := manager.ListAgents()
	if len(agents) != len(userAddresses) {
		t.Errorf("ListAgents() returned %d agents, expected %d", len(agents), len(userAddresses))
	}
}

// TestDeleteAgent tests agent deletion
func TestDeleteAgent(t *testing.T) {
	tempDir := t.TempDir()

	manager, err := NewAgentManager(tempDir)
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	userAddress := "0x6666666666666666666666666666666666666666"

	// Create agent
	_, err = manager.CreateAgent(userAddress, "test-agent")
	if err != nil {
		t.Fatalf("CreateAgent() error = %v", err)
	}

	// Delete agent
	err = manager.DeleteAgent(userAddress)
	if err != nil {
		t.Fatalf("DeleteAgent() error = %v", err)
	}

	// Try to retrieve deleted agent
	_, err = manager.GetAgent(userAddress)
	if err == nil {
		t.Error("Expected error when getting deleted agent")
	}
}
