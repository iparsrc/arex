package grpc

import (
	"google.golang.org/grpc"

	"github.com/parsaakbari1209/arex/proto/invoices"
)

func RegisterServer(grpcServer *grpc.Server, invoicesServer invoices.InvoicesServer) {
	invoices.RegisterInvoicesServer(grpcServer, invoicesServer)
}
