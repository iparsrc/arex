package investors

import (
	"context"

	"github.com/parsaakbari1209/arex/service/users/pkg/model"
)

type Repository interface {
	GetInvestor(ctx context.Context, id string) (model.Investor, error)
	CreateInvestor(ctx context.Context, in model.Investor) (model.Investor, error)
	UpdateInvestor(ctx context.Context, in model.Investor) (model.Investor, error)
	DeleteInvestor(ctx context.Context, id string) (model.Investor, error)
}
