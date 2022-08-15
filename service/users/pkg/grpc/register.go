package grpc

import (
	"google.golang.org/grpc"

	"github.com/parsaakbari1209/arex/proto/users"
)

func RegisterServer(grpcServer *grpc.Server, usersServer users.UsersServer) {
	users.RegisterUsersServer(grpcServer, usersServer)
}
