package main

import (
	"net/http"
)

func main() {

	cards["4123456789012345"] = &Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PinHash:    hashPIN("1234"),
		Balance:    1000,
		Status:     "ACTIVE",
	}

	http.HandleFunc("/api/transaction", transactionHandler)
	http.HandleFunc("/api/card/balance/", balanceHandler)
	http.HandleFunc("/api/card/transactions/", transactionsHandler)

	http.ListenAndServe(":8080", nil)
}
