package grpc

import "go.uber.org/fx"

var BaseModule = fx.Provide(
	NewServer,
)
