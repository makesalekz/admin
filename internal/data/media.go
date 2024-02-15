package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff/admin/api/bff-admin/v1"
	"gitlab.calendaria.team/services/bff/admin/internal/conf"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

type MediaRemote struct {
	dialer dialer.IDialer
}

func NewMediaRemote(
	conf *conf.Bootstrap,
	dm dialer.IDialerManager,
) (*MediaRemote, func(), error) {
	dialer, err := dm.NewServiceDialer("media", conf.Discovery.Media)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		dialer.Close()
	}

	return &MediaRemote{
		dialer: dialer,
	}, cleanup, nil
}

func (r *MediaRemote) getMediaClient(ctx context.Context) (media_v1.MediaServiceClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to media: %s", err.Error())
	}

	return media_v1.NewMediaServiceClient(conn), nil
}

func (r *MediaRemote) UploadMedia(ctx context.Context, req *media_v1.UploadMediaRequest) (*media_v1.MediaReply, error) {
	mediaClient, err := r.getMediaClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMedia, err := mediaClient.UploadMedia(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMedia, nil
}
