package data

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewConfig, NewJwtProcessor, NewNatsClient, NewDialer)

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
