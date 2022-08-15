package users

import (
	"go.uber.org/fx"
	"google.golang.org/grpc"

	grpcpkg "github.com/parsaakbari1209/arex/pkg/grpc"
	"github.com/parsaakbari1209/arex/proto/users"
)

var BaseModule = fx.Options(
	grpcpkg.CreateGRPCClientModule(
		"services.users",
		nil,
		func(conn *grpc.ClientConn) users.UsersClient {
			return users.NewUsersClient(conn)
		},
	),
	fx.Provide(NewClient),
)
