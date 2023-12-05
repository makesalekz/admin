package biz

import (
	"context"
	"slices"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
)

func (uc *BffUseCase) getUserContactLabel(ctx context.Context, userId int64) (*v1.Contact, error) {
	contactClient, err := uc.dialer.Contacts(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("dialer.Users: %s", err.Error())
	}

	labels, err := contactClient.GetLabelsByUserId(ctx, &contacts_v1.GetLabelsByUserIdRequest{UserId: userId})
	if err != nil {
		if contacts_v1.IsNotFound(err) {
			return nil, v1.ErrorContactNotFound("there is not such contact")
		}
		return nil, v1.ErrorGrpcConnection("Contact user internal error")
	}

	contact := &v1.Contact{}
	if len(labels.GetLabels()) == 0 {
		return nil, v1.ErrorContactNotFound("there is not such contact")
	}

	label := slices.MaxFunc(labels.GetLabels(), func(a, b string) int { return len(a) - len(b) })
	contact.Label = label

	return contact, nil
}

func (uc *BffUseCase) getChatMembership(ctx context.Context, userId int64) (*chats_v1.Membership, error) {
	membersClient, err := uc.dialer.ChatMembers(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("dialer.Users: %s", err.Error())
	}

	chatMembership, err := membersClient.GetDirectChatMembership(ctx, &chats_v1.DirectChatMembershipRequest{UserId: userId})
	if err != nil {
		if chats_v1.IsNotFound(err) {
			return nil, v1.ErrorCommonChatNotFound("there is not such chat")
		}
		return nil, v1.ErrorGrpcConnection("dialer.Users: %s", err.Error())
	}

	return chatMembership.GetMembership(), nil
}

func (uc *BffUseCase) includeRelations(ctx context.Context, users ...*UserItem) error {
	userIds := make([]int64, len(users))
	for i, user := range users {
		userIds[i] = user.User.Id
	}

	relations, err := uc.getUsersRelations(ctx, userIds)
	if err != nil {
		if v1.IsRelationNotFound(err) {
			return nil
		}

		return err
	}

	relationMap := make(map[int64]*contacts_v1.Relation)
	for _, relation := range relations {
		relationMap[relation.GetUserId()] = relation
	}

	for _, user := range users {
		relation, ok := relationMap[user.User.Id]
		if !ok {
			continue
		}

		user.Relation = &contacts_v1.Relation{
			IsBlocked: relation.GetIsBlocked(),
			IsMuted:   relation.GetIsMuted(),
		}
	}

	return nil
}

func (uc *BffUseCase) getUsersRelations(ctx context.Context, userIds []int64) ([]*contacts_v1.Relation, error) {
	relationsClient, err := uc.dialer.Relations(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("dialer.Users: %s", err.Error())
	}

	relations, err := relationsClient.GetRelations(ctx, &contacts_v1.GetRelationsRequest{UserIds: userIds})
	if err != nil {
		if contacts_v1.IsNotFound(err) {
			return nil, v1.ErrorRelationNotFound("there is not such relation")
		}
		return nil, v1.ErrorGrpcConnection("dialer.Users: %s", err.Error())
	}

	return relations.GetRelations(), nil
}

func (uc *BffUseCase) DeleteOwnProfile(ctx context.Context) error {
	userClient, err := uc.dialer.Users(ctx)
	if err != nil {
		return v1.ErrorGrpcConnection("can't connect to iam: %v", err)
	}

	_, err = userClient.DeleteOwnProfile(ctx, &iam_v1.EmptyRequest{})
	if err != nil {
		return err
	}

	return nil
}

func (uc *BffUseCase) GetOwnProfile(ctx context.Context) (*UserItem, error) {
	userClient, err := uc.dialer.Users(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %v", err)
	}

	user, err := userClient.GetOwnProfile(ctx, &iam_v1.EmptyRequest{})
	if err != nil {
		return nil, err
	}

	return &UserItem{
		User: user.GetUser(),
	}, nil
}

func (uc *BffUseCase) GetUser(ctx context.Context, userId int64) (*UserItemShort, error) {
	userClient, err := uc.dialer.Users(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %v", err)
	}

	user, err := userClient.GetUser(ctx, &iam_v1.GetUserRequest{UserId: userId})
	if err != nil {
		return nil, err
	}

	return &UserItemShort{
		UserShort: user.GetUser(),
	}, nil
}

func (uc *BffUseCase) GetUserByFilter(ctx context.Context, filter data.GetUserFilterDto) (*UserItemShort, error) {
	userClient, err := uc.dialer.Users(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %v", err)
	}

	var search *iam_v1.SearchFilter
	if filter.Phone != "" {
		search = &iam_v1.SearchFilter{
			Fields: &iam_v1.SearchFilter_Phone{Phone: filter.Phone},
		}
	} else if filter.Email != "" {
		search = &iam_v1.SearchFilter{
			Fields: &iam_v1.SearchFilter_Email{Email: filter.Email},
		}
	}

	user, err := userClient.GetUserByFilter(ctx, &iam_v1.GetUserByFilterRequest{
		Search: search,
	})
	if err != nil {
		return nil, err
	}

	return &UserItemShort{
		UserShort: user.GetUser(),
	}, nil
}

func (uc *BffUseCase) GetUserByFilterFull(ctx context.Context, filter data.GetUserFilterDto) (*UserItem, error) {
	userClient, err := uc.dialer.Users(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %v", err)
	}

	var search *iam_v1.SearchFilter
	if filter.Phone != "" {
		search = &iam_v1.SearchFilter{
			Fields: &iam_v1.SearchFilter_Phone{Phone: filter.Phone},
		}
	} else if filter.Email != "" {
		search = &iam_v1.SearchFilter{
			Fields: &iam_v1.SearchFilter_Email{Email: filter.Email},
		}
	}

	user, err := userClient.GetUserByFilterFull(ctx, &iam_v1.GetUserByFilterRequest{
		Search: search,
	})
	if err != nil {
		return nil, err
	}

	replyUser := &UserItem{
		User: user.GetUser(),
	}

	contactLabel, err := uc.getUserContactLabel(ctx, filter.UserId)
	if err != nil {
		if !v1.IsContactNotFound(err) {
			return nil, err
		}
	} else {
		replyUser.Contact = &v1.Contact{Label: contactLabel.Label}
	}

	err = uc.includeRelations(ctx, replyUser)
	if err != nil {
		return replyUser, err
	}

	membership, err := uc.getChatMembership(ctx, user.User.Id)
	if err != nil {
		if !v1.IsCommonChatNotFound(err) {
			return nil, err
		}
	} else {
		replyUser.CommonChat = membership
	}

	return replyUser, nil
}

func (uc *BffUseCase) GetUserFull(ctx context.Context, userId int64) (*UserItem, error) {
	userClient, err := uc.dialer.Users(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %v", err)
	}

	user, err := userClient.GetUserFull(ctx, &iam_v1.GetUserRequest{UserId: userId})
	if err != nil {
		return nil, err
	}

	replyUser := &UserItem{
		User: user.GetUser(),
	}

	contactLabel, err := uc.getUserContactLabel(ctx, userId)
	if err != nil {
		if !v1.IsContactNotFound(err) {
			return nil, err
		}
	} else {
		replyUser.Contact = &v1.Contact{Label: contactLabel.Label}
	}

	err = uc.includeRelations(ctx, replyUser)
	if err != nil {
		return replyUser, err
	}

	membership, err := uc.getChatMembership(ctx, user.User.Id)
	if err != nil {
		if !v1.IsCommonChatNotFound(err) {
			return nil, err
		}
	} else {
		replyUser.CommonChat = membership
	}

	return replyUser, nil
}

func (uc *BffUseCase) GetUsers(ctx context.Context, filter data.GetUsersFilterDto) ([]*UserItemShort, error) {
	userClient, err := uc.dialer.Users(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %v", err)
	}

	users, err := userClient.GetUsers(ctx, &iam_v1.GetUsersRequest{
		Ids:    filter.UsersIds,
		Emails: filter.Emails,
		Phones: filter.Phones,
	})
	if err != nil {
		return nil, err
	}

	replyUsers := make([]*UserItemShort, len(users.Users))

	for i, user := range users.Users {
		replyUsers[i] = &UserItemShort{
			UserShort: user,
		}
	}

	return replyUsers, nil
}

func (uc *BffUseCase) UpdateOwnProfile(ctx context.Context, data data.UpdateUserDto) (*UserItem, error) {
	userClient, err := uc.dialer.Users(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %v", err)
	}

	user, err := userClient.UpdateOwnProfile(ctx, &iam_v1.UpdateOwnProfileRequest{
		Name:     data.Name,
		Bio:      data.Bio,
		Avatar:   data.Avatar,
		Timezone: data.Timezone,
	})
	if err != nil {
		return nil, err
	}

	return &UserItem{
		User: user.User,
	}, nil
}
