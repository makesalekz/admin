package data

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	"gitlab.calendaria.team/services/utils/v1/config"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	config.NewConfig,
	jwtp.NewJwtProcessor,
	NewNatsClient,
	NewDialer,
	NewMediaRemote)

// Data .
type Data struct {
	log *log.Helper
}

// NewData .
func NewData(c *conf.Bootstrap, logger log.Logger) (*Data, func(), error) {
	cleanup := func() {}

	return &Data{
		log: log.NewHelper(logger),
	}, cleanup, nil
}
