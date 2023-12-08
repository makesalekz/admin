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

type UserItemShort struct {
	*iam_v1.UserShort
}

type AuthByPhoneItem struct {
	UserId int64
}

type TokenItem struct {
	AccessToken  string
	RefreshToken string
}

type SettingsItem struct {
	Settings map[string]string
}

type PrivacyItem struct {
	Settings map[string]string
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
	labels, err := uc.contacts.GetLabelsByUserId(ctx, userId)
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
	chatMembership, err := uc.chats.GetDirectChatMembership(ctx, userId)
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
	relations, err := uc.contacts.GetRelations(ctx, userIds)
	if err != nil {
		if contacts_v1.IsNotFound(err) {
			return nil, v1.ErrorRelationNotFound("there is not such relation")
		}
		return nil, err
	}

	return relations.GetRelations(), nil
}

func (uc *BffIamUseCase) DeleteOwnProfile(ctx context.Context) error {
	err := uc.iam.DeleteOwnProfile(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (uc *BffIamUseCase) GetOwnProfile(ctx context.Context) (*UserItem, error) {
	user, err := uc.iam.GetOwnProfile(ctx)
	if err != nil {
		return nil, err
	}

	return &UserItem{
		User: user.GetUser(),
	}, nil
}

func (uc *BffIamUseCase) GetUser(ctx context.Context, userId int64) (*UserItemShort, error) {
	user, err := uc.iam.GetUser(ctx, userId)
	if err != nil {
		return nil, err
	}

	return &UserItemShort{
		UserShort: user.GetUser(),
	}, nil
}

func (uc *BffIamUseCase) GetUserByFilter(ctx context.Context, filter data.GetUserFilterDto) (*UserItemShort, error) {
	user, err := uc.iam.GetUserByFilter(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &UserItemShort{
		UserShort: user.GetUser(),
	}, nil
}

func (uc *BffIamUseCase) GetUserByFilterFull(ctx context.Context, filter data.GetUserFilterDto) (*UserItem, error) {
	user, err := uc.iam.GetUserByFilterFull(ctx, filter)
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

func (uc *BffIamUseCase) GetUserFull(ctx context.Context, userId int64) (*UserItem, error) {
	user, err := uc.iam.GetUserFull(ctx, userId)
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

func (uc *BffIamUseCase) GetUsers(ctx context.Context, filter data.GetUsersFilterDto) ([]*UserItemShort, error) {
	users, err := uc.iam.GetUsers(ctx, filter)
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

func (uc *BffIamUseCase) UpdateOwnProfile(ctx context.Context, data data.UpdateUserDto) (*UserItem, error) {
	user, err := uc.iam.UpdateOwnProfile(ctx, data)
	if err != nil {
		return nil, err
	}

	return &UserItem{
		User: user.User,
	}, nil
}

func (uc *BffIamUseCase) AuthByCode(ctx context.Context, userId int64, code string) (*TokenItem, error) {
	token, err := uc.iam.AuthByCode(ctx, userId, code)
	if err != nil {
		return nil, err
	}

	return &TokenItem{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}, nil
}

func (uc *BffIamUseCase) AuthByPhone(ctx context.Context, phone string) (*AuthByPhoneItem, error) {
	authReply, err := uc.iam.AuthByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}

	return &AuthByPhoneItem{
		UserId: authReply.UserId,
	}, nil
}

func (uc *BffIamUseCase) RefreshToken(ctx context.Context, tenantId int64) (*TokenItem, error) {
	authReply, err := uc.iam.RefreshToken(ctx, tenantId)
	if err != nil {
		return nil, err
	}

	return &TokenItem{
		AccessToken:  authReply.AccessToken,
		RefreshToken: authReply.RefreshToken,
	}, nil
}

func (uc *BffIamUseCase) GetPrivacy(ctx context.Context) (*PrivacyItem, error) {
	privacies, err := uc.iam.GetPrivacy(ctx)
	if err != nil {
		return nil, err
	}

	return &PrivacyItem{
		Settings: privacies.Settings,
	}, nil
}

func (uc *BffIamUseCase) UpdatePrivacy(ctx context.Context, settings map[string]string) (*PrivacyItem, error) {
	privacies, err := uc.iam.UpdatePrivacy(ctx, settings)
	if err != nil {
		return nil, err
	}

	return &PrivacyItem{
		Settings: privacies.Settings,
	}, nil
}

func (uc *BffIamUseCase) GetSettings(ctx context.Context) (*SettingsItem, error) {
	settings, err := uc.iam.GetSettings(ctx)
	if err != nil {
		return nil, err
	}

	return &SettingsItem{
		Settings: settings.Settings,
	}, nil
}

func (uc *BffIamUseCase) UpdateSettings(ctx context.Context, settings map[string]string) (*SettingsItem, error) {
	settingsReply, err := uc.iam.UpdateSettings(ctx, settings)
	if err != nil {
		return nil, err
	}

	return &SettingsItem{
		Settings: settingsReply.Settings,
	}, nil
}
