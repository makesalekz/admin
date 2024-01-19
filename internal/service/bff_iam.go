package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/jwt"
)

type BffIamService struct {
	v1.UnimplementedBffIamServer

	jwt *jwt.JwtProcessor
	uc  *biz.BffIamUseCase
}

func NewBffIamService(jwt *jwt.JwtProcessor, uc *biz.BffIamUseCase) *BffIamService {
	return &BffIamService{
		jwt: jwt,
		uc:  uc,
	}
}

func (s *BffIamService) DeleteOwnProfile(ctx context.Context, req *utils_v1.ActorRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	err := s.uc.DeleteOwnProfile(ctx, req)
	if err != nil {
		return nil, err
	}

	return &utils_v1.EmptyReply{}, nil
}
func (s *BffIamService) GetOwnProfile(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.UserFullReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	user, err := s.uc.GetOwnProfile(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *BffIamService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*iam_v1.UserReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	user, err := s.uc.GetUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *BffIamService) GetUserFull(ctx context.Context, req *v1.GetUserRequest) (*v1.UserFullReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	user, err := s.uc.GetUserFull(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *BffIamService) GetUsers(ctx context.Context, req *iam_v1.GetUsersRequest) (*iam_v1.GetUsersReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	users, err := s.uc.GetUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (s *BffIamService) UpdateOwnProfile(ctx context.Context, req *iam_v1.UpdateOwnProfileRequest) (*iam_v1.UserFullReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	user, err := s.uc.UpdateOwnProfile(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}
func (s *BffIamService) AuthByCode(ctx context.Context, req *iam_v1.AuthByCodeRequest) (*iam_v1.TokenReply, error) {
	token, err := s.uc.AuthByCode(ctx, req)
	if err != nil {
		return nil, err
	}

	return token, nil
}
func (s *BffIamService) AuthByPhone(ctx context.Context, req *iam_v1.AuthByPhoneRequest) (*iam_v1.AuthByPhoneReply, error) {
	authByTokenReply, err := s.uc.AuthByPhone(ctx, req)
	if err != nil {
		return nil, err
	}

	return authByTokenReply, nil
}
func (s *BffIamService) RefreshToken(ctx context.Context, req *iam_v1.TenantRequest) (*iam_v1.TokenReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	token, err := s.uc.RefreshToken(ctx, req)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s *BffIamService) GetPrivacy(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.PrivacyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	privacies, err := s.uc.GetPrivacy(ctx, req)
	if err != nil {
		return nil, err
	}

	return privacies, nil
}
func (s *BffIamService) UpdatePrivacy(ctx context.Context, req *iam_v1.PrivacyRequest) (*iam_v1.PrivacyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	privacies, err := s.uc.UpdatePrivacy(ctx, req)
	if err != nil {
		return nil, err
	}

	return privacies, nil
}

func (s *BffIamService) GetSettings(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.SettingsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	settings, err := s.uc.GetSettings(ctx, req)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (s *BffIamService) UpdateSettings(ctx context.Context, req *iam_v1.SettingsRequest) (*iam_v1.SettingsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	settings, err := s.uc.UpdateSettings(ctx, req)
	if err != nil {
		return nil, err
	}

	return settings, nil
}
