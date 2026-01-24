package hyperliquid_client

import (
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// AgentWallet represents an agent wallet associated with a user
type AgentWallet struct {
	UserAddress  string    `json:"user_address"`  // User's main wallet address
	AgentAddress string    `json:"agent_address"` // Agent wallet address
	AgentName    string    `json:"agent_name"`    // Name/description of the agent
	PrivateKey   string    `json:"private_key"`   // Agent's private key (hex format)
	ApprovedAt   time.Time `json:"approved_at"`   // When the agent was approved
	ValidityDays int       `json:"validity_days"` // Validity period in days (1-180)
	Nonce        uint64    `json:"nonce"`         // Nonce used in approval
	SignatureR   string    `json:"signature_r"`   // Approval signature R component
	SignatureS   string    `json:"signature_s"`   // Approval signature S component
	SignatureV   int       `json:"signature_v"`   // Approval signature V component
}

// AgentManager manages agent wallets for users
type AgentManager struct {
	storagePath string
	agents      map[string]*AgentWallet // key: user address
	mu          sync.RWMutex
}

// NewAgentManager creates a new agent manager
func NewAgentManager(storagePath string) (*AgentManager, error) {
	if storagePath == "" {
		storagePath = "./data/agents"
	}

	// Create storage directory if it doesn't exist
	if err := os.MkdirAll(storagePath, 0700); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	manager := &AgentManager{
		storagePath: storagePath,
		agents:      make(map[string]*AgentWallet),
	}

	// Load existing agents from disk
	if err := manager.loadAgents(); err != nil {
		return nil, fmt.Errorf("failed to load agents: %w", err)
	}

	return manager, nil
}

// CreateAgent creates a new agent wallet for a user
func (m *AgentManager) CreateAgent(userAddress, agentName string) (*AgentWallet, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Generate new agent wallet
	privateKey, address, err := GenerateAgentWallet()
	if err != nil {
		return nil, fmt.Errorf("failed to generate agent wallet: %w", err)
	}

	agent := &AgentWallet{
		UserAddress:  userAddress,
		AgentAddress: address,
		AgentName:    agentName,
		PrivateKey:   ExportPrivateKey(privateKey),
		ApprovedAt:   time.Now(),
		Nonce:        uint64(time.Now().UnixMilli()),
	}

	m.agents[userAddress] = agent

	// Save to disk
	if err := m.saveAgent(agent); err != nil {
		return nil, fmt.Errorf("failed to save agent: %w", err)
	}

	return agent, nil
}

// GetAgent retrieves the agent wallet for a user
func (m *AgentManager) GetAgent(userAddress string) (*AgentWallet, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 统一地址格式为小写
	normalizedAddress := strings.ToLower(userAddress)
	agent, exists := m.agents[normalizedAddress]
	if !exists {
		return nil, errors.New("agent not found for user")
	}

	return agent, nil
}

// GetAgentPrivateKey retrieves and parses the agent's private key
func (m *AgentManager) GetAgentPrivateKey(userAddress string) (*ecdsa.PrivateKey, error) {
	agent, err := m.GetAgent(userAddress)
	if err != nil {
		return nil, err
	}

	privateKey, err := parsePrivateKey(agent.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to parse agent private key: %w", err)
	}

	return privateKey, nil
}

// StoreApprovalSignature stores the approval signature from the user
func (m *AgentManager) StoreApprovalSignature(userAddress string, signature map[string]any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	agent, exists := m.agents[userAddress]
	if !exists {
		return errors.New("agent not found for user")
	}

	// Extract signature components
	r, ok := signature["r"].(string)
	if !ok {
		return errors.New("invalid signature: missing r")
	}
	s, ok := signature["s"].(string)
	if !ok {
		return errors.New("invalid signature: missing s")
	}
	v, ok := signature["v"].(int)
	if !ok {
		// Try float64 (from JSON unmarshaling)
		if vFloat, ok := signature["v"].(float64); ok {
			v = int(vFloat)
		} else {
			return errors.New("invalid signature: missing v")
		}
	}

	agent.SignatureR = r
	agent.SignatureS = s
	agent.SignatureV = v

	// Save updated agent to disk
	if err := m.saveAgent(agent); err != nil {
		return fmt.Errorf("failed to save agent signature: %w", err)
	}

	return nil
}

// UpdateValidityDays updates the validity days for an agent
func (m *AgentManager) UpdateValidityDays(userAddress string, validityDays int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	agent, exists := m.agents[userAddress]
	if !exists {
		return errors.New("agent not found for user")
	}

	// Validate validity days (1-180)
	if validityDays < 1 || validityDays > 180 {
		return errors.New("validity days must be between 1 and 180")
	}

	agent.ValidityDays = validityDays

	// Save updated agent to disk
	if err := m.saveAgent(agent); err != nil {
		return fmt.Errorf("failed to save agent validity: %w", err)
	}

	return nil
}

// ListAgents returns all agent wallets
func (m *AgentManager) ListAgents() []*AgentWallet {
	m.mu.RLock()
	defer m.mu.RUnlock()

	agents := make([]*AgentWallet, 0, len(m.agents))
	for _, agent := range m.agents {
		agents = append(agents, agent)
	}

	return agents
}

// DeleteAgent removes an agent wallet
func (m *AgentManager) DeleteAgent(userAddress string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.agents[userAddress]; !exists {
		return errors.New("agent not found for user")
	}

	delete(m.agents, userAddress)

	// Delete from disk
	filePath := m.getAgentFilePath(userAddress)
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete agent file: %w", err)
	}

	return nil
}

// saveAgent saves an agent to disk
func (m *AgentManager) saveAgent(agent *AgentWallet) error {
	data, err := json.MarshalIndent(agent, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal agent: %w", err)
	}

	filePath := m.getAgentFilePath(agent.UserAddress)
	if err := os.WriteFile(filePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write agent file: %w", err)
	}

	return nil
}

// loadAgents loads all agents from disk
func (m *AgentManager) loadAgents() error {
	files, err := os.ReadDir(m.storagePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No agents yet
		}
		return fmt.Errorf("failed to read storage directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}

		filePath := filepath.Join(m.storagePath, file.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue // Skip invalid files
		}

		var agent AgentWallet
		if err := json.Unmarshal(data, &agent); err != nil {
			continue // Skip invalid files
		}

		m.agents[agent.UserAddress] = &agent
	}

	return nil
}

// getAgentFilePath returns the file path for an agent
func (m *AgentManager) getAgentFilePath(userAddress string) string {
	// Sanitize user address for filename
	filename := fmt.Sprintf("agent_%s.json", userAddress)
	return filepath.Join(m.storagePath, filename)
}

// HasAgent checks if an agent exists for a user
func (m *AgentManager) HasAgent(userAddress string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 统一地址格式为小写
	normalizedAddress := strings.ToLower(userAddress)
	_, exists := m.agents[normalizedAddress]
	return exists
}
