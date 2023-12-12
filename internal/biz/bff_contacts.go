package biz

import (
	consul "github.com/go-kratos/consul/registry"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	"gitlab.calendaria.team/services/utils/v1/config"
	"gitlab.calendaria.team/services/utils/v1/dialer"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
)

type BffContactsUseCase struct {
	conf      *conf.Bootstrap
	log       *log.Helper
	discovery *consul.Registry
	jwt       *jwtp.JwtProcessor
	dialer    *dialer.Dialer
	iam       *data.IamRemote
	contacts  *data.ContactsRemote
	chats     *data.ChatsRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffContactsUseCase(
	logger log.Logger,
	c *config.Config,
	jwt *jwtp.JwtProcessor,
	dialer *dialer.Dialer,
	iam *data.IamRemote,
	contacts *data.ContactsRemote,
	chats *data.ChatsRemote,
) (*BffIamUseCase, error) {
	return &BffIamUseCase{
		log:       log.NewHelper(logger),
		discovery: c.GetRegistry(),
		jwt:       jwt,
		dialer:    dialer,
		iam:       iam,
		contacts:  contacts,
		chats:     chats,
	}, nil
}
