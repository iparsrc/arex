package issuers

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Rhymond/go-money"
	"github.com/gofrs/uuid"
	"github.com/uptrace/bun"

	"github.com/parsaakbari1209/arex/service/users/pkg/model"
)

var (
	ErrIssuerNotFound = errors.New("issuer not found")
)

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r repository) GetIssuer(ctx context.Context, id string) (model.Issuer, error) {
	var out issuer

	err := r.db.
		NewSelect().
		Model(&out).
		Where("id = ?", id).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Issuer{}, ErrIssuerNotFound
		}

		return model.Issuer{}, nil
	}

	return convertToModel(out), nil
}

func (r repository) CreateIssuer(ctx context.Context, in model.Issuer) (model.Issuer, error) {
	out := convertFromModel(in)

	_, err := r.db.
		NewInsert().
		Model(&out).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Issuer{}, err
	}

	return convertToModel(out), nil
}

func (r repository) UpdateIssuer(ctx context.Context, in model.Issuer) (model.Issuer, error) {
	out := convertFromModel(in)

	result, err := r.db.
		NewUpdate().
		Model(&out).
		OmitZero().
		Where("id = ? AND version = ?", in.ID, in.Version).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Issuer{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.Issuer{}, err
	}

	if rowsEffected == 0 {
		return model.Issuer{}, ErrIssuerNotFound
	}

	return convertToModel(out), nil
}

func (r repository) DeleteIssuer(ctx context.Context, id string) (model.Issuer, error) {
	var out issuer

	result, err := r.db.
		NewDelete().
		Model(&out).
		Where("id = ?", id).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Issuer{}, nil
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.Issuer{}, err
	}

	if rowsEffected == 0 {
		return model.Issuer{}, ErrIssuerNotFound
	}

	return convertToModel(out), nil
}

type issuer struct {
	bun.BaseModel `bun:"issuers"`

	ID        uuid.UUID `bun:",pk,default:gen_random_uuid()"`
	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	Version   int64     `bun:",nullzero,notnull,default:1"`
	UserID    uuid.UUID `bun:",unique,notnull"`
	Balance   int64     `bun:",notnull"`
}

func convertFromModel(in model.Issuer) issuer {
	return issuer{
		UserID:  uuid.FromStringOrNil(in.UserID),
		Balance: in.Balance.Amount(),
	}
}

func convertToModel(in issuer) model.Issuer {
	return model.Issuer{
		ID:        in.ID.String(),
		CreatedAt: in.CreatedAt,
		Version:   in.Version,
		UserID:    in.UserID.String(),
		Balance:   *money.New(in.Balance, "USD"),
	}
}
