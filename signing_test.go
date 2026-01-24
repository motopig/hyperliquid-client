package hyperliquid_client

import (
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

// TestParsePrivateKey tests private key parsing
func TestParsePrivateKey(t *testing.T) {
	// Generate a test private key
	testKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate test key: %v", err)
	}

	// Export it to hex
	testKeyHex := ExportPrivateKey(testKey)

	tests := []struct {
		name    string
		keyHex  string
		wantErr bool
	}{
		{
			name:    "Valid key with 0x prefix",
			keyHex:  testKeyHex,
			wantErr: false,
		},
		{
			name:    "Valid key without 0x prefix",
			keyHex:  testKeyHex[2:],
			wantErr: false,
		},
		{
			name:    "Invalid hex string",
			keyHex:  "0xZZZZ",
			wantErr: true,
		},
		{
			name:    "Empty key",
			keyHex:  "",
			wantErr: true,
		},
		{
			name:    "Invalid key length",
			keyHex:  "0x1234",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parsePrivateKey(tt.keyHex)
			if (err != nil) != tt.wantErr {
				t.Errorf("parsePrivateKey() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestGetAddressFromPrivateKey tests address derivation
func TestGetAddressFromPrivateKey(t *testing.T) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate test key: %v", err)
	}

	address := GetAddressFromPrivateKey(privateKey)

	if address.Hex() == "0x0000000000000000000000000000000000000000" {
		t.Error("Got zero address")
	}

	if len(address.Hex()) != 42 {
		t.Errorf("Invalid address format: %s", address.Hex())
	}
}

// TestGenerateAgentWallet tests agent wallet generation
func TestGenerateAgentWallet(t *testing.T) {
	privateKey, address, err := GenerateAgentWallet()
	if err != nil {
		t.Fatalf("GenerateAgentWallet() error = %v", err)
	}

	if privateKey == nil {
		t.Error("Private key is nil")
	}

	if len(address) != 42 {
		t.Errorf("Invalid address format: %s", address)
	}

	derivedAddress := GetAddressFromPrivateKey(privateKey)
	if derivedAddress.Hex() != address {
		t.Errorf("Address mismatch: got %s, derived %s", address, derivedAddress.Hex())
	}
}

// TestExportPrivateKey tests private key export
func TestExportPrivateKey(t *testing.T) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate test key: %v", err)
	}

	exported := ExportPrivateKey(privateKey)

	if len(exported) < 2 || exported[:2] != "0x" {
		t.Errorf("Exported key should start with 0x: %s", exported)
	}

	reimported, err := parsePrivateKey(exported)
	if err != nil {
		t.Fatalf("Failed to re-import exported key: %v", err)
	}

	originalAddr := GetAddressFromPrivateKey(privateKey)
	reimportedAddr := GetAddressFromPrivateKey(reimported)

	if originalAddr != reimportedAddr {
		t.Errorf("Address mismatch after export/import: %s != %s",
			originalAddr.Hex(), reimportedAddr.Hex())
	}
}

// TestPrivateKeyRoundTrip tests export and re-import consistency
func TestPrivateKeyRoundTrip(t *testing.T) {
	for i := 0; i < 10; i++ {
		key1, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("Failed to generate key: %v", err)
		}

		exported := ExportPrivateKey(key1)

		key2, err := parsePrivateKey(exported)
		if err != nil {
			t.Fatalf("Failed to re-import key: %v", err)
		}

		addr1 := GetAddressFromPrivateKey(key1)
		addr2 := GetAddressFromPrivateKey(key2)

		if addr1 != addr2 {
			t.Errorf("Round trip failed for iteration %d", i)
		}
	}
}
