package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffIamService struct {
	v1.UnimplementedBffIamServer

	uc *biz.BffIamUseCase
}

func NewBffIamService(uc *biz.BffIamUseCase) *BffIamService {
	return &BffIamService{
		uc: uc,
	}
}

func (s *BffIamService) DeleteOwnProfile(ctx context.Context, req *utils_v1.EmptyRequest) (*utils_v1.EmptyReply, error) {
	err := s.uc.DeleteOwnProfile(ctx)
	if err != nil {
		return nil, err
	}

	return &utils_v1.EmptyReply{}, nil
}
func (s *BffIamService) GetOwnProfile(ctx context.Context, req *utils_v1.EmptyRequest) (*v1.UserFullReply, error) {
	user, err := s.uc.GetOwnProfile(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.UserFullReply{User: user.User}, nil
}

func (s *BffIamService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.UserReply, error) {
	user, err := s.uc.GetUser(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	return &v1.UserReply{User: user.UserShort}, nil
}

func (s *BffIamService) GetUserByFilter(ctx context.Context, req *v1.GetUserByFilterRequest) (*v1.UserReply, error) {
	user, err := s.uc.GetUserByFilter(ctx,
		data.GetUserFilterDto{
			Phone: req.Search.GetPhone(),
			Email: req.Search.GetEmail(),
		},
	)
	if err != nil {
		return nil, err
	}

	return &v1.UserReply{User: user.UserShort}, nil
}

func (s *BffIamService) GetUserByFilterFull(ctx context.Context, req *v1.GetUserByFilterRequest) (*v1.UserFullReply, error) {
	user, err := s.uc.GetUserByFilterFull(ctx,
		data.GetUserFilterDto{
			Phone: req.Search.GetPhone(),
			Email: req.Search.GetEmail(),
		},
	)
	if err != nil {
		return nil, err
	}

	return &v1.UserFullReply{
		User:       user.User,
		Relation:   data.FromContactsToV1(user.Relation),
		Contact:    user.Contact,
		CommonChat: user.CommonChat,
	}, nil
}

func (s *BffIamService) GetUserFull(ctx context.Context, req *v1.GetUserRequest) (*v1.UserFullReply, error) {
	user, err := s.uc.GetUserFull(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	return &v1.UserFullReply{
		User:       user.User,
		Relation:   data.FromContactsToV1(user.Relation),
		Contact:    user.Contact,
		CommonChat: user.CommonChat,
	}, nil
}

func (s *BffIamService) GetUsers(ctx context.Context, req *v1.GetUsersRequest) (*v1.GetUsersReply, error) {
	users, err := s.uc.GetUsers(ctx, data.GetUsersFilterDto{
		UsersIds: req.Ids,
		Emails:   req.Emails,
		Phones:   req.Phones,
	})
	if err != nil {
		return nil, err
	}

	return &v1.GetUsersReply{
		Users: userItemsToV1ShortUser(users),
	}, nil
}

func (s *BffIamService) UpdateOwnProfile(ctx context.Context, req *v1.UpdateOwnProfileRequest) (*v1.UserFullReply, error) {
	user, err := s.uc.UpdateOwnProfile(ctx,
		data.UpdateUserDto{
			Name:     req.Name,
			Bio:      req.Bio,
			Avatar:   req.Avatar,
			Timezone: req.Timezone,
		})
	if err != nil {
		return nil, err
	}

	return &v1.UserFullReply{
		User: user.User,
	}, nil
}
func (s *BffIamService) AuthByCode(ctx context.Context, req *v1.AuthByCodeRequest) (*v1.TokenReply, error) {
	token, err := s.uc.AuthByCode(ctx, req.UserId, req.Code)
	if err != nil {
		return nil, err
	}

	return &v1.TokenReply{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}, nil
}
func (s *BffIamService) AuthByPhone(ctx context.Context, req *v1.AuthByPhoneRequest) (*v1.AuthByPhoneReply, error) {
	authByTokenReply, err := s.uc.AuthByPhone(ctx, req.Phone)
	if err != nil {
		return nil, err
	}

	return &v1.AuthByPhoneReply{
		UserId: authByTokenReply.UserId,
	}, nil
}
func (s *BffIamService) RefreshToken(ctx context.Context, req *v1.TenantRequest) (*v1.TokenReply, error) {
	token, err := s.uc.RefreshToken(ctx, req.TenantId)
	if err != nil {
		return nil, err
	}

	return &v1.TokenReply{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}, nil
}

func (s *BffIamService) GetPrivacy(ctx context.Context, req *utils_v1.EmptyRequest) (*v1.PrivacyReply, error) {
	privacies, err := s.uc.GetPrivacy(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.PrivacyReply{
		Settings: privacies.Settings,
	}, nil
}
func (s *BffIamService) UpdatePrivacy(ctx context.Context, req *v1.PrivacyRequest) (*v1.PrivacyReply, error) {
	privacies, err := s.uc.UpdatePrivacy(ctx, req.Settings)
	if err != nil {
		return nil, err
	}

	return &v1.PrivacyReply{
		Settings: privacies.Settings,
	}, nil
}

func (s *BffIamService) GetSettings(ctx context.Context, req *utils_v1.EmptyRequest) (*v1.SettingsReply, error) {
	settings, err := s.uc.GetSettings(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.SettingsReply{
		Settings: settings.Settings,
	}, nil
}

func (s *BffIamService) UpdateSettings(ctx context.Context, req *v1.SettingsRequest) (*v1.SettingsReply, error) {
	settings, err := s.uc.UpdateSettings(ctx, req.Settings)
	if err != nil {
		return nil, err
	}

	return &v1.SettingsReply{
		Settings: settings.Settings,
	}, nil
}

func userItemsToV1ShortUser(users []*biz.UserItemShort) []*iam_v1.UserShort {
	replyUsers := make([]*iam_v1.UserShort, len(users))
	for i, user := range users {
		replyUsers[i] = user.UserShort
	}

	return replyUsers
}
