package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/dialer"
)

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
		Conn(ctx, nil)
}

func (r *IamRemote) GetAuthClient(ctx context.Context) (iam_v1.AuthClient, error) {
	return dialer.NewDialerBuilder(r.dialer, iam_v1.NewAuthClient).
		SetEndpoint(r.conf.Discovery.Iam).
		SetTimeout(r.conf.Discovery.IamTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *IamRemote) GetSettingsClient(ctx context.Context) (iam_v1.SettingsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, iam_v1.NewSettingsClient).
		SetEndpoint(r.conf.Discovery.Iam).
		SetTimeout(r.conf.Discovery.IamTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *IamRemote) GetPrivacyClient(ctx context.Context) (iam_v1.PrivacyClient, error) {
	return dialer.NewDialerBuilder(r.dialer, iam_v1.NewPrivacyClient).
		SetEndpoint(r.conf.Discovery.Iam).
		SetTimeout(r.conf.Discovery.IamTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *IamRemote) DeleteOwnProfile(ctx context.Context, req *utils_v1.ActorRequest) error {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	_, err = userClient.DeleteOwnProfile(ctx, req)
	if err != nil {
		return err
	}

	return nil
}

func (r *IamRemote) GetOwnProfile(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.UserFullReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	user, err := userClient.GetOwnProfile(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUser(ctx context.Context, req *iam_v1.GetUserRequest) (*iam_v1.UserReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	user, err := userClient.GetUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUserFull(ctx context.Context, req *iam_v1.GetUserRequest) (*iam_v1.UserFullReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	user, err := userClient.GetUserFull(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUserByFilter(ctx context.Context, req *iam_v1.GetUserByFilterRequest) (*iam_v1.UserReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	user, err := userClient.GetUserByFilter(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) ListUsers(ctx context.Context, req *v1.ListUsersRequest) (*iam_v1.UsersReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	users, err := userClient.ListUsers(ctx, v1ToIam(req))
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *IamRemote) GetUsers(ctx context.Context, req *iam_v1.GetUsersRequest) (*iam_v1.UsersReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	users, err := userClient.GetUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *IamRemote) UpdateOwnProfile(ctx context.Context, req *iam_v1.UpdateOwnProfileRequest) (*iam_v1.UserFullReply, error) {
	userClient, err := r.GetUsersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	user, err := userClient.UpdateOwnProfile(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) AuthByCode(ctx context.Context, req *iam_v1.AuthByCodeRequest) (*iam_v1.TokenReply, error) {
	authCient, err := r.GetAuthClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	token, err := authCient.AuthByCode(ctx, req)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (r *IamRemote) AuthByPhone(ctx context.Context, req *iam_v1.AuthByPhoneRequest) (*iam_v1.AuthByPhoneReply, error) {
	authCient, err := r.GetAuthClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	authReply, err := authCient.AuthByPhone(ctx, req)
	if err != nil {
		return nil, err
	}

	return authReply, nil
}

func (r *IamRemote) RefreshToken(ctx context.Context, req *iam_v1.TenantRequest) (*iam_v1.TokenReply, error) {
	authCient, err := r.GetAuthClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	authReply, err := authCient.RefreshToken(ctx, req)
	if err != nil {
		return nil, err
	}

	return authReply, nil
}

func (r *IamRemote) GetPrivacy(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.PrivacyReply, error) {
	privacyClient, err := r.GetPrivacyClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	privacies, err := privacyClient.GetPrivacy(ctx, req)
	if err != nil {
		return nil, err
	}

	return privacies, nil
}

func (r *IamRemote) UpdatePrivacy(ctx context.Context, req *iam_v1.PrivacyRequest) (*iam_v1.PrivacyReply, error) {
	privacyClient, err := r.GetPrivacyClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	privaciesReply, err := privacyClient.UpdatePrivacy(ctx, req)
	if err != nil {
		return nil, err
	}

	return privaciesReply, nil
}

func (r *IamRemote) GetSettings(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.SettingsReply, error) {
	settingsClient, err := r.GetSettingsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	settings, err := settingsClient.GetSettings(ctx, req)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (r *IamRemote) UpdateSettings(ctx context.Context, req *iam_v1.SettingsRequest) (*iam_v1.SettingsReply, error) {
	settingsClient, err := r.GetSettingsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	settingsReply, err := settingsClient.UpdateSettings(ctx, req)
	if err != nil {
		return nil, err
	}

	return settingsReply, nil
}

func v1ToIam(req *v1.ListUsersRequest) *iam_v1.ListUsersRequest {
	return &iam_v1.ListUsersRequest{
		Ids:           req.Ids,
		Phones:        req.Phones,
		Emails:        req.Emails,
		Search:        req.Search,
		WithPrivacies: req.WithPrivacies,
		WithVerified:  req.WithVerified,
		Sort:          req.Sort,
		Paginate:      req.Paginate,
	}
}
