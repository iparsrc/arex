package issuers

import (
	"context"

	"github.com/parsaakbari1209/arex/service/users/pkg/model"
)

type Repository interface {
	GetIssuer(ctx context.Context, id string) (model.Issuer, error)
	CreateIssuer(ctx context.Context, in model.Issuer) (model.Issuer, error)
	UpdateIssuer(ctx context.Context, in model.Issuer) (model.Issuer, error)
	DeleteIssuer(ctx context.Context, id string) (model.Issuer, error)
}
