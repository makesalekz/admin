package biz

import (
	"context"
	"slices"

	consul "github.com/go-kratos/consul/registry"
	"github.com/go-kratos/kratos/v2/log"
	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/config"
	"gitlab.calendaria.team/services/utils/v1/dialer"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
)

type UserItem struct {
	*iam_v1.User

	Relation   *contacts_v1.Relation
	Contact    *v1.Contact
	CommonChat *chats_v1.Membership
}

// BffUseCase is a Greeter usecase.
type BffIamUseCase struct {
	conf      *conf.Bootstrap
	log       *log.Helper
	discovery *consul.Registry
	jwt       *jwtp.JwtProcessor
	dialer    *dialer.Dialer
	iam       *data.IamRemote
	contacts  *data.ContactsRemote
	chats     *data.ChatsRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffIamUseCase(
	logger log.Logger,
	c *config.Config,
	jwt *jwtp.JwtProcessor,
	dialer *dialer.Dialer,
	iam *data.IamRemote,
	contacts *data.ContactsRemote,
	chats *data.ChatsRemote,
) (*BffIamUseCase, error) {
	return &BffIamUseCase{
		log:       log.NewHelper(logger),
		discovery: c.GetRegistry(),
		jwt:       jwt,
		dialer:    dialer,
		iam:       iam,
		contacts:  contacts,
		chats:     chats,
	}, nil
}

func (uc *BffIamUseCase) getUserContactLabel(ctx context.Context, userId int64) (*v1.Contact, error) {
	labels, err := uc.contacts.GetLabelsByUserId(ctx, &contacts_v1.GetLabelsByUserIdRequest{UserId: userId})
	if err != nil {
		if contacts_v1.IsNotFound(err) {
			return nil, v1.ErrorContactNotFound("there is not such contact")
		}
		return nil, err
	}

	contact := &v1.Contact{}
	if len(labels.GetLabels()) == 0 {
		return nil, v1.ErrorContactNotFound("there is not such contact")
	}

	label := slices.MaxFunc(labels.GetLabels(), func(a, b string) int { return len(a) - len(b) })
	contact.Label = label

	return contact, nil
}

func (uc *BffIamUseCase) getChatMembership(ctx context.Context, userId int64) (*chats_v1.Membership, error) {
	chatMembership, err := uc.chats.GetDirectChatMembership(ctx, &chats_v1.DirectChatMembershipRequest{UserId: userId})
	if err != nil {
		if chats_v1.IsNotFound(err) {
			return nil, v1.ErrorCommonChatNotFound("there is not such chat")
		}
		return nil, err
	}

	return chatMembership.GetMembership(), nil
}

func (uc *BffIamUseCase) includeRelations(ctx context.Context, users ...*UserItem) error {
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

func (uc *BffIamUseCase) getUsersRelations(ctx context.Context, userIds []int64) ([]*contacts_v1.Relation, error) {
	relations, err := uc.contacts.GetRelations(ctx, &contacts_v1.GetRelationsRequest{UserIds: userIds})
	if err != nil {
		if contacts_v1.IsNotFound(err) {
			return nil, v1.ErrorRelationNotFound("there is not such relation")
		}
		return nil, err
	}

	return relations.GetRelations(), nil
}

func (uc *BffIamUseCase) GetUserByFilterFull(ctx context.Context, req *iam_v1.GetUserByFilterRequest) (*UserItem, error) {
	user, err := uc.iam.GetUserByFilterFull(ctx, req)
	if err != nil {
		return nil, err
	}

	replyUser := &UserItem{
		User: user.GetUser(),
	}

	contactLabel, err := uc.getUserContactLabel(ctx, user.User.Id)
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

func (uc *BffIamUseCase) GetUserFull(ctx context.Context, req *iam_v1.GetUserRequest) (*UserItem, error) {
	user, err := uc.iam.GetUserFull(ctx, req)
	if err != nil {
		return nil, err
	}

	replyUser := &UserItem{
		User: user.GetUser(),
	}

	contactLabel, err := uc.getUserContactLabel(ctx, user.User.Id)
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

func (uc *BffIamUseCase) DeleteOwnProfile(ctx context.Context) error {
	return uc.iam.DeleteOwnProfile(ctx)
}

func (uc *BffIamUseCase) GetOwnProfile(ctx context.Context) (*iam_v1.UserFullReply, error) {
	return uc.iam.GetOwnProfile(ctx)
}

func (uc *BffIamUseCase) GetUser(ctx context.Context, req *iam_v1.GetUserRequest) (*iam_v1.UserReply, error) {
	return uc.iam.GetUser(ctx, req)
}

func (uc *BffIamUseCase) GetUserByFilter(ctx context.Context, req *iam_v1.GetUserByFilterRequest) (*iam_v1.UserReply, error) {
	return uc.iam.GetUserByFilter(ctx, req)
}

func (uc *BffIamUseCase) GetUsers(ctx context.Context, req *iam_v1.GetUsersRequest) (*iam_v1.GetUsersReply, error) {
	return uc.iam.GetUsers(ctx, req)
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

func (uc *BffIamUseCase) GetPrivacy(ctx context.Context, req *utils_v1.EmptyRequest) (*iam_v1.PrivacyReply, error) {
	return uc.iam.GetPrivacy(ctx, req)
}

func (uc *BffIamUseCase) UpdatePrivacy(ctx context.Context, req *iam_v1.PrivacyRequest) (*iam_v1.PrivacyReply, error) {
	return uc.iam.UpdatePrivacy(ctx, req)
}

func (uc *BffIamUseCase) GetSettings(ctx context.Context, req *utils_v1.EmptyRequest) (*iam_v1.SettingsReply, error) {
	return uc.iam.GetSettings(ctx, req)
}

func (uc *BffIamUseCase) UpdateSettings(ctx context.Context, req *iam_v1.SettingsRequest) (*iam_v1.SettingsReply, error) {
	return uc.iam.UpdateSettings(ctx, req)
}
