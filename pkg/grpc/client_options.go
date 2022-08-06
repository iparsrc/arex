package grpc

import (
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_zap "github.com/grpc-ecosystem/go-grpc-middleware/logging/zap"
	grpc_opentracing "github.com/grpc-ecosystem/go-grpc-middleware/tracing/opentracing"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type clientOptions struct {
	dialOptions        []grpc.DialOption
	streamInterceptors []grpc.StreamClientInterceptor
	unaryInterceptors  []grpc.UnaryClientInterceptor
}

type clientOption func(*clientOptions)

func newDialOptions(logger *zap.Logger, opts ...clientOption) []grpc.DialOption {
	g := &clientOptions{
		dialOptions: []grpc.DialOption{
			grpc.WithInsecure(),
		},
		streamInterceptors: []grpc.StreamClientInterceptor{
			grpc_opentracing.StreamClientInterceptor(),
			grpc_prometheus.StreamClientInterceptor,
			grpc_zap.StreamClientInterceptor(logger),
		},
		unaryInterceptors: []grpc.UnaryClientInterceptor{
			grpc_opentracing.UnaryClientInterceptor(),
			grpc_prometheus.UnaryClientInterceptor,
			grpc_zap.UnaryClientInterceptor(logger),
		},
	}

	for _, opt := range opts {
		opt(g)
	}

	return append(
		g.dialOptions,
		[]grpc.DialOption{
			grpc.WithChainStreamInterceptor(
				grpc_middleware.ChainStreamClient(
					g.streamInterceptors...,
				),
			),
			grpc.WithChainUnaryInterceptor(
				grpc_middleware.ChainUnaryClient(
					g.unaryInterceptors...,
				),
			),
		}...,
	)
}

// ClientOptionMaxBytes appends grpc.ClientOption.
func ClientOptionMaxBytes(input int) clientOption {
	return func(g *clientOptions) {
		g.dialOptions = append(
			g.dialOptions,
			grpc.WithDefaultCallOptions(
				grpc.MaxCallRecvMsgSize(input),
				grpc.MaxCallSendMsgSize(input),
			),
		)
	}
}

// ClientOptionStreamClientInterceptor appends a stream client interceptor.
func ClientOptionStreamClientInterceptor(interceptor grpc.StreamClientInterceptor) clientOption {
	return func(g *clientOptions) {
		g.streamInterceptors = append(g.streamInterceptors, interceptor)
	}
}

// ClientOptionUnaryClientInterceptor appends a unary client interceptor.
func ClientOptionUnaryClientInterceptor(interceptor grpc.UnaryClientInterceptor) clientOption {
	return func(g *clientOptions) {
		g.unaryInterceptors = append(g.unaryInterceptors, interceptor)
	}
}

// WithClientOptions wraps clientOption to avoid having to export the type.
// It's primarily needed to set client options when using CreateGRPCClientModule.
func WithClientOptions(opts ...clientOption) []clientOption {
	return opts
}
