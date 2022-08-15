package model

import (
	"time"

	"github.com/Rhymond/go-money"
)

type Invoice struct {
	ID         string      `json:"name"`
	CreatedAt  time.Time   `json:"create_time"`
	Status     Status      `json:"status"`
	IssuerID   string      `json:"issuer_name"`
	InvestorID string      `json:"investor_name"`
	Value      money.Money `json:"value"`
}

type Status int32

const (
	StatusUnspecified Status = iota
	StatusOpen
	StatusLocked
	StatusConfirmed
	StatusComplete
	StatusCanceled
)
