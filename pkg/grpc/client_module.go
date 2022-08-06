package grpc

import "go.uber.org/fx"

// CreateGRPCClientModule helps to create grpc clients for a given config path.
func CreateGRPCClientModule(
	configPath string,
	opts []clientOption,
	constructors ...interface{},
) fx.Option {
	options := []fx.Option{
		fx.Provide(fx.Annotate(
			ProvideClientConfigProvider(configPath),
			fx.ResultTags(`name:"`+configPath+`"`),
		)),
		fx.Provide(fx.Annotate(
			func() []clientOption {
				return opts
			},
			fx.ResultTags(`group:"`+configPath+`,flatten"`),
		)),
		fx.Provide(fx.Annotate(
			ProvideGRPCClientConnection,
			fx.ParamTags(`name:"`+configPath+`"`, `group:"`+configPath+`"`, ""),
			fx.ResultTags(`name:"`+configPath+`"`),
		)),
	}

	for _, constructor := range constructors {
		options = append(options, fx.Provide(fx.Annotate(
			constructor,
			fx.ParamTags(`name:"`+configPath+`"`),
		)))
	}

	return fx.Options(options...)
}
