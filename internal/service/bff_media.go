package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
)

type BffMediaService struct {
	v1.UnimplementedBffMediaServer

	log *log.Helper
	uc  *biz.BffMediaUseCase
}

func NewBffMobileService(logger log.Logger, uc *biz.BffMediaUseCase) *BffMediaService {
	return &BffMediaService{
		log: log.NewHelper(logger),
		uc:  uc,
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
