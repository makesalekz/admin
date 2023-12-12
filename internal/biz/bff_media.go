package biz

import (
	"context"

	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
)

// BffUseCase is a Greeter usecase.
type BffMediaUseCase struct {
	media *data.MediaRemote
}

// NewGreeterUsecase new a Greeter usecase.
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
