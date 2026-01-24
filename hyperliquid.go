package hyperliquid_client

import (
	"errors"
)

// NewHyperliquid creates a Hyperliquid client from config.
func NewHyperliquid(cfg HyperliquidConfig) (*Client, error) {
	if cfg.API == "" {
		return nil, errors.New("missing hyperliquid api base url")
	}
	client, err := NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return client, nil
}