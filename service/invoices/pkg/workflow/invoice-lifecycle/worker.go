package invoicelifecycle

import (
	"context"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.uber.org/fx"
)

var Worker = fx.Invoke(
	func(
		activities *Activities,
		client client.Client,
		lifecycle fx.Lifecycle,
	) error {
		worker := worker.New(client, taskQueue, worker.Options{})
		worker.RegisterWorkflow(invoicesInvoiceLifecycle)
		worker.RegisterActivity(activities)

		lifecycle.Append(fx.Hook{
			OnStart: func(context.Context) error {
				return worker.Start()
			},
			OnStop: func(context.Context) error {
				worker.Stop()
				return nil
			},
		})

		return nil
	},
)
