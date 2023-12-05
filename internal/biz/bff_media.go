package biz

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"google.golang.org/genproto/googleapis/api/httpbody"
)

func (uc *BffUseCase) UploadMedia(ctx context.Context, file *httpbody.HttpBody) (*MediaItem, error) {
	mediaClient, err := uc.dialer.Media(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to media: %v", err)
	}

	replyMedia, err := mediaClient.UploadMedia(ctx, &media_v1.UploadMediaRequest{
		Content: file,
	})
	if err != nil {
		return nil, err
	}

	return &MediaItem{
		Media: replyMedia.Media,
	}, nil
}
