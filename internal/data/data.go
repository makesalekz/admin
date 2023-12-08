package data

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gitlab.calendaria.team/services/utils/v1/config"
	"gitlab.calendaria.team/services/utils/v1/dialer"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	config.NewConfig,
	jwtp.NewJwtProcessor,
	NewNatsClient,
	dialer.NewDialer,
	NewMediaRemote,
	NewIamRemote,
	NewContactsRemote,
	NewChatsRemote,
)

// Data .
type Data struct {
	log *log.Helper
}

// NewData .
func NewData(logger log.Logger) (*Data, func(), error) {
	cleanup := func() {}

	return &Data{
		log: log.NewHelper(logger),
	}, cleanup, nil
}
