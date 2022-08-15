package users

import (
	"context"
)

type Client interface {
	// Investor
	GetInvestor(ctx context.Context, id string) (Investor, error)
	UpdateInvestor(ctx context.Context, in Investor) (Investor, error)

	// Issuer
	GetIssuer(ctx context.Context, id string) (Issuer, error)
	UpdateIssuer(ctx context.Context, in Issuer) (Issuer, error)
}
