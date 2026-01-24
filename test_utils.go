package hyperliquid_client

import (
	"math/rand"
	"time"
)

// TestUtils provides utility functions for testing
type TestUtils struct {
	rand *rand.Rand
}

// NewTestUtils creates a new test utils instance
func NewTestUtils() *TestUtils {
	return &TestUtils{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GenerateRandomAddress generates a random Ethereum address
func (tu *TestUtils) GenerateRandomAddress() string {
	bytes := make([]byte, 20)
	for i := 0; i < 20; i++ {
		bytes[i] = byte(tu.rand.Intn(256))
	}

	addr := "0x"
	for _, b := range bytes {
		addr += formatHexByte(b)
	}
	return addr
}

// GenerateRandomAssetID generates a random asset ID
func (tu *TestUtils) GenerateRandomAssetID() int {
	return tu.rand.Intn(1000)
}

// GenerateRandomPrice generates a random price
func (tu *TestUtils) GenerateRandomPrice(min, max float64) float64 {
	return min + tu.rand.Float64()*(max-min)
}

// GenerateRandomSize generates a random order size
func (tu *TestUtils) GenerateRandomSize(min, max float64) float64 {
	return min + tu.rand.Float64()*(max-min)
}

// helper function to format a byte as hex
func formatHexByte(b byte) string {
	hexChars := "0123456789abcdef"
	return string([]byte{hexChars[b>>4], hexChars[b&0xf]})
}

// TestConfig provides test configuration
type TestConfig struct {
	TestnetAPI string
	MainnetAPI string
}

// DefaultTestConfig returns a default test config
func DefaultTestConfig() TestConfig {
	return TestConfig{
		TestnetAPI: "https://testnet.hyperliquid.xyz/api/v1",
		MainnetAPI: "https://api.hyperliquid.xyz/api/v1",
	}
}

// MockOrderResponse creates a mock order response for testing
func MockOrderResponse(status string, response interface{}) map[string]interface{} {
	return map[string]interface{}{
		"status":   status,
		"response": response,
	}
}

// MockOrderData creates mock order data
func MockOrderData(orderId uint64, filled float64, size float64) map[string]interface{} {
	return map[string]interface{}{
		"order_id": orderId,
		"filled":   filled,
		"size":     size,
		"status":   "open",
		"side":     "buy",
		"price":    100.0,
	}
}

// MockMarketData creates mock market data
func MockMarketData(symbol string, price float64) map[string]interface{} {
	return map[string]interface{}{
		"symbol": symbol,
		"price":  price,
		"time":   time.Now().UnixMilli(),
	}
}

// CompareAddresses compares two addresses (case-insensitive)
func CompareAddresses(addr1, addr2 string) bool {
	// Normalize both addresses to lowercase for comparison
	if len(addr1) < 2 || len(addr2) < 2 {
		return false
	}

	// Remove 0x prefix if present
	a1 := addr1
	a2 := addr2
	if len(a1) > 2 && a1[:2] == "0x" {
		a1 = a1[2:]
	}
	if len(a2) > 2 && a2[:2] == "0x" {
		a2 = a2[2:]
	}

	// Compare after normalization
	return normalizeHexString(a1) == normalizeHexString(a2)
}

// helper function to normalize hex string
func normalizeHexString(s string) string {
	normalized := ""
	for _, c := range s {
		if c >= 'A' && c <= 'F' {
			normalized += string(c + 32) // Convert to lowercase
		} else {
			normalized += string(c)
		}
	}
	return normalized
}
