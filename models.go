package main

type Card struct {
	CardNumber string
	CardHolder string
	PinHash    string
	Balance    float64
	Status     string
}

type Transaction struct {
	TransactionID string
	CardNumber    string
	Type          string
	Amount        float64
	Status        string
	Timestamp     string
}
