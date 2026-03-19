package main

import "time"

type Transaction struct {
	TransactionID string    `json:"transaction_id"`
	TraderID      string    `json:"trader_id"`
	Asset         string    `json:"asset"`
	Quantity      float64   `json:"quantity"`
	Price         float64   `json:"price"`
	Direction     string    `json:"direction"`
	Timestamp     time.Time `json:"timestamp"`
}

func (t Transaction) NotionalValue() float64 {
	return t.Quantity * t.Price
}

type FraudCheckResult struct {
	TransactionID string  `json:"transaction_id"`
	IsFraudulent  bool    `json:"is_fraudulent"`
	Reason        string  `json:"reason,omitempty"`
	Confidence    float64 `json:"confidence"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
