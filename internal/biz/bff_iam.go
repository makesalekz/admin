package biz

import (
	"context"
	"slices"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v2/auth"

	"golang.org/x/exp/maps"
)

// BffUseCase is a Greeter usecase.
type BffIamUseCase struct {
	iam      *data.IamRemote
	contacts *data.ContactsRemote
	chats    *data.ChatsRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffIamUseCase(
	iam *data.IamRemote,
	contacts *data.ContactsRemote,
	chats *data.ChatsRemote,
) (*BffIamUseCase, error) {
	return &BffIamUseCase{
		iam:      iam,
		contacts: contacts,
		chats:    chats,
	}, nil
}

func (uc *BffIamUseCase) getUserContactLabel(ctx context.Context, userId int64) (*v1.ContactForIam, error) {
	labels, err := uc.contacts.GetLabelsByUserId(ctx, &contacts_v1.UserIdRequest{ActorId: auth.GetActorIdFromContext(ctx), UserId: userId})
	if err != nil {
		if contacts_v1.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	if len(labels.GetLabels()) == 0 {
		return nil, nil
	}

	contact := &v1.ContactForIam{Label: slices.MaxFunc(labels.GetLabels(), func(a, b string) int { return len(a) - len(b) })}

	return contact, nil
}

func (uc *BffIamUseCase) getChatMembership(ctx context.Context, userId int64) (*chats_v1.Membership, error) {
	chatMembership, err := uc.chats.GetDirectChatMembership(ctx, &chats_v1.DirectChatMembershipRequest{ActorId: auth.GetActorIdFromContext(ctx), UserId: userId})
	if err != nil {
		if chats_v1.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return chatMembership.GetMembership(), nil
}

func (uc *BffIamUseCase) includeRelations(ctx context.Context, users ...*v1.UserFullReply) error {
	userIds := make([]int64, len(users))
	for i, user := range users {
		userIds[i] = user.User.Id
	}

	relationsReply, err := uc.contacts.GetRelations(ctx, &contacts_v1.GetRelationsRequest{ActorId: auth.GetActorIdFromContext(ctx), UserIds: userIds})
	if err != nil {
		if contacts_v1.IsNotFound(err) {
			return nil
		}
		return err
	}

	relations := relationsReply.GetRelations()
	if relations == nil {
		return nil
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

		user.Relation = &v1.Relation{
			IsBlocked: relation.GetIsBlocked(),
			IsMuted:   relation.GetIsMuted(),
		}
	}

	return nil
}

func (uc *BffIamUseCase) GetUserFull(ctx context.Context, req *v1.GetUserRequest) (*v1.UserFullReply, error) {
	user, err := uc.iam.GetUserFull(ctx, &iam_v1.GetUserRequest{UserId: req.UserId})
	if err != nil {
		return nil, err
	}

	replyUser := &v1.UserFullReply{
		User:    user.GetUser(),
		Tenants: user.Tenants,
	}

	contactLabel, err := uc.getUserContactLabel(ctx, user.User.Id)
	if err != nil {
		return nil, err
	} else {
		replyUser.Contact = contactLabel
	}

	err = uc.includeRelations(ctx, replyUser)
	if err != nil {
		return replyUser, err
	}

	membership, err := uc.getChatMembership(ctx, user.User.Id)
	if err != nil {
		return nil, err
	} else {
		replyUser.CommonChat = membership
	}

	return replyUser, nil
}

func (uc *BffIamUseCase) ListUsers(ctx context.Context, req *v1.ListUsersRequest) (*v1.ListUsersReply, error) {
	users, err := uc.iam.GetUsers(ctx, v1ToIam(ctx, req))
	if err != nil {
		return nil, err
	}
	reply := &v1.ListUsersReply{
		Users: users.Users,
	}

	usersIds := make(map[int64]struct{}, len(users.Users))
	for _, user := range users.Users {
		usersIds[user.Id] = struct{}{}
	}

	if req.WithRelation {
		relations, err := uc.contacts.GetRelations(ctx, &contacts_v1.GetRelationsRequest{ActorId: auth.GetActorIdFromContext(ctx), UserIds: maps.Keys(usersIds)})
		if err != nil {
			return nil, err
		}
		reply.Relations = relations.Relations
	}

	return reply, nil
}

func (uc *BffIamUseCase) DeleteOwnProfile(ctx context.Context, req *utils_v1.ActorRequest) error {
	return uc.iam.DeleteOwnProfile(ctx, req)
}

func (uc *BffIamUseCase) GetOwnProfile(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.UserFullReply, error) {
	return uc.iam.GetOwnProfile(ctx, req)
}

func (uc *BffIamUseCase) UpdateOwnProfile(ctx context.Context, req *iam_v1.UpdateOwnProfileRequest) (*iam_v1.UserFullReply, error) {
	return uc.iam.UpdateOwnProfile(ctx, req)
}

func (uc *BffIamUseCase) AuthByCode(ctx context.Context, req *iam_v1.AuthByCodeRequest) (*iam_v1.TokenReply, error) {
	return uc.iam.AuthByCode(ctx, req)
}

func (uc *BffIamUseCase) AuthByPhone(ctx context.Context, req *iam_v1.AuthByPhoneRequest) (*iam_v1.AuthByPhoneReply, error) {
	return uc.iam.AuthByPhone(ctx, req)
}

func (uc *BffIamUseCase) RefreshToken(ctx context.Context, req *iam_v1.TenantRequest) (*iam_v1.TokenReply, error) {
	return uc.iam.RefreshToken(ctx, req)
}

func (uc *BffIamUseCase) GetPrivacy(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.PrivacyReply, error) {
	return uc.iam.GetPrivacy(ctx, req)
}

func (uc *BffIamUseCase) UpdatePrivacy(ctx context.Context, req *iam_v1.PrivacyRequest) (*iam_v1.PrivacyReply, error) {
	return uc.iam.UpdatePrivacy(ctx, req)
}

func (uc *BffIamUseCase) GetSettings(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.SettingsReply, error) {
	return uc.iam.GetSettings(ctx, req)
}

func (uc *BffIamUseCase) UpdateSettings(ctx context.Context, req *iam_v1.SettingsRequest) (*iam_v1.SettingsReply, error) {
	return uc.iam.UpdateSettings(ctx, req)
}

func (uc *BffIamUseCase) GetUser(ctx context.Context, req *iam_v1.GetUserRequest) (*iam_v1.UserReply, error) {
	return uc.iam.GetUser(ctx, req)
}

func v1ToIam(ctx context.Context, req *v1.ListUsersRequest) *iam_v1.GetUsersRequest {
	return &iam_v1.GetUsersRequest{
		ActorId:       auth.GetActorIdFromContext(ctx),
		Ids:           req.Ids,
		WithRelation:  req.WithRelation,
		WithPrivacies: req.WithPrivacies,
		WithVerified:  req.WithVerified,
	}
}
