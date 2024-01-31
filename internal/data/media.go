package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"gitlab.calendaria.team/services/utils/v1/config"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

type MediaRemote struct {
	dialer *dialer.Dialer
}

func NewMediaRemote(
	conf *conf.Bootstrap,
	c *config.Config,
	jwt *jwtp.JwtProcessor,
) (*MediaRemote, error) {
	dialer, err := dialer.NewServiceDialer(c, jwt, "media", conf.Discovery.Media)
	if err != nil {
		return nil, err
	}

	return &MediaRemote{
		dialer: dialer,
	}, nil
}

func (r *MediaRemote) GetClient(ctx context.Context) (media_v1.MediaServiceClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to media: %s", err.Error())
	}

	return media_v1.NewMediaServiceClient(conn), nil
}

func (r *MediaRemote) UploadMedia(ctx context.Context, req *media_v1.UploadMediaRequest) (*media_v1.MediaReply, error) {
	mediaClient, err := r.GetClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMedia, err := mediaClient.UploadMedia(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMedia, nil
}
