package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/dialer"
)

type UpdateUserDto struct {
	Name     string
	Bio      string
	Avatar   string
	Timezone string
}
type GetUserFilterDto struct {
	UserId int64
	Phone  string
	Email  string
}

type GetUsersFilterDto struct {
	UsersIds []int64
	Phones   []string
	Emails   []string
}

type IamRemote struct {
	dialer *dialer.Dialer
	conf   *conf.Bootstrap
}

func NewIamRemote(dialer *dialer.Dialer, conf *conf.Bootstrap) (*IamRemote, error) {
	return &IamRemote{
		dialer: dialer,
		conf:   conf,
	}, nil
}

func (r *IamRemote) GetUsersClient(ctx context.Context) (iam_v1.UsersClient, error) {
	return dialer.NewDialerBuilder(r.dialer, iam_v1.NewUsersClient).
		SetEndpoint(r.conf.Discovery.Iam).
		SetTimeout(r.conf.Discovery.IamTimeout.AsDuration()).
		Conn(ctx)
}

func (r *IamRemote) GetAuthClient(ctx context.Context) (iam_v1.AuthClient, error) {
	return dialer.NewDialerBuilder(r.dialer, iam_v1.NewAuthClient).
		SetEndpoint(r.conf.Discovery.Iam).
		SetTimeout(r.conf.Discovery.IamTimeout.AsDuration()).
		Conn(ctx)
}

func (r *IamRemote) GetSettingsClient(ctx context.Context) (iam_v1.SettingsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, iam_v1.NewSettingsClient).
		SetEndpoint(r.conf.Discovery.Iam).
		SetTimeout(r.conf.Discovery.IamTimeout.AsDuration()).
		Conn(ctx)
}

func (r *IamRemote) GetPrivacyClient(ctx context.Context) (iam_v1.PrivacyClient, error) {
	return dialer.NewDialerBuilder(r.dialer, iam_v1.NewPrivacyClient).
		SetEndpoint(r.conf.Discovery.Iam).
		SetTimeout(r.conf.Discovery.IamTimeout.AsDuration()).
		Conn(ctx)
}

func (r *IamRemote) DeleteOwnProfile(ctx context.Context) error {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	_, err = userClient.DeleteOwnProfile(ctx, &utils_v1.EmptyRequest{})
	if err != nil {
		return err
	}

	return nil
}

func (r *IamRemote) GetOwnProfile(ctx context.Context) (*iam_v1.UserFullReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	user, err := userClient.GetOwnProfile(ctx, &utils_v1.EmptyRequest{})
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUser(ctx context.Context, userId int64) (*iam_v1.UserReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	user, err := userClient.GetUser(ctx, &iam_v1.GetUserRequest{UserId: userId})
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUserByFilter(ctx context.Context, filter GetUserFilterDto) (*iam_v1.UserReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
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

	return user, nil
}

func (r *IamRemote) GetUserByFilterFull(ctx context.Context, filter GetUserFilterDto) (*iam_v1.UserFullReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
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

	return user, nil
}

func (r *IamRemote) GetUserFull(ctx context.Context, userId int64) (*iam_v1.UserFullReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	user, err := userClient.GetUserFull(ctx, &iam_v1.GetUserRequest{UserId: userId})
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUsers(ctx context.Context, filter GetUsersFilterDto) (*iam_v1.GetUsersReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	users, err := userClient.GetUsers(ctx, &iam_v1.GetUsersRequest{
		Ids:    filter.UsersIds,
		Emails: filter.Emails,
		Phones: filter.Phones,
	})
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *IamRemote) UpdateOwnProfile(ctx context.Context, data UpdateUserDto) (*iam_v1.UserFullReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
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

	return user, nil
}

func (r *IamRemote) AuthByCode(ctx context.Context, userId int64, code string) (*iam_v1.TokenReply, error) {
	authCient, err := r.GetAuthClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	token, err := authCient.AuthByCode(ctx, &iam_v1.AuthByCodeRequest{UserId: userId, Code: code})
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (r *IamRemote) AuthByPhone(ctx context.Context, phone string) (*iam_v1.AuthByPhoneReply, error) {
	authCient, err := r.GetAuthClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	authReply, err := authCient.AuthByPhone(ctx, &iam_v1.AuthByPhoneRequest{Phone: phone})
	if err != nil {
		return nil, err
	}

	return authReply, nil
}

func (r *IamRemote) RefreshToken(ctx context.Context, tenantId int64) (*iam_v1.TokenReply, error) {
	authCient, err := r.GetAuthClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	authReply, err := authCient.RefreshToken(ctx, &iam_v1.TenantRequest{TenantId: tenantId})
	if err != nil {
		return nil, err
	}

	return authReply, nil
}

func (r *IamRemote) GetPrivacy(ctx context.Context) (*iam_v1.PrivacyReply, error) {
	privacyClient, err := r.GetPrivacyClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	privacies, err := privacyClient.GetPrivacy(ctx, &utils_v1.EmptyRequest{})
	if err != nil {
		return nil, err
	}

	return privacies, nil
}

func (r *IamRemote) UpdatePrivacy(ctx context.Context, settings map[string]string) (*iam_v1.PrivacyReply, error) {
	privacyClient, err := r.GetPrivacyClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	privaciesReply, err := privacyClient.UpdatePrivacy(ctx, &iam_v1.PrivacyRequest{Settings: settings})
	if err != nil {
		return nil, err
	}

	return privaciesReply, nil
}

func (r *IamRemote) GetSettings(ctx context.Context) (*iam_v1.SettingsReply, error) {
	settingsClient, err := r.GetSettingsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	settings, err := settingsClient.GetSettings(ctx, &utils_v1.EmptyRequest{})
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (r *IamRemote) UpdateSettings(ctx context.Context, settings map[string]string) (*iam_v1.SettingsReply, error) {
	settingsClient, err := r.GetSettingsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	settingsReply, err := settingsClient.UpdateSettings(ctx, &iam_v1.SettingsRequest{Settings: settings})
	if err != nil {
		return nil, err
	}

	return settingsReply, nil
}
