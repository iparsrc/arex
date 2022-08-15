package users

import (
	"context"

	"github.com/Rhymond/go-money"

	"github.com/parsaakbari1209/arex/proto/shared"
	"github.com/parsaakbari1209/arex/proto/users"
)

type client struct {
	users users.UsersClient
}

func NewClient(users users.UsersClient) Client {
	return &client{users: users}
}

func (c *client) GetInvestor(ctx context.Context, id string) (Investor, error) {
	request := &users.GetInvestorRequest{
		Name: id,
	}

	response, err := c.users.GetInvestor(ctx, request)
	if err != nil {
		return Investor{}, err
	}

	return convertInvestorToModel(response), nil
}

func (c *client) UpdateInvestor(ctx context.Context, in Investor) (Investor, error) {
	request := &users.UpdateInvestorRequest{
		Name:    in.ID,
		Version: in.Version,
		Balance: &shared.Money{
			Amount:       in.Balance.Amount(),
			CurrencyCode: in.Balance.Currency().Code,
		},
	}

	response, err := c.users.UpdateInvestor(ctx, request)
	if err != nil {
		return Investor{}, err
	}

	return convertInvestorToModel(response), nil
}

func (c *client) GetIssuer(ctx context.Context, id string) (Issuer, error) {
	request := &users.GetIssuerRequest{
		Name: id,
	}

	response, err := c.users.GetIssuer(ctx, request)
	if err != nil {
		return Issuer{}, err
	}

	return convertIssuerToModel(response), nil
}

func (c *client) UpdateIssuer(ctx context.Context, in Issuer) (Issuer, error) {
	request := &users.UpdateIssuerRequest{
		Name:    in.ID,
		Version: in.Version,
		Balance: &shared.Money{
			Amount:       in.Balance.Amount(),
			CurrencyCode: in.Balance.Currency().Code,
		},
	}

	response, err := c.users.UpdateIssuer(ctx, request)
	if err != nil {
		return Issuer{}, err
	}

	return convertIssuerToModel(response), nil
}

func convertInvestorToModel(in *users.Investor) Investor {
	return Investor{
		ID:        in.GetName(),
		CreatedAt: in.GetCreateTime().AsTime(),
		Version:   in.GetVersion(),
		UserID:    in.GetUserName(),
		Balance:   money.New(in.GetBalance().Amount, in.GetBalance().CurrencyCode),
	}
}

func convertIssuerToModel(in *users.Issuer) Issuer {
	return Issuer{
		ID:        in.GetName(),
		CreatedAt: in.GetCreateTime().AsTime(),
		Version:   in.GetVersion(),
		UserID:    in.GetUserName(),
		Balance:   money.New(in.GetBalance().Amount, in.GetBalance().CurrencyCode),
	}
}
