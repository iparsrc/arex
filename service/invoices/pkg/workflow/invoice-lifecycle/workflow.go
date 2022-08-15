package invoicelifecycle

import (
	"errors"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/parsaakbari1209/arex/service/invoices/pkg/model"
)

func invoicesInvoiceLifecycle(ctx workflow.Context, invoice *model.Invoice) error {
	defaultActivityOptions := workflow.WithActivityOptions(
		ctx,
		workflow.ActivityOptions{
			StartToCloseTimeout: time.Minute * 1,
			TaskQueue:           taskQueue,
		},
	)

	var bid *model.Bid

	for {
		selector := workflow.NewSelector(ctx)

		// Select on invoice update.
		selector.AddReceive(
			workflow.GetSignalChannel(ctx, signalNameInvoiceUpdated),
			func(c workflow.ReceiveChannel, _ bool) {
				var signal SignalInvoiceUpdated
				c.Receive(ctx, &signal)

				if signal.Invoice.ID != invoice.ID {
					return
				}

				err := workflow.
					ExecuteActivity(defaultActivityOptions, (*Activities).GetInvoice, invoice.ID).
					Get(ctx, &invoice)
				if err != nil {
					return
				}

				switch invoice.Status {
				case model.StatusOpen:
					err := workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).IncreaseInvestorBalance, bid, invoice).
						Get(ctx, nil)
					if err != nil {
						return
					}

					bid = nil
				case model.StatusConfirmed:
					err := workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).IncreaseIssuerBalance, invoice).
						Get(ctx, nil)
					if err != nil {
						return
					}

					err = workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).CompleteInvoiceTrade, invoice.ID).
						Get(ctx, &invoice)
					if err != nil {
						return
					}
				case model.StatusCanceled:
					err := workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).IncreaseInvestorBalance, bid, invoice).
						Get(ctx, nil)
					if err != nil {
						return
					}
				}
			},
		)

		// Select on invoice delete.
		selector.AddReceive(
			workflow.GetSignalChannel(ctx, signalNameInvoiceDeleted),
			func(c workflow.ReceiveChannel, _ bool) {
				var signal SignalInvoiceDeleted
				c.Receive(ctx, &signal)

				if signal.Invoice.ID != invoice.ID {
					return
				}

				if bid != nil {
					err := workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).IncreaseInvestorBalance, bid, invoice).
						Get(ctx, nil)
					if err != nil {
						return
					}
				}

				invoice = nil
			},
		)

		// Select on bid create.
		if bid == nil && invoice != nil && invoice.Status == model.StatusOpen {
			selector.AddReceive(
				workflow.GetSignalChannel(ctx, signalNameBidCreated),
				func(c workflow.ReceiveChannel, _ bool) {
					var signal SignalBidCreated
					c.Receive(ctx, &signal)

					err := workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).GetBid, signal.Bid.ID).
						Get(ctx, &bid)
					if err != nil {
						return
					}

					err = workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).PlaceBid, signal.Bid).
						Get(ctx, &bid)
					if err != nil {
						// Bid is not matched and placed.
						var applicationErr *temporal.ApplicationError
						if errors.As(err, &applicationErr) && applicationErr.Type() == "ErrInsufficientInvestorBalance" {
							bid = nil
						}

						return
					}

					err = workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).LockInvoiceTrade, invoice.ID, bid.InvestorID).
						Get(ctx, &invoice)
					if err != nil {
						return
					}
				},
			)
		}

		// Select on bid update.
		if bid != nil && invoice != nil && invoice.Status == model.StatusLocked {
			selector.AddReceive(
				workflow.GetSignalChannel(ctx, signalNameBidUpdated),
				func(c workflow.ReceiveChannel, _ bool) {
					// TODO: Take action when needed.
				},
			)
		}

		// Select on bid delete.
		if bid != nil && invoice != nil && invoice.Status == model.StatusLocked {
			selector.AddReceive(
				workflow.GetSignalChannel(ctx, signalNameBidDeleted),
				func(c workflow.ReceiveChannel, _ bool) {
					var signal SignalBidDeleted
					c.Receive(ctx, &signal)

					if signal.Bid.ID != bid.ID {
						return
					}

					err := workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).OpenInvoiceTrade, invoice.ID).
						Get(ctx, &invoice)
					if err != nil {
						return
					}

					err = workflow.
						ExecuteActivity(defaultActivityOptions, (*Activities).IncreaseInvestorBalance, bid, invoice).
						Get(ctx, nil)
					if err != nil {
						return
					}

					bid = nil
				},
			)
		}

		selector.Select(ctx)

		// Finish the workflow execution once the invoice is completed, canceled or deleted.
		if invoice == nil || invoice.Status == model.StatusComplete || invoice.Status == model.StatusCanceled {
			break
		}
	}

	return nil
}
