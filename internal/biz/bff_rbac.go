package biz

import (
	"context"

	"gitlab.calendaria.team/services/bff/admin/internal/data"
	rbac_v1 "gitlab.calendaria.team/services/rbac/api/rbac/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

// BffUseCase is a Greeter usecase.
type BffRbacUseCase struct {
	rbac *data.RbacRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffRbacUseCase(
	rbac *data.RbacRemote,
) (*BffRbacUseCase, error) {
	return &BffRbacUseCase{
		rbac: rbac,
	}, nil
}

func (uc *BffRbacUseCase) CreatePermission(ctx context.Context, req *rbac_v1.CreatePermissionRequest) (*rbac_v1.PermissionReply, error) {
	return uc.rbac.CreatePermission(ctx, req)
}

func (uc *BffRbacUseCase) UpdatePermission(ctx context.Context, req *rbac_v1.UpdatePermissionRequest) (*rbac_v1.PermissionReply, error) {
	return uc.rbac.UpdatePermission(ctx, req)
}

func (uc *BffRbacUseCase) DeletePermission(ctx context.Context, req *rbac_v1.PermissionRequest) (*utils_v1.EmptyReply, error) {
	return uc.rbac.DeletePermission(ctx, req)
}

func (uc *BffRbacUseCase) GetPermission(ctx context.Context, req *rbac_v1.PermissionRequest) (*rbac_v1.PermissionReply, error) {
	return uc.rbac.GetPermission(ctx, req)
}

func (uc *BffRbacUseCase) ListPermissions(ctx context.Context, req *rbac_v1.ListPermissionsRequest) (*rbac_v1.ListPermissionsReply, error) {
	return uc.rbac.ListPermissions(ctx, req)
}

func (uc *BffRbacUseCase) CreateRole(ctx context.Context, req *rbac_v1.CreateRoleRequest) (*rbac_v1.RoleReply, error) {
	return uc.rbac.CreateRole(ctx, req)
}

func (uc *BffRbacUseCase) UpdateRole(ctx context.Context, req *rbac_v1.UpdateRoleRequest) (*rbac_v1.RoleReply, error) {
	return uc.rbac.UpdateRole(ctx, req)
}

func (uc *BffRbacUseCase) DeleteRole(ctx context.Context, req *rbac_v1.RoleRequest) (*utils_v1.EmptyReply, error) {
	return uc.rbac.DeleteRole(ctx, req)
}

func (uc *BffRbacUseCase) GetRole(ctx context.Context, req *rbac_v1.RoleRequest) (*rbac_v1.RoleReply, error) {
	return uc.rbac.GetRole(ctx, req)
}

func (uc *BffRbacUseCase) ListRoles(ctx context.Context, req *rbac_v1.ListRolesRequest) (*rbac_v1.ListRolesReply, error) {
	return uc.rbac.ListRoles(ctx, req)
}

func (uc *BffRbacUseCase) AddPermissionToRole(ctx context.Context, req *rbac_v1.AddPermissionToRoleRequest) (*utils_v1.EmptyReply, error) {
	return uc.rbac.AddPermissionToRole(ctx, req)
}

func (uc *BffRbacUseCase) RemovePermissionFromRole(ctx context.Context, req *rbac_v1.RemovePermissionFromRoleRequest) (*utils_v1.EmptyReply, error) {
	return uc.rbac.RemovePermissionFromRole(ctx, req)
}

func (uc *BffRbacUseCase) ListRolePermissions(ctx context.Context, req *rbac_v1.RoleRequest) (*rbac_v1.RolePermissionsReply, error) {
	return uc.rbac.ListRolePermissions(ctx, req)
}

func (uc *BffRbacUseCase) CreateTeam(ctx context.Context, req *rbac_v1.CreateTeamRequest) (*rbac_v1.TeamReply, error) {
	return uc.rbac.CreateTeam(ctx, req)
}

func (uc *BffRbacUseCase) UpdateTeam(ctx context.Context, req *rbac_v1.UpdateTeamRequest) (*rbac_v1.TeamReply, error) {
	return uc.rbac.UpdateTeam(ctx, req)
}

func (uc *BffRbacUseCase) DeleteTeam(ctx context.Context, req *rbac_v1.TeamRequest) (*utils_v1.EmptyReply, error) {
	return uc.rbac.DeleteTeam(ctx, req)
}

func (uc *BffRbacUseCase) GetTeam(ctx context.Context, req *rbac_v1.TeamRequest) (*rbac_v1.TeamReply, error) {
	return uc.rbac.GetTeam(ctx, req)
}

func (uc *BffRbacUseCase) ListTeams(ctx context.Context, req *rbac_v1.ListTeamsRequest) (*rbac_v1.ListTeamsReply, error) {
	return uc.rbac.ListTeams(ctx, req)
}

func (uc *BffRbacUseCase) AssignRole(ctx context.Context, req *rbac_v1.AssignRoleRequest) (*utils_v1.EmptyReply, error) {
	return uc.rbac.AssignRole(ctx, req)
}

func (uc *BffRbacUseCase) UnassignRole(ctx context.Context, req *rbac_v1.AssignRequest) (*utils_v1.EmptyReply, error) {
	return uc.rbac.UnassignRole(ctx, req)
}

func (uc *BffRbacUseCase) ListAssigns(ctx context.Context, req *rbac_v1.ListAssignsRequest) (*rbac_v1.ListAssignsReply, error) {
	return uc.rbac.ListAssigns(ctx, req)
}

func (uc *BffRbacUseCase) CheckPermissions(ctx context.Context, req *rbac_v1.CheckPermissionsRequest) (*rbac_v1.CheckPermissionsReply, error) {
	return uc.rbac.CheckPermissions(ctx, req)
}
