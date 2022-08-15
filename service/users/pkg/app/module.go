package app

import (
	"go.uber.org/fx"

	"github.com/parsaakbari1209/arex/pkg/app"
	"github.com/parsaakbari1209/arex/pkg/database/bun"
	"github.com/parsaakbari1209/arex/service/users/pkg/grpc"
	"github.com/parsaakbari1209/arex/service/users/pkg/migration"
	"github.com/parsaakbari1209/arex/service/users/pkg/repository/investors"
	"github.com/parsaakbari1209/arex/service/users/pkg/repository/issuers"
	"github.com/parsaakbari1209/arex/service/users/pkg/repository/users"
)

var BaseModule = fx.Options(
	app.BaseModule,
	bun.BaseModule,
	grpc.BaseModule,
	investors.BaseModule,
	issuers.BaseModule,
	users.BaseModule,
)

var Module = fx.Options(
	BaseModule,
	migration.Module,
)

var Shutdown = app.Shutdown
