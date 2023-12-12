package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
)

type BffMediaService struct {
	v1.UnimplementedBffMediaServer

	uc *biz.BffMediaUseCase
}

func NewBffMediaService(uc *biz.BffMediaUseCase) *BffMediaService {
	return &BffMediaService{
		uc: uc,
	}
}

func (s *BffMediaService) UploadMedia(ctx context.Context, req *media_v1.UploadMediaRequest) (*media_v1.MediaReply, error) {
	media, err := s.uc.UploadMedia(ctx, req)
	if err != nil {
		return nil, err
	}

	return media, nil
}
