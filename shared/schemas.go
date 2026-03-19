package shared

import (
	"time"
)

// Transaction submitted by a trader
type Transaction struct {
	TransactionID string    `json:"transaction_id"`
	TraderID      string    `json:"trader_id"`
	Asset         string    `json:"asset"` // e.g. "AAPL", "BTC-USD"
	Quantity      float64   `json:"quantity"`
	Price         float64   `json:"price"`
	Direction     string    `json:"direction"` // "BUY" or "SELL"
	Timestamp     time.Time `json:"timestamp"`
}

func (t Transaction) NotionalValue() float64 {
	return t.Quantity * t.Price
}

// FraudCheckResult returned by the fraud service
type FraudCheckResult struct {
	TransactionID string  `json:"transaction_id"`
	IsFraudulent  bool    `json:"is_fraudulent"`
	Reason        string  `json:"reason,omitempty"` // e.g. "velocity breach"
	Confidence    float64 `json:"confidence"`       // 0.0 – 1.0
}

// RiskCheckResult returned by the risk service
type RiskCheckResult struct {
	TransactionID   string  `json:"transaction_id"`
	Approved        bool    `json:"approved"`
	CurrentExposure float64 `json:"current_exposure"`
	Limit           float64 `json:"limit"`
	Reason          string  `json:"reason,omitempty"` // e.g. "exposure limit exceeded"
}

// ComplianceCheckResult returned by the compliance service
type ComplianceCheckResult struct {
	TransactionID string   `json:"transaction_id"`
	Compliant     bool     `json:"compliant"`
	Flags         []string `json:"flags,omitempty"` // e.g. ["large_notional"]
}

// APIResponse is a generic wrapper for all HTTP responses
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
