package biz

import (
	"context"

	"gitlab.calendaria.team/services/bff/admin/internal/data"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
)

type BffMediaUseCase struct {
	media *data.MediaRemote
}

func NewBffMediaUseCase(
	media *data.MediaRemote,
) (*BffMediaUseCase, error) {
	return &BffMediaUseCase{
		media: media,
	}, nil
}

func (uc *BffMediaUseCase) UploadMedia(ctx context.Context, req *media_v1.UploadMediaRequest) (*media_v1.MediaReply, error) {
	return uc.media.UploadMedia(ctx, req)
}
