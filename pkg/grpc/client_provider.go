package grpc

import (
	"context"

	"go.uber.org/config"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// ProvideClientConfigProvider helps to create config providers for a given config path.
func ProvideClientConfigProvider(configPath string) func(*config.YAML) (ClientConfig, error) {
	return func(cfg *config.YAML) (ClientConfig, error) {
		var c ClientConfig
		err := cfg.Get(configPath).Populate(&c)
		return c, err
	}
}

// ProvideGRPCClientConnection provides a *grpc.ClientConn.
func ProvideGRPCClientConnection(
	cfg ClientConfig,
	clientOptions []clientOption,
	lifecycle fx.Lifecycle,
	logger *zap.Logger,
) (*grpc.ClientConn, error) {
	connection, err := grpc.Dial(cfg.URL, newDialOptions(logger, clientOptions...)...)
	if err != nil {
		return nil, err
	}

	lifecycle.Append(fx.Hook{
		OnStop: func(context.Context) error {
			return connection.Close()
		},
	})

	return connection, nil
}
