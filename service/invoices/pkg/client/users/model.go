package users

import (
	"time"

	"github.com/Rhymond/go-money"
)

type Investor struct {
	ID        string       `json:"id"`
	CreatedAt time.Time    `json:"create_time"`
	Version   int64        `json:"version"`
	UserID    string       `json:"user_name"`
	Balance   *money.Money `json:"balance"`
}

type Issuer struct {
	ID        string       `json:"id"`
	CreatedAt time.Time    `json:"create_time"`
	Version   int64        `json:"version"`
	UserID    string       `json:"user_name"`
	Balance   *money.Money `json:"balance"`
}
