package hyperliquid_client

// Config holds runtime settings for the service.
type Config struct {
	Assets          []AssetConfig
	Hyperliquid     HyperliquidConfig
}

// AssetConfig holds configuration for a tradable asset
type AssetConfig struct {
	Symbol   string `json:"symbol"`   // Asset symbol (e.g., "ETH", "BTC")
	Index    int    `json:"index"`    // Hyperliquid asset index
	Leverage int    `json:"leverage"` // Maximum leverage
	Enabled  bool   `json:"enabled"`  // Whether the asset is enabled for trading
}

// HyperliquidConfig wraps hyperliquid credentials and endpoint.
type HyperliquidConfig struct {
	API        string
	APIKey     string
	Secret     string
	PrivateKey string // Ethereum private key in hex format (with or without 0x prefix)
	IsTestnet  bool   // Whether to use testnet (affects chainId for signing)
	MinOrderValue float64 `json:"minOrderValue"` // Minimum order value in USD (default: 12.0)
}
