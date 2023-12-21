package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"gitlab.calendaria.team/services/utils/v1/dialer"
)

type MediaRemote struct {
	dialer *dialer.Dialer
	conf   *conf.Bootstrap
}

func NewMediaRemote(dialer *dialer.Dialer, conf *conf.Bootstrap) (*MediaRemote, error) {
	return &MediaRemote{
		dialer: dialer,
		conf:   conf,
	}, nil
}

func (r *MediaRemote) GetClient(ctx context.Context) (media_v1.MediaServiceClient, error) {
	return dialer.NewDialerBuilder(r.dialer, media_v1.NewMediaServiceClient).
		SetEndpoint(r.conf.Discovery.Media).
		SetTimeout(r.conf.Discovery.MediaTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *MediaRemote) UploadMedia(ctx context.Context, req *media_v1.UploadMediaRequest) (*media_v1.MediaReply, error) {
	mediaClient, err := r.GetClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to media: %v", err)
	}
	defer r.dialer.Close()

	replyMedia, err := mediaClient.UploadMedia(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMedia, nil
}
