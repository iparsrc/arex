package invoicelifecycle

import "go.uber.org/fx"

var BaseModule = fx.Options(
	fx.Provide(NewActivities),
	fx.Provide(NewStarter),
)
