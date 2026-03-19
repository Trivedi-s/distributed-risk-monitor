package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// In-memory store (swap for DynamoDB later)
var (
	store   = map[string]Transaction{}
	storeMu sync.RWMutex
)

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// POST /transactions
func submitTransaction(w http.ResponseWriter, r *http.Request) {
	var tx Transaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{Success: false, Message: "invalid request body"})
		return
	}

	// Validate direction
	if tx.Direction != "BUY" && tx.Direction != "SELL" {
		writeJSON(w, http.StatusBadRequest, APIResponse{Success: false, Message: "direction must be BUY or SELL"})
		return
	}

	tx.TransactionID = uuid.New().String()
	tx.Timestamp = time.Now().UTC()

	storeMu.Lock()
	store[tx.TransactionID] = tx
	storeMu.Unlock()

	// TODO Week 2: publish to SNS here

	writeJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "transaction received",
		Data:    tx,
	})
}

// GET /transactions/{id}
func getTransaction(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/transactions/")

	storeMu.RLock()
	tx, ok := store[id]
	storeMu.RUnlock()

	if !ok {
		writeJSON(w, http.StatusNotFound, APIResponse{Success: false, Message: "transaction not found"})
		return
	}
	writeJSON(w, http.StatusOK, APIResponse{Success: true, Message: "ok", Data: tx})
}

// GET /transactions
func listTransactions(w http.ResponseWriter, r *http.Request) {
	storeMu.RLock()
	txs := make([]Transaction, 0, len(store))
	for _, tx := range store {
		txs = append(txs, tx)
	}
	storeMu.RUnlock()

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: fmt.Sprintf("%d transactions", len(txs)),
		Data:    txs,
	})
}

// Router — dispatches /transactions and /transactions/{id}
func transactionRouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")
	switch {
	case path == "/transactions" && r.Method == http.MethodPost:
		submitTransaction(w, r)
	case path == "/transactions" && r.Method == http.MethodGet:
		listTransactions(w, r)
	case strings.HasPrefix(path, "/transactions/") && r.Method == http.MethodGet:
		getTransaction(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{Success: false, Message: "method not allowed"})
	}
}
