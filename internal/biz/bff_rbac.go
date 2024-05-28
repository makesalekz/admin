package biz

import (
	"context"

	"gitlab.calendaria.team/services/bff/admin/internal/data"
	rbac_v1 "gitlab.calendaria.team/services/rbac/api/rbac/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffRbacUseCase struct {
	rbac *data.RbacRemote
}

func NewBffRbacUseCase(
	rbac *data.RbacRemote,
) (*BffRbacUseCase, error) {
	return &BffRbacUseCase{
		rbac: rbac,
	}, nil
}

/* Permissions – check permissions locally on RBAC service */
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

/* Roles */
func (uc *BffRbacUseCase) CreateRole(ctx context.Context, req *rbac_v1.CreateRoleRequest) (*rbac_v1.RoleReply, error) {
	permissionToCheck := "admin.role.create"
	if req.IsSystem {
		permissionToCheck = "admin.role_system.create"
	}

	_, err := uc.rbac.CheckMetaPermissions(ctx, permissionToCheck)
	if err != nil {
		return nil, err
	}

	return uc.rbac.CreateRole(ctx, req)
}

func (uc *BffRbacUseCase) UpdateRole(ctx context.Context, req *rbac_v1.UpdateRoleRequest) (*rbac_v1.RoleReply, error) {
	reply, err := uc.rbac.GetRole(ctx, &rbac_v1.RoleRequest{RoleId: req.RoleId})
	if err != nil {
		return nil, err
	}

	permissionToCheck := "admin.role.update"
	if reply.Role.IsSystem {
		permissionToCheck = "admin.role_system.update"
	}

	_, err = uc.rbac.CheckMetaPermissions(ctx, permissionToCheck)
	if err != nil {
		return nil, err
	}

	return uc.rbac.UpdateRole(ctx, req)
}

func (uc *BffRbacUseCase) DeleteRole(ctx context.Context, req *rbac_v1.RoleRequest) (*utils_v1.EmptyReply, error) {
	reply, err := uc.rbac.GetRole(ctx, &rbac_v1.RoleRequest{RoleId: req.RoleId})
	if err != nil {
		return nil, err
	}

	permissionToCheck := "admin.role.delete"
	if reply.Role.IsSystem {
		permissionToCheck = "admin.role_system.delete"
	}

	_, err = uc.rbac.CheckMetaPermissions(ctx, permissionToCheck)
	if err != nil {
		return nil, err
	}

	return uc.rbac.DeleteRole(ctx, req)
}

func (uc *BffRbacUseCase) GetRole(ctx context.Context, req *rbac_v1.RoleRequest) (*rbac_v1.RoleReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.role.read")
	if err != nil {
		return nil, err
	}

	return uc.rbac.GetRole(ctx, req)
}

func (uc *BffRbacUseCase) ListRoles(ctx context.Context, req *rbac_v1.ListRolesRequest) (*rbac_v1.ListRolesReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.role.read")
	if err != nil {
		return nil, err
	}

	return uc.rbac.ListRoles(ctx, req)
}

func (uc *BffRbacUseCase) AddPermissionToRole(ctx context.Context, req *rbac_v1.AddPermissionToRoleRequest) (*utils_v1.EmptyReply, error) {
	reply, err := uc.rbac.GetRole(ctx, &rbac_v1.RoleRequest{RoleId: req.RoleId})
	if err != nil {
		return nil, err
	}

	permissionToCheck := "admin.role.update"
	if reply.Role.IsSystem {
		permissionToCheck = "admin.role_system.update"
	}

	_, err = uc.rbac.CheckMetaPermissions(ctx, permissionToCheck)
	if err != nil {
		return nil, err
	}

	return uc.rbac.AddPermissionToRole(ctx, req)
}

func (uc *BffRbacUseCase) RemovePermissionFromRole(ctx context.Context, req *rbac_v1.RemovePermissionFromRoleRequest) (*utils_v1.EmptyReply, error) {
	reply, err := uc.rbac.GetRole(ctx, &rbac_v1.RoleRequest{RoleId: req.RoleId})
	if err != nil {
		return nil, err
	}

	permissionToCheck := "admin.role.update"
	if reply.Role.IsSystem {
		permissionToCheck = "admin.role_system.update"
	}

	_, err = uc.rbac.CheckMetaPermissions(ctx, permissionToCheck)
	if err != nil {
		return nil, err
	}

	return uc.rbac.RemovePermissionFromRole(ctx, req)
}

func (uc *BffRbacUseCase) ListRolePermissions(ctx context.Context, req *rbac_v1.RoleRequest) (*rbac_v1.RolePermissionsReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.role.read")
	if err != nil {
		return nil, err
	}

	return uc.rbac.ListRolePermissions(ctx, req)
}

/* Teams */
func (uc *BffRbacUseCase) CreateTeam(ctx context.Context, req *rbac_v1.CreateTeamRequest) (*rbac_v1.TeamReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.team.create")
	if err != nil {
		return nil, err
	}

	return uc.rbac.CreateTeam(ctx, req)
}

func (uc *BffRbacUseCase) UpdateTeam(ctx context.Context, req *rbac_v1.UpdateTeamRequest) (*rbac_v1.TeamReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.team.update")
	if err != nil {
		return nil, err
	}

	return uc.rbac.UpdateTeam(ctx, req)
}

func (uc *BffRbacUseCase) DeleteTeam(ctx context.Context, req *rbac_v1.TeamRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.team.delete")
	if err != nil {
		return nil, err
	}

	return uc.rbac.DeleteTeam(ctx, req)
}

func (uc *BffRbacUseCase) GetTeam(ctx context.Context, req *rbac_v1.TeamRequest) (*rbac_v1.TeamReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.team.read")
	if err != nil {
		return nil, err
	}

	return uc.rbac.GetTeam(ctx, req)
}

func (uc *BffRbacUseCase) ListTeams(ctx context.Context, req *rbac_v1.ListTeamsRequest) (*rbac_v1.ListTeamsReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.team.read")
	if err != nil {
		return nil, err
	}

	return uc.rbac.ListTeams(ctx, req)
}

/* Assigns */
func (uc *BffRbacUseCase) AssignRole(ctx context.Context, req *rbac_v1.AssignRoleRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.role.assign")
	if err != nil {
		return nil, err
	}

	return uc.rbac.AssignRole(ctx, req)
}

func (uc *BffRbacUseCase) AssignRoles(ctx context.Context, req *rbac_v1.AssignRolesRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.role.assign")
	if err != nil {
		return nil, err
	}

	return uc.rbac.AssignRoles(ctx, req)
}

func (uc *BffRbacUseCase) UnassignRole(ctx context.Context, req *rbac_v1.AssignRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.role.assign")
	if err != nil {
		return nil, err
	}

	return uc.rbac.UnassignRole(ctx, req)
}

func (uc *BffRbacUseCase) ListAssigns(ctx context.Context, req *rbac_v1.ListAssignsRequest) (*rbac_v1.ListAssignsReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.role.assign")
	if err != nil {
		return nil, err
	}

	return uc.rbac.ListAssigns(ctx, req)
}

/* Check permissions */
func (uc *BffRbacUseCase) CheckPermissions(ctx context.Context, req *rbac_v1.CheckPermissionsRequest) (*rbac_v1.CheckPermissionsReply, error) {
	return uc.rbac.CheckPermissions(ctx, req)
}
