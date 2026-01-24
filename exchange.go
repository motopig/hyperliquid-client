package hyperliquid_client

import "context"

// OrderBookLevel represents a single level in the order book (price and size)
type OrderBookLevel struct {
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

// OrderBook represents the order book snapshot
type OrderBook struct {
	Asset string           `json:"asset"`
	Bids  []OrderBookLevel `json:"bids"` // Buy orders, sorted by price descending
	Asks  []OrderBookLevel `json:"asks"` // Sell orders, sorted by price ascending
}

// MarketPrice represents current market price information
type MarketPrice struct {
	Asset string  `json:"asset"`
	Price float64 `json:"price"`
	Time  int64   `json:"time"`
}

// OrderSide defines buy/sell side.
type OrderSide string

const (
	SideBuy  OrderSide = "buy"
	SideSell OrderSide = "sell"
)

// OrderRequest captures a minimal perps order request for external use.
type OrderRequest struct {
	Asset       int         // Hyperliquid asset index
	Symbol      string      // Symbol name (for non-HL exchanges)
	Size        float64     // Order size
	Price       float64     // Order price
	IsBuy       bool        // Buy or sell
	ReduceOnly  bool        // Reduce only flag
	Side        OrderSide   // Legacy side field
	Tif         TimeInForce // Time in force (Gtc/Alo/Ioc)
	Cloid       string      // Client order ID (optional, hex string)
	IsTrigger   bool        // 是否为触发单（止盈止损）
	TriggerPx   float64     // 触发价格
	IsTPSL      string      // "tp" 或 "sl"，仅触发单使用
	IsTriggerMarket bool    // 触发后是否市价执行
}

// OrderResponse wraps exchange result data.
type OrderResponse struct {
	Status   string      `json:"status"`
	Response interface{} `json:"response"`
}

// CancelRequest identifies order(s) to cancel.
type CancelRequest struct {
	Asset   int    // Asset index
	OrderID uint64 // Order ID
	Cloid   string // Or client order ID
}

// Exchange exposes unified methods for trading operations.
type Exchange interface {
	PlaceOrder(ctx context.Context, req OrderRequest) (OrderResponse, error)
	CancelOrders(ctx context.Context, cancels []CancelRequest) error
	GetOrderBook(ctx context.Context, asset string) (*OrderBook, error)
	GetMarketPrice(ctx context.Context, asset string) (*MarketPrice, error)
}
