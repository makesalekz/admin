package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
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

func (s *BffMediaService) UploadMedia(ctx context.Context, req *v1.UploadMediaRequest) (*v1.MediaReply, error) {
	media, err := s.uc.UploadMedia(ctx, req.Content)
	if err != nil {
		return nil, err
	}

	return &v1.MediaReply{
		Media: media.Media,
	}, nil
}
