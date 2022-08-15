package invoices

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Rhymond/go-money"
	"github.com/gofrs/uuid"
	"github.com/uptrace/bun"

	"github.com/parsaakbari1209/arex/service/invoices/pkg/model"
)

var (
	ErrInvoiceNotFound = errors.New("invoice not found")
)

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r repository) GetInvoice(ctx context.Context, id string) (model.Invoice, error) {
	var out invoice

	err := r.db.
		NewSelect().
		Model(&out).
		Where("id = ?", id).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Invoice{}, ErrInvoiceNotFound
		}

		return model.Invoice{}, err
	}

	return convertToModel(out), nil
}

func (r repository) CreateInvoice(ctx context.Context, in model.Invoice) (model.Invoice, error) {
	out := convertFromModel(in)

	_, err := r.db.
		NewInsert().
		Model(&out).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Invoice{}, err
	}

	return convertToModel(out), nil
}

func (r repository) UpdateInvoice(ctx context.Context, in model.Invoice) (model.Invoice, error) {
	out := convertFromModel(in)

	result, err := r.db.
		NewUpdate().
		Model(&out).
		OmitZero().
		Where("id = ?", in.ID).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Invoice{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.Invoice{}, err
	}

	if rowsEffected == 0 {
		return model.Invoice{}, ErrInvoiceNotFound
	}

	return convertToModel(out), nil
}

func (r repository) DeleteInvoice(ctx context.Context, id string) (model.Invoice, error) {
	var out invoice

	result, err := r.db.
		NewDelete().
		Model(&out).
		Where("id = ?", id).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Invoice{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.Invoice{}, err
	}

	if rowsEffected == 0 {
		return model.Invoice{}, ErrInvoiceNotFound
	}

	return convertToModel(out), nil
}

type invoice struct {
	bun.BaseModel `bun:"invoices"`

	ID         uuid.UUID `bun:",pk,default:gen_random_uuid()"`
	CreatedAt  time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	Status     string    `bun:",nullzero,notnull,default:'OPEN'"`
	IssuerID   uuid.UUID `bun:",notnull"`
	InvestorID uuid.UUID `bun:",notnull"`
	Value      int64     `bun:",notnull"`
}

func convertFromModel(in model.Invoice) invoice {
	statusFromModel := map[model.Status]string{
		model.StatusOpen:      "OPEN",
		model.StatusConfirmed: "CONFIRMED",
		model.StatusLocked:    "LOCKED",
		model.StatusComplete:  "COMPLETE",
		model.StatusCanceled:  "CANCELED",
	}

	return invoice{
		Status:     statusFromModel[in.Status],
		IssuerID:   uuid.FromStringOrNil(in.IssuerID),
		InvestorID: uuid.FromStringOrNil(in.InvestorID),
		Value:      in.Value.Amount(),
	}
}

func convertToModel(in invoice) model.Invoice {
	statusToModel := map[string]model.Status{
		"OPEN":      model.StatusOpen,
		"LOCKED":    model.StatusLocked,
		"CONFIRMED": model.StatusConfirmed,
		"COMPLETE":  model.StatusComplete,
		"CANCELED":  model.StatusCanceled,
	}

	return model.Invoice{
		ID:         in.ID.String(),
		CreatedAt:  in.CreatedAt,
		Status:     statusToModel[in.Status],
		IssuerID:   in.IssuerID.String(),
		InvestorID: in.InvestorID.String(),
		Value:      *money.New(in.Value, "USD"),
	}
}
