package biz

import (
	"context"

	consul "github.com/go-kratos/consul/registry"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"gitlab.calendaria.team/services/utils/v1/config"
	"gitlab.calendaria.team/services/utils/v1/dialer"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
	"google.golang.org/genproto/googleapis/api/httpbody"
)

type MediaItem struct {
	*media_v1.Media
}

// BffUseCase is a Greeter usecase.
type BffMediaUseCase struct {
	conf      *conf.Bootstrap
	log       *log.Helper
	discovery *consul.Registry
	jwt       *jwtp.JwtProcessor
	dialer    *dialer.Dialer
	media     *data.MediaRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffMediaUseCase(
	logger log.Logger,
	c *config.Config,
	jwt *jwtp.JwtProcessor,
	dialer *dialer.Dialer,
	media *data.MediaRemote,
) (*BffMediaUseCase, error) {
	return &BffMediaUseCase{
		log:       log.NewHelper(logger),
		discovery: c.GetRegistry(),
		jwt:       jwt,
		dialer:    dialer,
		media:     media,
	}, nil
}

func (uc *BffMediaUseCase) UploadMedia(ctx context.Context, file *httpbody.HttpBody) (*MediaItem, error) {
	mediaReply, err := uc.media.UploadMedia(ctx, file)
	if err != nil {
		return nil, err
	}

	return &MediaItem{
		Media: mediaReply.Media,
	}, nil
}
