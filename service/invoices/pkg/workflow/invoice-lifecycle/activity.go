package invoicelifecycle

import (
	"context"
	"errors"

	"go.temporal.io/sdk/temporal"

	"github.com/gofrs/uuid"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/client/users"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/model"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/repository/bids"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/repository/invoices"
)

type Activities struct {
	bidsRepository     bids.Repository
	invoicesRepository invoices.Repository
	usersClient        users.Client
}

func NewActivities(
	bidsRepository bids.Repository,
	invoicesRepository invoices.Repository,
	usersClient users.Client,
) *Activities {
	return &Activities{
		bidsRepository:     bidsRepository,
		invoicesRepository: invoicesRepository,
		usersClient:        usersClient,
	}
}

func (a *Activities) GetBid(ctx context.Context, id string) (*model.Bid, error) {
	bid, err := a.bidsRepository.GetBid(ctx, id)
	if err != nil {
		if errors.Is(err, bids.ErrBidNotFound) {
			return nil, temporal.NewNonRetryableApplicationError("bid not found", "ErrBidNotFound", err)
		}

		return nil, err
	}

	return &bid, nil
}

func (a *Activities) GetInvoice(ctx context.Context, id string) (*model.Invoice, error) {
	invoice, err := a.invoicesRepository.GetInvoice(ctx, id)
	if err != nil {
		return nil, err
	}

	return &invoice, nil
}

func (a *Activities) PlaceBid(ctx context.Context, in *model.Bid) (*model.Bid, error) {
	investor, err := a.usersClient.GetInvestor(ctx, in.InvestorID)
	if err != nil {
		return nil, err
	}

	invoice, err := a.invoicesRepository.GetInvoice(ctx, in.InvoiceID)
	if err != nil {
		return nil, err
	}

	isLess, err := investor.Balance.LessThan(&invoice.Value)
	if err != nil {
		return nil, err
	}

	if isLess {
		return nil, temporal.NewNonRetryableApplicationError("insufficient investor balance", "ErrInsufficientInvestorBalance", nil)
	}

	investor.Balance, err = investor.Balance.Subtract(&invoice.Value)
	if err != nil {
		return nil, err
	}

	investor, err = a.usersClient.UpdateInvestor(ctx, investor)
	if err != nil {
		return nil, err
	}

	return in, nil
}

func (a *Activities) OpenInvoiceTrade(ctx context.Context, id string) (*model.Invoice, error) {
	in := model.Invoice{
		ID:         id,
		Status:     model.StatusOpen,
		InvestorID: uuid.Nil.String(),
	}

	invoice, err := a.invoicesRepository.UpdateInvoice(ctx, in)
	if err != nil {
		return nil, err
	}

	return &invoice, nil
}

func (a *Activities) LockInvoiceTrade(ctx context.Context, id string, investorID string) (*model.Invoice, error) {
	in := model.Invoice{
		ID:         id,
		Status:     model.StatusLocked,
		InvestorID: investorID,
	}

	invoice, err := a.invoicesRepository.UpdateInvoice(ctx, in)
	if err != nil {
		return nil, err
	}

	return &invoice, nil
}

func (a *Activities) CompleteInvoiceTrade(ctx context.Context, id string) (*model.Invoice, error) {
	in := model.Invoice{
		ID:     id,
		Status: model.StatusComplete,
	}

	invoice, err := a.invoicesRepository.UpdateInvoice(ctx, in)
	if err != nil {
		return nil, err
	}

	return &invoice, nil
}

func (a *Activities) IncreaseInvestorBalance(ctx context.Context, bid *model.Bid, invoice *model.Invoice) error {
	investor, err := a.usersClient.GetInvestor(ctx, bid.InvestorID)
	if err != nil {
		return err
	}

	investor.Balance, err = investor.Balance.Add(&invoice.Value)
	if err != nil {
		return err
	}

	investor, err = a.usersClient.UpdateInvestor(ctx, investor)
	if err != nil {
		return err
	}

	return nil
}

func (a *Activities) IncreaseIssuerBalance(ctx context.Context, in *model.Invoice) error {
	issuer, err := a.usersClient.GetIssuer(ctx, in.IssuerID)
	if err != nil {
		return err
	}

	issuer.Balance, err = issuer.Balance.Add(&in.Value)
	if err != nil {
		return err
	}

	issuer, err = a.usersClient.UpdateIssuer(ctx, issuer)
	if err != nil {
		return err
	}

	return nil
}
