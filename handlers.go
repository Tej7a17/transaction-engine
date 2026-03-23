package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	Pin        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

func transactionHandler(w http.ResponseWriter, r *http.Request) {
	var req TransactionRequest
	json.NewDecoder(r.Body).Decode(&req)

	card, exists := cards[req.CardNumber]
	if !exists {
		http.Error(w, "Invalid card", http.StatusBadRequest)
		return
	}

	if card.Status != "ACTIVE" {
		http.Error(w, "Card blocked", http.StatusBadRequest)
		return
	}

	if card.PinHash != hashPIN(req.Pin) {
		http.Error(w, "Invalid PIN", http.StatusUnauthorized)
		return
	}

	if req.Amount <= 0 {
		http.Error(w, "Invalid amount", http.StatusBadRequest)
		return
	}

	if req.Type == "withdraw" {
		if card.Balance < req.Amount {
			http.Error(w, "Insufficient balance", http.StatusBadRequest)
			return
		}
		card.Balance -= req.Amount
	} else if req.Type == "topup" {
		card.Balance += req.Amount
	}

	tx := Transaction{
		TransactionID: uuid.New().String(),
		CardNumber:    req.CardNumber,
		Type:          req.Type,
		Amount:        req.Amount,
		Status:        "SUCCESS",
		Timestamp:     time.Now().String(),
	}

	transactions = append(transactions, tx)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "SUCCESS",
		"balance": card.Balance,
	})
}

func balanceHandler(w http.ResponseWriter, r *http.Request) {
	cardNumber := r.URL.Path[len("/api/card/balance/"):]
	card := cards[cardNumber]

	json.NewEncoder(w).Encode(map[string]interface{}{
		"balance": card.Balance,
	})
}

func transactionsHandler(w http.ResponseWriter, r *http.Request) {
	cardNumber := r.URL.Path[len("/api/card/transactions/"):]
	var result []Transaction

	for _, tx := range transactions {
		if tx.CardNumber == cardNumber {
			result = append(result, tx)
		}
	}

	json.NewEncoder(w).Encode(result)
}
