package hyperliquid_client

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/motopig/hyperliquid_client/sign"
	"github.com/motopig/hyperliquid_client/utils"
)

// Client implements the Exchange interface for Hyperliquid.
type Client struct {
	apiBaseURL   string
	apiKey       string
	secret       string
	privateKey   *ecdsa.PrivateKey
	httpClient   *http.Client
	agentManager *AgentManager
	userAddress  string // For agent mode: the user's main wallet address
	isTestnet    bool   // Whether this client is for testnet
	// Simple in-memory cache for /info responses to avoid hitting rate limits
	infoCacheMu   sync.Mutex
	cachedInfoAt  time.Time
	cachedInfoTTL time.Duration
	// cache for allMids (mid prices)
	cachedAllMids     []byte
	cachedAllMidsAt   time.Time
	cachedAllMidsTTL  time.Duration
}

// NewClient creates a Hyperliquid client from config.
func NewClient(cfg HyperliquidConfig) (*Client, error) {
	if cfg.API == "" {
		return nil, errors.New("missing hyperliquid api base url")
	}

	// Parse and validate private key if provided
	var privateKey *ecdsa.PrivateKey
	if cfg.PrivateKey != "" {
		var err error
		privateKey, err = parsePrivateKey(cfg.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("invalid private key: %w", err)
		}
	}

	return &Client{
		apiBaseURL: cfg.API,
		apiKey:     cfg.APIKey,
		secret:     cfg.Secret,
		privateKey: privateKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		isTestnet:  cfg.IsTestnet,
		cachedInfoTTL: 2 * time.Second, // 默认缓存 2s，可根据需要调整
		// allMids 用于高频 mid price，缓存设为 1s
		cachedAllMidsTTL: 1 * time.Second,
	}, nil
}

// SetAgentManager sets the agent manager for this client to enable agent mode
func (c *Client) SetAgentManager(manager *AgentManager) {
	c.agentManager = manager
}

// SetUserAddress sets the user address for agent mode lookups
func (c *Client) SetUserAddress(userAddress string) {
	c.userAddress = userAddress
}

// VerifyUserHasAgent verifies that a user has an agent configured
func (c *Client) VerifyUserHasAgent(userAddress string) error {
	if c.agentManager == nil {
		return fmt.Errorf("agent manager not configured")
	}
	
	_, err := c.agentManager.GetAgent(userAddress)
	if err != nil {
		return fmt.Errorf("no agent found for user %s: %w", userAddress, err)
	}
	
	return nil
}

// PlaceOrder places a limit order on Hyperliquid.
// API Doc: https://hyperliquid.gitbook.io/hyperliquid-docs/for-developers/api/exchange-endpoint
func (c *Client) PlaceOrder(ctx context.Context, req OrderRequest) (OrderResponse, error) {
	// Hyperliquid 的 positionTpsl 触发单允许 size=0（表示对整仓生效）
	if req.IsTrigger {
		if req.Size < 0 {
			return OrderResponse{}, errors.New("invalid order: size must be >= 0")
		}
	} else {
		if req.Size <= 0 {
			return OrderResponse{}, errors.New("invalid order: size must be > 0")
		}
	}

	tif := string(req.Tif)
	if tif == "" {
		tif = string(TIF_GTC) // Default to GTC
	}

	// Format price and size as strings without scientific notation
	// Hyperliquid expects fixed decimal format, not scientific notation
	priceStr := formatDecimal(req.Price)
	var sizeStr string
	if req.Size == 0 {
		sizeStr = "0"
	} else {
		sizeStr = strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", req.Size), "0"), ".")
		if sizeStr == "" {
			sizeStr = "0"
		}
	}

	// Get the correct signing key (agent key or direct key)
	var signingKey *ecdsa.PrivateKey
	if c.agentManager != nil && c.userAddress != "" {
		// Try agent mode
		agentKey, err := c.agentManager.GetAgentPrivateKey(c.userAddress)
		if err == nil {
			signingKey = agentKey
			// 打印 agent 地址用于调试
			agentAddress := crypto.PubkeyToAddress(agentKey.PublicKey).Hex()
			log.Printf("DEBUG: Using agent key for signing, agent address: %s, user address: %s", agentAddress, c.userAddress)
		} else if c.privateKey != nil {
			// Fall back to direct key
			signingKey = c.privateKey
			directAddress := crypto.PubkeyToAddress(c.privateKey.PublicKey).Hex()
			log.Printf("DEBUG: Agent key not found (err: %v), using direct private key, address: %s", err, directAddress)
		} else {
			return OrderResponse{}, fmt.Errorf("agent key not found and no direct private key configured: %w", err)
		}
	} else if c.privateKey != nil {
		// Use direct private key
		signingKey = c.privateKey
		directAddress := crypto.PubkeyToAddress(c.privateKey.PublicKey).Hex()
		log.Printf("DEBUG: Using direct private key (no agent mode), address: %s", directAddress)
	} else {
		return OrderResponse{}, errors.New("no signing key available - configure HYPERLIQUID_PRIVATE_KEY or use agent mode")
	}

	if signingKey == nil {
		return OrderResponse{}, errors.New("signing key is nil after key selection")
	}

	order := Order{
		Asset:      req.Asset,
		IsBuy:      req.IsBuy,
		Price:      priceStr,
		Size:       sizeStr,
		ReduceOnly: req.ReduceOnly,
	}
	
	// 根据是否为触发单设置订单类型
	grouping := "na"
	if req.IsTrigger {
		// 止盈止损触发单统一使用 positionTpsl
		// 注意：normalTpsl 只用于主订单+止盈止损组合的场景（OrderWithTpSl）
		grouping = "positionTpsl"
		
		triggerPxStr := formatDecimal(req.TriggerPx)
		order.Type = OrderType{
			Trigger: &Trigger{
				TriggerPx: triggerPxStr,
				IsMarket:  req.IsTriggerMarket,
				TPSL:      req.IsTPSL, // "tp" 或 "sl"
			},
		}
	} else if tif == string(TIF_IOC) {
		// 市价单：使用 IOC + price=0 的方式
		order.Price = "0"
		order.Type = OrderType{
			Limit: &Limit{TIF: TimeInForce(tif)},
		}
	} else {
		// 普通限价单
		order.Type = OrderType{
			Limit: &Limit{TIF: TimeInForce(tif)},
		}
	}
	
	action := OrderAction{Type: "order", Grouping: grouping, Orders: []Order{order}}
	nonce := uint64(utils.Milliseconds())
	cryptoSigner, err := sign.CryptoSignerFromPrivateKey(signingKey)
	if err != nil {
		return OrderResponse{}, fmt.Errorf("failed to create crypto signer: %w", err)
	}
	log.Printf("DEBUG: Prepared order action: %+v", action)
	sig, err := sign.SignL1Action(action, nonce, cryptoSigner, nil, c.isTestnet)
	if err != nil {
		return OrderResponse{}, fmt.Errorf("failed to sign order action: %w", err)
	}
	// vaultAddress 字段必须存在(即使为 nil),这是 Hyperliquid API 的要求
	oreq := HyperliquidOrderRequest{
		Action:       action,
		Nonce:        nonce,
		Signature:    sig,
		VaultAddress: nil, // 对于普通用户账户，设置为 nil
	}
	log.Println("DEBUG: Prepared order request:", oreq)
	resp, err := c.doRequest(ctx, oreq)

	if err != nil {
		log.Println("err doRequest", err.Error())
		return resp, err
	}
	return resp, nil
}

// CancelOrders cancels multiple orders on Hyperliquid
func (c *Client) CancelOrders(ctx context.Context, cancels []CancelRequest) error {
	if len(cancels) == 0 {
		return nil
	}

	// Select signing key (agent mode preferred)
	var signingKey *ecdsa.PrivateKey
	if c.agentManager != nil && c.userAddress != "" {
		agentKey, err := c.agentManager.GetAgentPrivateKey(c.userAddress)
		if err == nil {
			signingKey = agentKey
			log.Printf("DEBUG: Using agent key for cancel signing")
		} else if c.privateKey != nil {
			signingKey = c.privateKey
			log.Printf("DEBUG: Agent key not found, using direct private key for cancel")
		} else {
			return fmt.Errorf("agent key not found and no direct private key configured: %w", err)
		}
	} else if c.privateKey != nil {
		signingKey = c.privateKey
		log.Printf("DEBUG: Using direct private key for cancel (no agent mode)")
	} else {
		return errors.New("no signing key available - configure HYPERLIQUID_PRIVATE_KEY or use agent mode")
	}

	if signingKey == nil {
		return errors.New("signing key is nil after selection")
	}

	// Build cancels payload via typed structs
	cancelsArr := make([]Cancel, 0, len(cancels))
	for _, cReq := range cancels {
		cancel := Cancel{Asset: cReq.Asset}
		if cReq.OrderID != 0 {
			cancel.OrderID = cReq.OrderID
		}
		// if cReq.Cloid != "" {
		// 	cancel.Cloid = cReq.Cloid
		// }
		cancelsArr = append(cancelsArr, cancel)
	}

	action := CancelAction{Cancels: cancelsArr, Type: "cancel"}

	nonce := uint64(utils.Milliseconds())

	cryptoSigner, err := sign.CryptoSignerFromPrivateKey(signingKey)
	if err != nil {
		return fmt.Errorf("failed to create crypto signer: %w", err)
	}
	log.Printf("DEBUG: Prepared cancel action: %+v", action)
	sig, err := sign.SignL1Action(action, nonce, cryptoSigner, nil, c.isTestnet)
	if err != nil {
		return fmt.Errorf("failed to sign cancel action: %w", err)
	}

	// Prepare request payload - vaultAddress 必须存在
	payload := CancelRequestPayload{
		Action:       action,
		Nonce:        nonce,
		Signature:    sig,
		VaultAddress: nil, // 对于普通用户账户，设置为 nil
	}
	_, err = c.doRequest(ctx, payload)
	if err != nil {
		return err
	}

	return nil
}

// doRequest sends a signed request to Hyperliquid exchange endpoint.
func (c *Client) doRequest(ctx context.Context, payload any) (OrderResponse, error) {
	eeResp := OrderResponse{}
	body, err := json.Marshal(payload)
	if err != nil {
		log.Println("err Marshal", err.Error())
		return eeResp, err
	}
	log.Println("DEBUG: Sending request body to Hyperliquid:", string(body))
	path := c.apiBaseURL + "/exchange"

	req, err := http.NewRequestWithContext(ctx, "POST", path, bytes.NewReader(body))
	if err != nil {
		log.Println("err NewRequestWithContext", err.Error())
		return eeResp, err
	}

	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Println("err Do", err.Error())
		return eeResp, err
	}

	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		log.Printf("err Do StatusCode: %d", resp.StatusCode)
		return eeResp, fmt.Errorf("%s failed; type: %s; http status code: %d; body: %s", path, c.getTypeFromBody(body), resp.StatusCode, string(body))
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("err ReadAll", err.Error())
		return eeResp, err
	}

	if err := json.Unmarshal(raw, &eeResp); err != nil {
		log.Println("err Unmarshal", err.Error())
		return eeResp, err
	}

	if eeResp.Status != "ok" {
		log.Printf("err Do Status not ok: %s", eeResp.Status)
		return eeResp, fmt.Errorf("%s failed; type: %s; api status: %s; error: %v; body: %s", path, c.getTypeFromBody(body), eeResp.Status, eeResp.Response, string(raw))
	}

	return eeResp, nil
}

func (c *Client) getTypeFromBody(body []byte) string {
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return ""
	}

	action, ok := result["action"].(map[string]interface{})
	if !ok {
		return ""
	}

	typeVal, ok := action["type"].(string)
	if !ok {
		return ""
	}

	return typeVal
}

// formatDecimal formats a float64 as a string without scientific notation
// and removes trailing zeros. This matches Hyperliquid's expected format.
func formatDecimal(f float64) string {
	// Use %f to avoid scientific notation, then remove trailing zeros
	s := fmt.Sprintf("%.1f", f)
	// Remove trailing zeros and decimal point if not needed
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

// doInfoRequest is a helper method to make requests to the /info endpoint
// It handles the common HTTP logic for all info requests
func (c *Client) doInfoRequest(ctx context.Context, payload map[string]interface{}, result interface{}) error {
	// Basic caching for metaAndAssetCtxs to reduce request frequency and avoid 429
	// payload may contain {"type":"metaAndAssetCtxs"} or others
	pType, _ := payload["type"].(string)

	// Cache handling for allMids only (we no longer cache metaAndAssetCtxs here)
	if pType == "allMids" {
		c.infoCacheMu.Lock()
		if time.Since(c.cachedAllMidsAt) < c.cachedAllMidsTTL && c.cachedAllMids != nil {
			b := c.cachedAllMids
			c.infoCacheMu.Unlock()
			if err := json.Unmarshal(b, result); err != nil {
				return fmt.Errorf("failed to unmarshal cached allMids response: %w", err)
			}
			return nil
		}
		c.infoCacheMu.Unlock()
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	path := c.apiBaseURL + "/info"
	req, err := http.NewRequestWithContext(ctx, "POST", path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	// Send request with simple retry-on-429 backoff
	var resp *http.Response
	var raw []byte
	var attemptErr error
	for attempt := 0; attempt < 4; attempt++ {
		resp, attemptErr = c.httpClient.Do(req)
		if attemptErr != nil {
			return fmt.Errorf("failed to send request: %w", attemptErr)
		}
		defer resp.Body.Close()

		if resp.StatusCode == 200 {
			raw, attemptErr = io.ReadAll(resp.Body)
			if attemptErr != nil {
				return fmt.Errorf("failed to read response: %w", attemptErr)
			}
			break
		}

		if resp.StatusCode == 429 {
			// Rate limited — wait with exponential backoff + jitter and retry
			backoff := time.Duration(200*(1<<attempt)) * time.Millisecond
			if backoff > 2*time.Second {
				backoff = 2 * time.Second
			}
			// small jitter
			jitter := time.Duration((attempt*37)%73) * time.Millisecond
			time.Sleep(backoff + jitter)
			// try again
			continue
		}

		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Cache allMids responses
	if pType == "allMids" {
		c.infoCacheMu.Lock()
		c.cachedAllMids = make([]byte, len(raw))
		copy(c.cachedAllMids, raw)
		c.cachedAllMidsAt = time.Now()
		c.infoCacheMu.Unlock()
	}

	if err := json.Unmarshal(raw, result); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}

// GetOrderBook retrieves the order book for a specific asset
func (c *Client) GetOrderBook(ctx context.Context, asset string) (*OrderBook, error) {
	// Prepare request to /info endpoint
	payload := map[string]interface{}{
		"type": "l2Book",
		"coin": asset,
	}

	// Parse Hyperliquid L2 book response
	var hlBook struct {
		Levels [][]struct {
			Px string `json:"px"`
			Sz string `json:"sz"`
			N  int    `json:"n"`
		} `json:"levels"`
	}

	if err := c.doInfoRequest(ctx, payload, &hlBook); err != nil {
		return nil, err
	}

	if len(hlBook.Levels) < 2 {
		return nil, fmt.Errorf("invalid order book response: missing bid or ask levels")
	}

	// Convert to OrderBook format
	orderBook := &OrderBook{
		Asset: asset,
		Bids:  make([]OrderBookLevel, 0),
		Asks:  make([]OrderBookLevel, 0),
	}

	// Bids are in levels[0]
	for _, level := range hlBook.Levels[0] {
		price := parseFloat(level.Px)
		size := parseFloat(level.Sz)
		orderBook.Bids = append(orderBook.Bids, OrderBookLevel{
			Price: price,
			Size:  size,
		})
	}

	// Asks are in levels[1]
	for _, level := range hlBook.Levels[1] {
		price := parseFloat(level.Px)
		size := parseFloat(level.Sz)
		orderBook.Asks = append(orderBook.Asks, OrderBookLevel{
			Price: price,
			Size:  size,
		})
	}

	return orderBook, nil
}

// GetMarketPrice retrieves the current market price for a specific asset
func (c *Client) GetMarketPrice(ctx context.Context, asset string) (*MarketPrice, error) {
	// Use the lightweight allMids endpoint to get mid prices map
	payload := map[string]interface{}{
		"type": "allMids",
	}

	var allMids map[string]string
	if err := c.doInfoRequest(ctx, payload, &allMids); err != nil {
		return nil, err
	}

	priceStr, ok := allMids[asset]
	if !ok {
		return nil, fmt.Errorf("coin %s not found in allMids response", asset)
	}

	midPrice := parseFloat(priceStr)
	if midPrice <= 0 {
		return nil, fmt.Errorf("invalid mid price for %s: %s", asset, priceStr)
	}

	return &MarketPrice{
		Asset: asset,
		Price: midPrice,
		Time:  time.Now().Unix(),
	}, nil
}

// GetMidPrice retrieves the current mid price for a specific asset
// Mid price = (best_bid + best_ask) / 2
func (c *Client) GetMidPrice(ctx context.Context, assetIndex int) (float64, error) {
	// Get metadata to find coin name by asset index
	metaPayload := map[string]interface{}{
		"type": "meta",
	}

	// Parse meta response: {"universe": [{"name": "BTC", ...}, {"name": "ETH", ...}]}
	var metaData struct {
		Universe []struct {
			Name string `json:"name"`
		} `json:"universe"`
	}

	if err := c.doInfoRequest(ctx, metaPayload, &metaData); err != nil {
		return 0, err
	}

	if len(metaData.Universe) <= assetIndex {
		return 0, fmt.Errorf("invalid asset index: %d", assetIndex)
	}

	coinName := metaData.Universe[assetIndex].Name

	// Get all mid prices using allMids endpoint
	payload := map[string]interface{}{
		"type": "allMids",
	}

	// Parse allMids response - returns map[coin]price
	// Example: {"APE": "4.33245", "ARB": "1.21695", "BTC": "45000.0"}
	var allMids map[string]string

	if err := c.doInfoRequest(ctx, payload, &allMids); err != nil {
		return 0, err
	}

	// Get the mid price for the requested coin
	priceStr, ok := allMids[coinName]
	if !ok {
		return 0, fmt.Errorf("coin %s not found in allMids response", coinName)
	}

	midPrice := parseFloat(priceStr)
	if midPrice <= 0 {
		return 0, fmt.Errorf("invalid price for coin %s: %s", coinName, priceStr)
	}

	return midPrice, nil
}

// GetClearinghouseState retrieves the user's account state including margin and positions
func (c *Client) GetClearinghouseState(ctx context.Context, userAddress string) (*ClearinghouseState, error) {
	payload := map[string]interface{}{
		"type": "clearinghouseState",
		"user": userAddress,
	}

	var state ClearinghouseState
	if err := c.doInfoRequest(ctx, payload, &state); err != nil {
		return nil, err
	}

	return &state, nil
}

// GetOpenOrders 获取用户未结订单（Hyperliquid /info type=openOrders）
func (c *Client) GetOpenOrders(ctx context.Context, userAddress string) ([]OpenOrder, error) {
	payload := map[string]interface{}{
		"type": "openOrders",
		"user": userAddress,
	}

	var orders []OpenOrder
	if err := c.doInfoRequest(ctx, payload, &orders); err != nil {
		return nil, err
	}

	return orders, nil
}

// GetHistoricalOrders fetches historical orders for a user
func (c *Client) GetHistoricalOrders(ctx context.Context, userAddress string, coin string) ([]map[string]interface{}, error) {
	payload := map[string]interface{}{
		"type": "historicalOrders",
		"user": userAddress,
	}
	if coin != "" {
		payload["coin"] = coin
	}

	var orders []map[string]interface{}
	if err := c.doInfoRequest(ctx, payload, &orders); err != nil {
		return nil, err
	}

	return orders, nil
}

// GetOrderStatus fetches the status of a specific order by OID
func (c *Client) GetOrderStatus(ctx context.Context, userAddress string, oid uint64) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"type": "orderStatus",
		"user": userAddress,
		"oid":  oid,
	}

	var result map[string]interface{}
	if err := c.doInfoRequest(ctx, payload, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// parseFloat converts a string to float64, returns 0 on error
func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

var _ Exchange = (*Client)(nil)
