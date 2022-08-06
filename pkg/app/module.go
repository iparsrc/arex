package app

import (
	"go.uber.org/fx"

	"github.com/parsaakbari1209/arex/pkg/config"
	"github.com/parsaakbari1209/arex/pkg/grpc"
	"github.com/parsaakbari1209/arex/pkg/logging"
)

var BaseModule = fx.Options(
	config.Module,
	grpc.ServerModule,
	logging.Module,
)
