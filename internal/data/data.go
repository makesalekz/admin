package data

import (
	"github.com/google/wire"
	"gitlab.calendaria.team/services/utils/v1/config"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	config.NewConfig,
	jwtp.NewJwtProcessor,
	dialer.NewServiceDialerManager,
	NewMediaRemote,
	NewIamRemote,
	NewRbacRemote,
	NewTenantsRemote,
)
