package data

import (
	"github.com/google/wire"
	"gitlab.calendaria.team/services/utils/v1/config"
	"gitlab.calendaria.team/services/utils/v1/dialer"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	config.NewConfig,
	jwtp.NewJwtProcessor,
	dialer.NewDialer,
	NewMediaRemote,
	NewIamRemote,
	NewContactsRemote,
	NewChatsRemote,
	NewNotificationsRemote,
	NewEventsRemote,
)
