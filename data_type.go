package hyperliquid_client

// TimeInForce options.
type TimeInForce string

const (
	TIF_GTC TimeInForce = "Gtc"
	TIF_IOC TimeInForce = "Ioc"
	TIF_Alo TimeInForce = "Alo"
)

// Limit 类型
type Limit struct {
	TIF TimeInForce `json:"tif" msgpack:"tif"`
}

// Trigger 触发单类型（止盈止损）
type Trigger struct {
	IsMarket  bool   `json:"isMarket" msgpack:"isMarket"`   // true=市价触发，false=限价触发
	TriggerPx string `json:"triggerPx" msgpack:"triggerPx"` // 触发价格
	TPSL      string `json:"tpsl" msgpack:"tpsl"`           // "tp" 或 "sl"
}

// 订单类型（支持 limit 和trigger，两者互斥）
type OrderType struct {
	Limit   *Limit   `json:"limit,omitempty" msgpack:"limit,omitempty"`
	Trigger *Trigger `json:"trigger,omitempty" msgpack:"trigger,omitempty"` // 止盈止损触发单
}

// 单个订单
type Order struct {
	Asset      int       `json:"a" msgpack:"a"` // 资产 ID
	IsBuy      bool      `json:"b" msgpack:"b"` // true=买，false=卖
	Price      string    `json:"p" msgpack:"p"` // 价格
	Size       string    `json:"s" msgpack:"s"` // 数量
	ReduceOnly bool      `json:"r" msgpack:"r"` // reduceOnly
	Type       OrderType `json:"t" msgpack:"t"` // 订单类型
}

// 整体 action
type OrderAction struct {
	Type     string       `json:"type" msgpack:"type"`
	Orders   []Order      `json:"orders" msgpack:"orders"`
	Grouping string       `json:"grouping" msgpack:"grouping"`
}

// HyperliquidOrderRequest wraps OrderAction + signature for /exchange request.
type HyperliquidOrderRequest struct {
	Action       OrderAction `json:"action"`
	Nonce        uint64      `json:"nonce"`
	Signature    interface{} `json:"signature"`
	VaultAddress *string     `json:"vaultAddress"` // 必须包含，即使为 nil (Python SDK 总是发送此字段)
	// Builder  *Builder `json:"builder,omitempty"` // 如需额外手续费地址，可以再加 Builder 结构体
	ExpiresAfter *uint64 `json:"expiresAfter,omitempty"` // ms since epoch
}

// Cancel identifies a single cancel instruction for Hyperliquid
type Cancel struct {
	Asset   int    `json:"a" msgpack:"a"`
	OrderID uint64 `json:"o,omitempty" msgpack:"o,omitempty"`
	Cloid   string `json:"c,omitempty" msgpack:"c,omitempty"`
}

// CancelAction bundles cancel instructions into an action payload
type CancelAction struct {
	Type    string   `json:"type" msgpack:"type"`
	Cancels []Cancel `json:"cancels" msgpack:"cancels"`
}

type CancelRequestPayload struct {
	Action       CancelAction `json:"action"`
	Nonce        uint64       `json:"nonce"`
	Signature    interface{}  `json:"signature"`
	VaultAddress *string      `json:"vaultAddress"` // 必须包含，即使为 nil
	ExpiresAfter *uint64      `json:"expiresAfter,omitempty"`
}

type ExchangeEndpointResponse struct {
	Status   string      `json:"status"`
	Response interface{} `json:"response"`
}

// ClearinghouseState represents user's account state
type ClearinghouseState struct {
	MarginSummary struct {
		AccountValue    string `json:"accountValue"`
		TotalNtlPos     string `json:"totalNtlPos"`
		TotalRawUsd     string `json:"totalRawUsd"`
		TotalMarginUsed string `json:"totalMarginUsed"`
	} `json:"marginSummary"`
	CrossMarginSummary struct {
		AccountValue    string `json:"accountValue"`
		TotalNtlPos     string `json:"totalNtlPos"`
		TotalRawUsd     string `json:"totalRawUsd"`
		TotalMarginUsed string `json:"totalMarginUsed"`
	} `json:"crossMarginSummary"`
	CrossMaintenanceMarginUsed string `json:"crossMaintenanceMarginUsed"`
	Withdrawable               string `json:"withdrawable"`
	AssetPositions             []struct {
		Type     string `json:"type"`
		Position struct {
			Coin           string      `json:"coin"`
			Szi            string      `json:"szi"`
			Leverage       interface{} `json:"leverage"`
			EntryPx        string      `json:"entryPx"`
			PositionValue  string      `json:"positionValue"`
			UnrealizedPnl  string      `json:"unrealizedPnl"`
			ReturnOnEquity string      `json:"returnOnEquity"`
			LiquidationPx  string      `json:"liquidationPx"`
			MarginUsed     string      `json:"marginUsed"`
			MaxLeverage    int         `json:"maxLeverage"`
			CumFunding     interface{} `json:"cumFunding"`
		} `json:"position"`
	} `json:"assetPositions"`
	Time int64 `json:"time"`
}

// OpenOrder 表示 Hyperliquid 未结订单（/info type=openOrders）
type OpenOrder struct {
	Coin       string `json:"coin"`       // token名称
	Side       string `json:"side"`       // "B" 做多 or "A" 做空
	LimitPx    string `json:"limitPx"`    // 限价挂单价格（对于触发单是执行价格/保护价）
	TriggerPx  string `json:"triggerPx"`  // 触发价格（仅触发单有此字段）
	Sz         string `json:"sz"`         // size 未成交数量
	Oid        int64  `json:"oid"`        // 挂单ID
	Timestamp  int64  `json:"timestamp"`  // 挂单时间
	OrigSz     string `json:"origSz"`     // origSz 原始数量
	ReduceOnly bool   `json:"reduceOnly"` // 是否为减仓单（止盈止损）
}
