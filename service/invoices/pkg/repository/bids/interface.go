package bids

import (
	"context"

	"github.com/parsaakbari1209/arex/service/invoices/pkg/model"
)

type Repository interface {
	GetBid(ctx context.Context, id string) (model.Bid, error)
	CreateBid(ctx context.Context, in model.Bid) (model.Bid, error)
	UpdateBid(ctx context.Context, in model.Bid) (model.Bid, error)
	DeleteBid(ctx context.Context, id string) (model.Bid, error)
}
