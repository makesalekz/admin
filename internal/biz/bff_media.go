package biz

import (
	"context"

	consul "github.com/go-kratos/consul/registry"
	"github.com/go-kratos/kratos/v2/log"
	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc"
)

type MediaItem struct {
	*media_v1.Media
}

// BffUseCase is a Greeter usecase.
type BffMediaUseCase struct {
	conf      *conf.Bootstrap
	log       *log.Helper
	discovery *consul.Registry
	jwt       *data.JwtProcessor
	dialer    *data.Dialer
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffMediaUseCase(
	logger log.Logger,
	c *data.Config,
	jwt *data.JwtProcessor,
	dialer *data.Dialer,
) (*BffMediaUseCase, error) {
	return &BffMediaUseCase{
		conf:      c.Bootstrap,
		log:       log.NewHelper(logger),
		discovery: c.GetRegistry(),
		jwt:       jwt,
		dialer:    dialer,
	}, nil
}

func (uc *BffMediaUseCase) UploadMedia(ctx context.Context, file *httpbody.HttpBody) (*MediaItem, error) {
	mediaClient, err := uc.dialer.Media(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to media: %v", err)
	}

	replyMedia, err := mediaClient.UploadMedia(ctx, &media_v1.UploadMediaRequest{
		Content: file,
	}, grpc.MaxCallRecvMsgSize(6*10e6))
	if err != nil {
		return nil, err
	}

	return &MediaItem{
		Media: replyMedia.Media,
	}, nil
}
