package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/config"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

type IamRemote struct {
	dialer *dialer.Dialer
}

func NewIamRemote(
	conf *conf.Bootstrap,
	c *config.Config,
	jwt *jwtp.JwtProcessor,
) (*IamRemote, error) {
	dialer, err := dialer.NewServiceDialer(c, jwt, "iam", conf.Discovery.Iam)
	if err != nil {
		return nil, err
	}

	return &IamRemote{
		dialer: dialer,
	}, nil
}

func (r *IamRemote) getUsersClient(ctx context.Context) (iam_v1.UsersClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	return iam_v1.NewUsersClient(conn), nil
}

func (r *IamRemote) getAuthClient(ctx context.Context) (iam_v1.AuthClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	return iam_v1.NewAuthClient(conn), nil
}

func (r *IamRemote) getSettingsClient(ctx context.Context) (iam_v1.SettingsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	return iam_v1.NewSettingsClient(conn), nil
}

func (r *IamRemote) getPrivacyClient(ctx context.Context) (iam_v1.PrivacyClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to iam: %s", err.Error())
	}

	return iam_v1.NewPrivacyClient(conn), nil
}

func (r *IamRemote) DeleteOwnProfile(ctx context.Context, req *utils_v1.ActorRequest) error {
	userClient, err := r.getUsersClient(ctx)
	if err != nil {
		return err
	}

	_, err = userClient.DeleteOwnProfile(ctx, req)
	if err != nil {
		return err
	}

	return nil
}

func (r *IamRemote) GetOwnProfile(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.UserFullReply, error) {
	userClient, err := r.getUsersClient(ctx)
	if err != nil {
		return nil, err
	}

	user, err := userClient.GetOwnProfile(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUser(ctx context.Context, req *iam_v1.GetUserRequest) (*iam_v1.UserReply, error) {
	userClient, err := r.getUsersClient(ctx)
	if err != nil {
		return nil, err
	}

	user, err := userClient.GetUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUserFull(ctx context.Context, req *iam_v1.GetUserRequest) (*iam_v1.UserFullReply, error) {
	userClient, err := r.getUsersClient(ctx)
	if err != nil {
		return nil, err
	}

	user, err := userClient.GetUserFull(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUserByFilter(ctx context.Context, req *iam_v1.GetUserByFilterRequest) (*iam_v1.UserReply, error) {
	userClient, err := r.getUsersClient(ctx)
	if err != nil {
		return nil, err
	}

	user, err := userClient.GetUserByFilter(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) GetUsers(ctx context.Context, req *iam_v1.GetUsersRequest) (*iam_v1.GetUsersReply, error) {
	userClient, err := r.getUsersClient(ctx)
	if err != nil {
		return nil, err
	}

	users, err := userClient.GetUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *IamRemote) UpdateOwnProfile(ctx context.Context, req *iam_v1.UpdateOwnProfileRequest) (*iam_v1.UserFullReply, error) {
	userClient, err := r.getUsersClient(ctx)
	if err != nil {
		return nil, err
	}

	user, err := userClient.UpdateOwnProfile(ctx, req)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *IamRemote) AuthByCode(ctx context.Context, req *iam_v1.AuthByCodeRequest) (*iam_v1.TokenReply, error) {
	authCient, err := r.getAuthClient(ctx)
	if err != nil {
		return nil, err
	}

	token, err := authCient.AuthByCode(ctx, req)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (r *IamRemote) AuthByPhone(ctx context.Context, req *iam_v1.AuthByPhoneRequest) (*iam_v1.AuthByPhoneReply, error) {
	authCient, err := r.getAuthClient(ctx)
	if err != nil {
		return nil, err
	}

	authReply, err := authCient.AuthByPhone(ctx, req)
	if err != nil {
		return nil, err
	}

	return authReply, nil
}

func (r *IamRemote) RefreshToken(ctx context.Context, req *iam_v1.TenantRequest) (*iam_v1.TokenReply, error) {
	authCient, err := r.getAuthClient(ctx)
	if err != nil {
		return nil, err
	}

	authReply, err := authCient.RefreshToken(ctx, req)
	if err != nil {
		return nil, err
	}

	return authReply, nil
}

func (r *IamRemote) GetPrivacy(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.PrivacyReply, error) {
	privacyClient, err := r.getPrivacyClient(ctx)
	if err != nil {
		return nil, err
	}

	privacies, err := privacyClient.GetPrivacy(ctx, req)
	if err != nil {
		return nil, err
	}

	return privacies, nil
}

func (r *IamRemote) UpdatePrivacy(ctx context.Context, req *iam_v1.PrivacyRequest) (*iam_v1.PrivacyReply, error) {
	privacyClient, err := r.getPrivacyClient(ctx)
	if err != nil {
		return nil, err
	}

	privaciesReply, err := privacyClient.UpdatePrivacy(ctx, req)
	if err != nil {
		return nil, err
	}

	return privaciesReply, nil
}

func (r *IamRemote) GetSettings(ctx context.Context, req *utils_v1.ActorRequest) (*iam_v1.SettingsReply, error) {
	settingsClient, err := r.getSettingsClient(ctx)
	if err != nil {
		return nil, err
	}

	settings, err := settingsClient.GetSettings(ctx, req)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (r *IamRemote) UpdateSettings(ctx context.Context, req *iam_v1.SettingsRequest) (*iam_v1.SettingsReply, error) {
	settingsClient, err := r.getSettingsClient(ctx)
	if err != nil {
		return nil, err
	}

	settingsReply, err := settingsClient.UpdateSettings(ctx, req)
	if err != nil {
		return nil, err
	}

	return settingsReply, nil
}
