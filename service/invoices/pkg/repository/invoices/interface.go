package invoices

import (
	"context"

	"github.com/parsaakbari1209/arex/service/invoices/pkg/model"
)

type Repository interface {
	GetInvoice(ctx context.Context, id string) (model.Invoice, error)
	CreateInvoice(ctx context.Context, in model.Invoice) (model.Invoice, error)
	UpdateInvoice(ctx context.Context, in model.Invoice) (model.Invoice, error)
	DeleteInvoice(ctx context.Context, id string) (model.Invoice, error)
}
