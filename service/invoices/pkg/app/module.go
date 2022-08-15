package app

import (
	"go.uber.org/fx"

	"github.com/parsaakbari1209/arex/pkg/app"
	"github.com/parsaakbari1209/arex/pkg/database/bun"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/client/users"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/grpc"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/migration"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/repository/bids"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/repository/invoices"
	invoicelifecycle "github.com/parsaakbari1209/arex/service/invoices/pkg/workflow/invoice-lifecycle"
)

var BaseModule = fx.Options(
	app.BaseModule,
	bids.BaseModule,
	bun.BaseModule,
	grpc.BaseModule,
	invoicelifecycle.BaseModule,
	invoices.BaseModule,
	users.BaseModule,
)

var Module = fx.Options(
	BaseModule,
	migration.Module,
)

var Shutdown = app.Shutdown
