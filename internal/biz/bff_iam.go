package biz

import (
	"context"

	"gitlab.calendaria.team/services/bff/admin/internal/data"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

// BffUseCase is a Greeter usecase.
type BffIamUseCase struct {
	iam *data.IamRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffIamUseCase(
	iam *data.IamRemote,
) (*BffIamUseCase, error) {
	return &BffIamUseCase{
		iam: iam,
	}, nil
}

func (uc *BffIamUseCase) GetUserFull(ctx context.Context, req *iam_v1.GetUserRequest) (*iam_v1.UserFullReply, error) {
	return uc.iam.GetUserFull(ctx, req)
}

func (uc *BffIamUseCase) ListUsers(ctx context.Context, req *iam_v1.ListUsersRequest) (*iam_v1.UsersReply, error) {
	return uc.iam.ListUsers(ctx, req)
}

func (uc *BffIamUseCase) DeleteOwnProfile(ctx context.Context, req *utils_v1.EmptyRequest) error {
	return uc.iam.DeleteOwnProfile(ctx, req)
}

func (uc *BffIamUseCase) GetOwnProfile(ctx context.Context, req *utils_v1.EmptyRequest) (*iam_v1.UserFullReply, error) {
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

func (uc *BffIamUseCase) GetUser(ctx context.Context, req *iam_v1.GetUserRequest) (*iam_v1.UserReply, error) {
	return uc.iam.GetUser(ctx, req)
}
