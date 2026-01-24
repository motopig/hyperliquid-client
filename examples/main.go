package main

import (
	"context"
	"fmt"
	"log"
	"time"

	hl "github.com/motopig/hyperliquid_client"
)

func main() {
	fmt.Println("Hyperliquid Go Client - Examples")
	fmt.Println("=================================\n")

	// Example 1: 初始化客户端
	fmt.Println("1. 初始化客户端")
	initializeClient()

	// Example 2: 管理Agent钱包
	fmt.Println("\n2. 管理Agent钱包")
	agentWalletManagement()

	// Example 3: 私钥处理
	fmt.Println("\n3. 私钥处理")
	privateKeyHandling()

	// Example 4: 客户端与Agent Manager集成
	fmt.Println("\n4. 客户端与Agent Manager集成")
	clientWithAgent()

	// Example 5: 测试工具使用
	fmt.Println("\n5. 测试工具使用")
	testUtils()

	// Example 6: 完整的应用程序流程
	fmt.Println("\n6. 完整的应用程序流程")
	completeWorkflow()

	fmt.Println("\n✓ Examples completed")
}

func initializeClient() {
	cfg := hl.HyperliquidConfig{
		API:       "https://testnet.hyperliquid.xyz/api/v1",
		APIKey:    "your-api-key",
		Secret:    "your-secret",
		IsTestnet: true,
	}

	client, err := hl.NewClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	if client != nil {
		fmt.Println("✓ Client initialized successfully")
	}
}

func agentWalletManagement() {
	manager, err := hl.NewAgentManager("/tmp/agents")
	if err != nil {
		log.Fatalf("Failed to create manager: %v", err)
	}

	userAddress := "0x1234567890123456789012345678901234567890"
	agent, err := manager.CreateAgent(userAddress, "my-trading-bot")
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	fmt.Printf("✓ Agent created: %s\n", agent.AgentName)
	fmt.Printf("  Agent Address: %s\n", agent.AgentAddress)

	retrievedAgent, err := manager.GetAgent(userAddress)
	if err != nil {
		log.Fatalf("Failed to get agent: %v", err)
	}

	fmt.Printf("✓ Agent retrieved: %s\n", retrievedAgent.AgentName)

	allAgents := manager.ListAgents()
	fmt.Printf("✓ Total agents: %d\n", len(allAgents))
}

func privateKeyHandling() {
	privateKey, address, err := hl.GenerateAgentWallet()
	if err != nil {
		log.Fatalf("Failed to generate wallet: %v", err)
	}

	fmt.Printf("✓ Wallet generated\n")
	fmt.Printf("  Address: %s\n", address)

	exportedKey := hl.ExportPrivateKey(privateKey)
	fmt.Printf("  Private Key: %s\n", exportedKey[:20]+"...")

	derivedAddress := hl.GetAddressFromPrivateKey(privateKey)
	if derivedAddress.Hex() == address {
		fmt.Println("✓ Address verification passed")
	}
}

func clientWithAgent() {
	cfg := hl.HyperliquidConfig{
		API:       "https://testnet.hyperliquid.xyz/api/v1",
		IsTestnet: true,
	}

	client, err := hl.NewClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	manager, err := hl.NewAgentManager("/tmp/agents")
	if err != nil {
		log.Fatalf("Failed to create manager: %v", err)
	}

	client.SetAgentManager(manager)

	userAddress := "0x5555555555555555555555555555555555555555"
	agent, err := manager.CreateAgent(userAddress, "bot-1")
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	client.SetUserAddress(userAddress)

	err = client.VerifyUserHasAgent(userAddress)
	if err != nil {
		log.Fatalf("Agent verification failed: %v", err)
	}

	fmt.Printf("✓ Client configured with agent: %s\n", agent.AgentName)
}

func testUtils() {
	utils := hl.NewTestUtils()

	addr := utils.GenerateRandomAddress()
	fmt.Printf("✓ Random Address: %s\n", addr)

	assetID := utils.GenerateRandomAssetID()
	fmt.Printf("✓ Random Asset ID: %d\n", assetID)

	price := utils.GenerateRandomPrice(100, 1000)
	fmt.Printf("✓ Random Price: %.2f\n", price)

	size := utils.GenerateRandomSize(1, 100)
	fmt.Printf("✓ Random Size: %.2f\n", size)

	addr1 := "0xABCDEF1234567890ABCDEF1234567890ABCDEF12"
	addr2 := "0xabcdef1234567890abcdef1234567890abcdef12"
	if hl.CompareAddresses(addr1, addr2) {
		fmt.Println("✓ Address comparison working (case-insensitive)")
	}
}

func completeWorkflow() {
	cfg := hl.HyperliquidConfig{
		API:       "https://testnet.hyperliquid.xyz/api/v1",
		IsTestnet: true,
	}

	client, err := hl.NewClient(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize client: %v", err)
	}

	manager, err := hl.NewAgentManager("/tmp/agents")
	if err != nil {
		log.Fatalf("Failed to initialize agent manager: %v", err)
	}

	client.SetAgentManager(manager)

	userAddress := "0xMyUserAddress"
	if !manager.HasAgent(userAddress) {
		fmt.Println("Creating new agent for user...")
		_, err := manager.CreateAgent(userAddress, "trading-bot-v1")
		if err != nil {
			log.Fatalf("Failed to create agent: %v", err)
		}
	}

	client.SetUserAddress(userAddress)

	if err := client.VerifyUserHasAgent(userAddress); err != nil {
		log.Fatalf("Agent verification failed: %v", err)
	}

	fmt.Println("✓ System ready for trading operations")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_ = ctx // Use context for actual trading operations

	fmt.Println("✓ Complete workflow finished successfully")
}
