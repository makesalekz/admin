package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"google.golang.org/genproto/googleapis/api/httpbody"
)

func (d *Dialer) Media(ctx context.Context) (media_v1.MediaServiceClient, error) {
	return NewDialerBuilder(d, media_v1.NewMediaServiceClient).
		SetEndpoint(d.conf.Discovery.Media).
		SetTimeout(d.conf.Discovery.MediaTimeout.AsDuration()).
		Conn(ctx)
}

type MediaRemote struct {
	dialer *Dialer
}

func NewMediaRemote(dialer *Dialer) (*MediaRemote, error) {
	return &MediaRemote{
		dialer: dialer,
	}, nil
}

func (r *MediaRemote) UploadMedia(ctx context.Context, file *httpbody.HttpBody) (*media_v1.MediaReply, error) {
	mediaClient, err := r.dialer.Media(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to media: %v", err)
	}

	replyMedia, err := mediaClient.UploadMedia(ctx, &media_v1.UploadMediaRequest{
		Content: file,
	})
	if err != nil {
		return nil, err
	}

	return replyMedia, nil
}
