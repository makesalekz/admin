package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
)

func (s *BffMobileService) DeleteOwnProfile(ctx context.Context, req *v1.EmptyRequest) (*v1.EmptyReply, error) {
	err := s.uc.DeleteOwnProfile(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.EmptyReply{}, nil
}
func (s *BffMobileService) GetOwnProfile(ctx context.Context, req *v1.EmptyRequest) (*v1.UserFullReply, error) {
	user, err := s.uc.GetOwnProfile(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.UserFullReply{User: user.User}, nil
}

func (s *BffMobileService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.UserReply, error) {
	user, err := s.uc.GetUser(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	return &v1.UserReply{User: user.UserShort}, nil
}

func (s *BffMobileService) GetUserByFilter(ctx context.Context, req *v1.GetUserByFilterRequest) (*v1.UserReply, error) {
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

func (s *BffMobileService) GetUserByFilterFull(ctx context.Context, req *v1.GetUserByFilterRequest) (*v1.UserFullReply, error) {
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

func (s *BffMobileService) GetUserFull(ctx context.Context, req *v1.GetUserRequest) (*v1.UserFullReply, error) {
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

func (s *BffMobileService) GetUsers(ctx context.Context, req *v1.GetUsersRequest) (*v1.GetUsersReply, error) {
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

func (s *BffMobileService) UpdateOwnProfile(ctx context.Context, req *v1.UpdateOwnProfileRequest) (*v1.UserFullReply, error) {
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

func userItemsToV1ShortUser(users []*biz.UserItemShort) []*iam_v1.UserShort {
	replyUsers := make([]*iam_v1.UserShort, len(users))
	for i, user := range users {
		replyUsers[i] = user.UserShort
	}

	return replyUsers
}
