package biz

import (
	_ "embed"

	consul "github.com/go-kratos/consul/registry"
	"github.com/go-kratos/kratos/v2/log"
	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
)

type UserItem struct {
	*iam_v1.User

	Relation   *contacts_v1.Relation
	Contact    *v1.Contact
	CommonChat *chats_v1.Membership
}

type UserItemShort struct {
	*iam_v1.UserShort
}

type MediaItem struct {
	*media_v1.Media
}

// BffUseCase is a Greeter usecase.
type BffUseCase struct {
	conf      *conf.Bootstrap
	log       *log.Helper
	discovery *consul.Registry
	jwt       *data.JwtProcessor
	dialer    *data.Dialer
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffUseCase(
	logger log.Logger,
	c *data.Config,
	jwt *data.JwtProcessor,
	dialer *data.Dialer,
) (*BffUseCase, error) {
	return &BffUseCase{
		conf:      c.Bootstrap,
		log:       log.NewHelper(logger),
		discovery: c.GetRegistry(),
		jwt:       jwt,
		dialer:    dialer,
	}, nil
}
