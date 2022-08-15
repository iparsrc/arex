package investors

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
	ErrInvestorNotFound = errors.New("investor not found")
)

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r repository) GetInvestor(ctx context.Context, id string) (model.Investor, error) {
	var out investor

	err := r.db.
		NewSelect().
		Model(&out).
		Where("id = ?", id).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Investor{}, ErrInvestorNotFound
		}

		return model.Investor{}, nil
	}

	return convertToModel(out), nil
}

func (r repository) CreateInvestor(ctx context.Context, in model.Investor) (model.Investor, error) {
	out := convertFromModel(in)

	_, err := r.db.
		NewInsert().
		Model(&out).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Investor{}, err
	}

	return convertToModel(out), nil
}

func (r repository) UpdateInvestor(ctx context.Context, in model.Investor) (model.Investor, error) {
	out := convertFromModel(in)

	result, err := r.db.
		NewUpdate().
		Model(&out).
		OmitZero().
		Where("id = ? AND version = ?", in.ID, in.Version).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Investor{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.Investor{}, err
	}

	if rowsEffected == 0 {
		return model.Investor{}, ErrInvestorNotFound
	}

	return convertToModel(out), nil
}

func (r repository) DeleteInvestor(ctx context.Context, id string) (model.Investor, error) {
	var out investor

	result, err := r.db.
		NewDelete().
		Model(&out).
		Where("id = ?", id).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.Investor{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.Investor{}, err
	}

	if rowsEffected == 0 {
		return model.Investor{}, ErrInvestorNotFound
	}

	return convertToModel(out), nil
}

type investor struct {
	bun.BaseModel `bun:"investors"`

	ID        uuid.UUID `bun:",pk,default:gen_random_uuid()"`
	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	Version   int64     `bun:",nullzero,notnull,default:1"`
	UserID    uuid.UUID `bun:",unique,notnull"`
	Balance   int64     `bun:",notnull"`
}

func convertFromModel(in model.Investor) investor {
	return investor{
		UserID:  uuid.FromStringOrNil(in.UserID),
		Balance: in.Balance.Amount(),
	}
}

func convertToModel(in investor) model.Investor {
	return model.Investor{
		ID:        in.ID.String(),
		CreatedAt: in.CreatedAt,
		Version:   in.Version,
		UserID:    in.UserID.String(),
		Balance:   *money.New(in.Balance, "USD"),
	}
}
