package hyperliquid_client

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Hyperliquid EIP-712 domain constants
const (
	domainName              = "HyperliquidSignTransaction"
	domainVersion           = "1"
	domainChainIDMainnet    = 42161  // Arbitrum mainnet
	domainChainIDTestnet    = 421614 // Arbitrum Sepolia testnet
	domainVerifyingContract = "0x0000000000000000000000000000000000000000"
)

// parsePrivateKey parses a hex-encoded private key (with or without 0x prefix)
func parsePrivateKey(privateKeyHex string) (*ecdsa.PrivateKey, error) {
	if privateKeyHex == "" {
		return nil, fmt.Errorf("private key is empty")
	}

	// Remove 0x prefix if present
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	// Decode hex string
	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key hex: %w", err)
	}

	// Parse ECDSA private key
	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("invalid ECDSA private key: %w", err)
	}

	return privateKey, nil
}

// GetAddressFromPrivateKey returns the Ethereum address for a given private key
func GetAddressFromPrivateKey(privateKey *ecdsa.PrivateKey) common.Address {
	return crypto.PubkeyToAddress(privateKey.PublicKey)
}

// GenerateAgentWallet generates a new Ethereum wallet for agent use
func GenerateAgentWallet() (*ecdsa.PrivateKey, string, error) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate key: %w", err)
	}

	address := crypto.PubkeyToAddress(privateKey.PublicKey).Hex()
	return privateKey, address, nil
}

// ExportPrivateKey exports a private key to hex string format
func ExportPrivateKey(privateKey *ecdsa.PrivateKey) string {
	privateKeyBytes := crypto.FromECDSA(privateKey)
	return "0x" + hex.EncodeToString(privateKeyBytes)
}
