package model

import "time"

type Bid struct {
	ID         string    `json:"name"`
	CreatedAt  time.Time `json:"create_time"`
	InvoiceID  string    `json:"invoice_name"`
	InvestorID string    `json:"investor_name"`
}
