package grpc

import (
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_zap "github.com/grpc-ecosystem/go-grpc-middleware/logging/zap"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	grpc_ctxtags "github.com/grpc-ecosystem/go-grpc-middleware/tags"
	grpc_opentracing "github.com/grpc-ecosystem/go-grpc-middleware/tracing/opentracing"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

type serverOptions struct {
	serverOptions      []grpc.ServerOption
	streamInterceptors []grpc.StreamServerInterceptor
	unaryInterceptors  []grpc.UnaryServerInterceptor
}

type serverOption func(*serverOptions)

func newServerOptions(logger *zap.Logger, opts ...serverOption) []grpc.ServerOption {
	g := &serverOptions{
		serverOptions: []grpc.ServerOption{
			grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{PermitWithoutStream: true}),
			grpc.KeepaliveParams(keepalive.ServerParameters{}),
		},
		streamInterceptors: []grpc.StreamServerInterceptor{
			grpc_ctxtags.StreamServerInterceptor(),
			grpc_opentracing.StreamServerInterceptor(),
			grpc_prometheus.StreamServerInterceptor,
			grpc_zap.StreamServerInterceptor(logger),
			grpc_recovery.StreamServerInterceptor(),
		},
		unaryInterceptors: []grpc.UnaryServerInterceptor{
			grpc_ctxtags.UnaryServerInterceptor(),
			grpc_opentracing.UnaryServerInterceptor(),
			grpc_prometheus.UnaryServerInterceptor,
			grpc_zap.UnaryServerInterceptor(logger),
			grpc_recovery.UnaryServerInterceptor(),
		},
	}

	for _, opt := range opts {
		opt(g)
	}

	return append(
		g.serverOptions,
		[]grpc.ServerOption{
			grpc.StreamInterceptor(
				grpc_middleware.ChainStreamServer(
					g.streamInterceptors...,
				),
			),
			grpc.UnaryInterceptor(
				grpc_middleware.ChainUnaryServer(
					g.unaryInterceptors...,
				),
			),
		}...,
	)
}

// ServerOptionMaxBytes appends grpc.ServerOption.
func ServerOptionMaxBytes(input int) serverOption {
	return func(g *serverOptions) {
		g.serverOptions = append(
			g.serverOptions,
			grpc.MaxRecvMsgSize(input),
			grpc.MaxSendMsgSize(input),
		)
	}
}

// ServerOptionStreamServerInterceptor appends a stream server interceptor.
func ServerOptionStreamServerInterceptor(interceptor grpc.StreamServerInterceptor) serverOption {
	return func(g *serverOptions) {
		g.streamInterceptors = append(
			g.streamInterceptors,
			interceptor,
		)
	}
}

// ServerOptionUnaryServerInterceptor appends a unary server interceptor.
func ServerOptionUnaryServerInterceptor(interceptor grpc.UnaryServerInterceptor) serverOption {
	return func(g *serverOptions) {
		g.unaryInterceptors = append(
			g.unaryInterceptors,
			interceptor,
		)
	}
}
