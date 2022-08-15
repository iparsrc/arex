package invoicelifecycle

import (
	"context"

	"go.temporal.io/sdk/client"

	"github.com/parsaakbari1209/arex/service/invoices/pkg/model"
)

type SignalBidCreated struct {
	Bid *model.Bid `json:"bid"`
}

type SignalBidUpdated struct {
	Bid *model.Bid `json:"bid"`
}

type SignalBidDeleted struct {
	Bid *model.Bid `json:"bid"`
}

type SignalInvoiceUpdated struct {
	Invoice *model.Invoice `json:"invoice"`
}

type SignalInvoiceDeleted struct {
	Invoice *model.Invoice `json:"invoice"`
}

type Starter struct {
	temporalClient client.Client
}

func NewStarter(temporalClient client.Client) *Starter {
	return &Starter{temporalClient: temporalClient}
}

func (s *Starter) BidCreated(ctx context.Context, in model.Bid) error {
	return s.temporalClient.SignalWorkflow(
		ctx,
		getWorkflowID(in.InvoiceID),
		"",
		signalNameBidCreated,
		SignalBidCreated{Bid: &in},
	)
}

func (s *Starter) BidUpdated(ctx context.Context, in model.Bid) error {
	return s.temporalClient.SignalWorkflow(
		ctx,
		getWorkflowID(in.InvoiceID),
		"",
		signalNameBidUpdated,
		SignalBidUpdated{Bid: &in},
	)
}

func (s *Starter) BidDeleted(ctx context.Context, in model.Bid) error {
	return s.temporalClient.SignalWorkflow(
		ctx,
		getWorkflowID(in.InvoiceID),
		"",
		signalNameBidDeleted,
		SignalBidDeleted{Bid: &in},
	)
}

func (s *Starter) InvoiceCreated(ctx context.Context, in model.Invoice) error {
	_, err := s.temporalClient.ExecuteWorkflow(
		ctx,
		client.StartWorkflowOptions{
			ID:        getWorkflowID(in.ID),
			TaskQueue: taskQueue,
		},
		invoicesInvoiceLifecycle,
		&in,
	)
	return err
}

func (s *Starter) InvoiceUpdated(ctx context.Context, in model.Invoice) error {
	return s.temporalClient.SignalWorkflow(
		ctx,
		getWorkflowID(in.ID),
		"",
		signalNameInvoiceUpdated,
		SignalInvoiceUpdated{Invoice: &in},
	)
}

func (s *Starter) InvoiceDeleted(ctx context.Context, in model.Invoice) error {
	return s.temporalClient.SignalWorkflow(
		ctx,
		getWorkflowID(in.ID),
		"",
		signalNameInvoiceDeleted,
		SignalInvoiceDeleted{Invoice: &in},
	)
}

func getWorkflowID(id string) string {
	return "invoices_invoice_lifecycle_" + id
}
