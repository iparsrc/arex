package bids

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gofrs/uuid"
	"github.com/uptrace/bun"

	"github.com/parsaakbari1209/arex/service/invoices/pkg/model"
)

var (
	ErrBidNotFound = errors.New("bid not found")
)

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r repository) GetBid(ctx context.Context, id string) (model.Bid, error) {
	var out bid

	err := r.db.
		NewSelect().
		Model(&out).
		Where("id = ?", id).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Bid{}, ErrBidNotFound
		}

		return model.Bid{}, err
	}

	return convertToModel(out), nil
}

func (r repository) CreateBid(ctx context.Context, in model.Bid) (model.Bid, error) {
	out := convertFromModel(in)

	_, err := r.db.
		NewInsert().
		Model(&out).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Bid{}, err
	}

	return convertToModel(out), nil
}

func (r repository) UpdateBid(ctx context.Context, in model.Bid) (model.Bid, error) {
	out := convertFromModel(in)

	result, err := r.db.
		NewUpdate().
		Model(&out).
		OmitZero().
		Where("id = ?", in.ID).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Bid{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.Bid{}, err
	}

	if rowsEffected == 0 {
		return model.Bid{}, ErrBidNotFound
	}

	return convertToModel(out), nil
}

func (r repository) DeleteBid(ctx context.Context, id string) (model.Bid, error) {
	var out bid

	result, err := r.db.
		NewDelete().
		Model(&out).
		Where("id = ?", id).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Bid{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.Bid{}, err
	}

	if rowsEffected == 0 {
		return model.Bid{}, ErrBidNotFound
	}

	return convertToModel(out), nil
}

type bid struct {
	bun.BaseModel `bun:"bids"`

	ID         uuid.UUID `bun:",pk,default:gen_random_uuid()"`
	CreatedAt  time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	InvoiceID  uuid.UUID `bun:",notnull"`
	InvestorID uuid.UUID `bun:",notnull"`
}

func convertFromModel(in model.Bid) bid {
	return bid{
		InvoiceID:  uuid.FromStringOrNil(in.InvoiceID),
		InvestorID: uuid.FromStringOrNil(in.InvestorID),
	}
}

func convertToModel(in bid) model.Bid {
	return model.Bid{
		ID:         in.ID.String(),
		CreatedAt:  in.CreatedAt,
		InvoiceID:  in.InvoiceID.String(),
		InvestorID: in.InvestorID.String(),
	}
}
