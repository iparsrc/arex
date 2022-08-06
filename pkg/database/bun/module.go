package bun

import (
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(ProvideConfig),
	fx.Provide(ProvideDB),
)
