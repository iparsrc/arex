package app

import (
	"context"

	"go.uber.org/fx"

	"github.com/parsaakbari1209/arex/pkg/config"
	"github.com/parsaakbari1209/arex/pkg/grpc"
	"github.com/parsaakbari1209/arex/pkg/logging"
	"github.com/parsaakbari1209/arex/pkg/migration"
	"github.com/parsaakbari1209/arex/pkg/temporal"
)

var BaseModule = fx.Options(
	config.BaseModule,
	grpc.ServerModule,
	logging.BaseModule,
	migration.BaseModule,
	temporal.BaseModule,
)

var Shutdown = fx.Invoke(func(lifecycle fx.Lifecycle, shutdowner fx.Shutdowner) {
	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			return shutdowner.Shutdown()
		},
	})
})
