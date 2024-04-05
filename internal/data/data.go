package data

import (
	"gitlab.calendaria.team/services/utils/v1/config"
	"gitlab.calendaria.team/services/utils/v1/jwt"
	"gitlab.calendaria.team/services/utils/v2/dialer"
	"gitlab.calendaria.team/services/utils/v2/tracing"

	"github.com/google/wire"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	config.NewConfig,
	tracing.NewTracer,
	jwt.NewJwtProcessor,
	dialer.NewServiceDialerManager,
	NewMediaRemote,
	NewIamRemote,
	NewRbacRemote,
	NewTenantsRemote,
)
