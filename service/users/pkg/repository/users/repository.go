package users

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gofrs/uuid"
	"github.com/uptrace/bun"
	"golang.org/x/crypto/bcrypt"

	"github.com/parsaakbari1209/arex/service/users/pkg/model"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r repository) GetUser(ctx context.Context, id string) (model.User, error) {
	var out user

	err := r.db.
		NewSelect().
		Model(&out).
		Where("id = ?", id).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrUserNotFound
		}

		return model.User{}, err
	}

	return convertToModel(out), nil
}

func (r repository) CreateUser(ctx context.Context, in model.User) (model.User, error) {
	password, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, err
	}

	in.Password = string(password)
	out := convertFromModel(in)

	_, err = r.db.
		NewInsert().
		Model(&out).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.User{}, err
	}

	return convertToModel(out), nil
}

func (r repository) UpdateUser(ctx context.Context, in model.User) (model.User, error) {
	if in.Password != "" {
		password, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			return model.User{}, err
		}

		in.Password = string(password)
	}

	out := convertFromModel(in)

	result, err := r.db.
		NewUpdate().
		Model(&out).
		OmitZero().
		Where("id = ?", in.ID).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.User{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.User{}, err
	}

	if rowsEffected == 0 {
		return model.User{}, ErrUserNotFound
	}

	return convertToModel(out), nil
}

func (r repository) DeleteUser(ctx context.Context, id string) (model.User, error) {
	var out user

	result, err := r.db.
		NewDelete().
		Model(&out).
		Where("id = ?", id).
		Returning("*").
		Exec(ctx)
	if err != nil {
		return model.User{}, err
	}

	rowsEffected, err := result.RowsAffected()
	if err != nil {
		return model.User{}, err
	}

	if rowsEffected == 0 {
		return model.User{}, ErrUserNotFound
	}

	return convertToModel(out), nil
}

type user struct {
	bun.BaseModel `bun:"users"`

	ID        uuid.UUID `bun:",pk,default:gen_random_uuid()"`
	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	Name      string    `bun:",notnull"`
	Email     string    `bun:",unique,notnull"`
	Password  string    `bun:",notnull"`
}

func convertFromModel(in model.User) user {
	return user{
		Name:     in.Name,
		Email:    in.Email,
		Password: in.Password,
	}
}

func convertToModel(in user) model.User {
	return model.User{
		ID:        in.ID.String(),
		CreatedAt: in.CreatedAt,
		Name:      in.Name,
		Email:     in.Email,
	}
}
