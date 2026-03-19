package main

import (
	"encoding/json"
	"net/http"
)

// Hardcoded rules — Dhyan will replace with DynamoDB patterns later
const maxNotionalValue = 100000.0 // flag anything over $100k

var knownBadTraders = map[string]bool{
	"bad_actor_1": true,
	"bad_actor_2": true,
}

func checkFraud(tx Transaction) FraudCheckResult {
	// Rule 1: known bad trader ID
	if knownBadTraders[tx.TraderID] {
		return FraudCheckResult{
			TransactionID: tx.TransactionID,
			IsFraudulent:  true,
			Reason:        "known fraudulent trader",
			Confidence:    1.0,
		}
	}

	// Rule 2: notional value exceeds threshold
	if tx.NotionalValue() > maxNotionalValue {
		return FraudCheckResult{
			TransactionID: tx.TransactionID,
			IsFraudulent:  true,
			Reason:        "notional value exceeds limit",
			Confidence:    0.9,
		}
	}

	// Rule 3: invalid direction
	if tx.Direction != "BUY" && tx.Direction != "SELL" {
		return FraudCheckResult{
			TransactionID: tx.TransactionID,
			IsFraudulent:  true,
			Reason:        "invalid transaction direction",
			Confidence:    1.0,
		}
	}

	return FraudCheckResult{
		TransactionID: tx.TransactionID,
		IsFraudulent:  false,
		Confidence:    1.0,
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// POST /fraud/check
func handleFraudCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{Success: false, Message: "method not allowed"})
		return
	}

	var tx Transaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{Success: false, Message: "invalid request body"})
		return
	}

	result := checkFraud(tx)

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "fraud check complete",
		Data:    result,
	})
}

// GET /fraud/health
func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, APIResponse{Success: true, Message: "fraud service is up"})
}
