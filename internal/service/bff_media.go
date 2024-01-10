package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"gitlab.calendaria.team/services/utils/v1/jwt"
)

type BffMediaService struct {
	v1.UnimplementedBffMediaServer

	jwt *jwt.JwtProcessor
	uc  *biz.BffMediaUseCase
}

func NewBffMediaService(
	jwt *jwt.JwtProcessor,
	uc *biz.BffMediaUseCase,
) *BffMediaService {
	return &BffMediaService{
		jwt: jwt,
		uc:  uc,
	}
}

func (s *BffMediaService) UploadMedia(ctx context.Context, req *media_v1.UploadMediaRequest) (*media_v1.MediaReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	media, err := s.uc.UploadMedia(ctx, req)
	if err != nil {
		return nil, err
	}

	return media, nil
}
