package grpc

import "go.uber.org/fx"

var ServerModule = fx.Options(
	fx.Provide(ProvideServerConfig),
	fx.Provide(fx.Annotate(
		ProvideListener,
		fx.ResultTags(`name:"grpc_listener"`),
	)),
	fx.Provide(fx.Annotate(
		ProvideServer,
		fx.ParamTags("", "", `name:"grpc_listener"`, "", `optional:"true"`),
	)),
)
