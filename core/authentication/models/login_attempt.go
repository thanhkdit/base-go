package models

type LoginAttempt struct {
	Key    string `json:"key"`
	Amount int    `json:"amount"`
}
