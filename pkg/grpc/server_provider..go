package grpc

import (
	"context"
	"fmt"
	"net"

	"go.uber.org/config"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// ProvideServerConfig populates the internal ServerConfig.
func ProvideServerConfig(cfg *config.YAML) (ServerConfig, error) {
	c := ServerConfig{Port: 9081}
	err := cfg.Get("grpc").Populate(&c)
	return c, err
}

// ProvideListener creates a listener on the configured port.
func ProvideListener(cfg ServerConfig) (net.Listener, error) {
	return net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
}

// ProvideServer provides a grpc server with sane defaults.
func ProvideServer(
	cfg ServerConfig,
	lifecycle fx.Lifecycle,
	listener net.Listener,
	logger *zap.Logger,
	options []serverOption,
) (*grpc.Server, error) {
	l := logger.With(
		zap.String("module_name", "grpc"),
		zap.Int("grpc_port", cfg.Port),
	)

	server := grpc.NewServer(newServerOptions(l, options...)...)

	lifecycle.Append(fx.Hook{
		OnStart: func(c context.Context) error {
			go func() {
				l.Info("start")
				if err := server.Serve(listener); err != nil {
					l.Error("failed to start", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(c context.Context) error {
			l.Info("graceful stop")
			server.GracefulStop()
			return nil
		},
	})

	return server, nil
}
