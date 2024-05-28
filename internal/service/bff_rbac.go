package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff/admin/api/bff-admin/v1"
	"gitlab.calendaria.team/services/bff/admin/internal/biz"
	rbac_v1 "gitlab.calendaria.team/services/rbac/api/rbac/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffRbacService struct {
	v1.UnimplementedBffRbacServer

	uc *biz.BffRbacUseCase
	eh *ErrorHelper
}

func NewBffRbacService(
	uc *biz.BffRbacUseCase,
	eh *ErrorHelper,
) *BffRbacService {
	return &BffRbacService{
		uc: uc,
		eh: eh,
	}
}

func (s *BffRbacService) CreatePermission(ctx context.Context, req *rbac_v1.CreatePermissionRequest) (*rbac_v1.PermissionReply, error) {
	reply, err := s.uc.CreatePermission(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) UpdatePermission(ctx context.Context, req *rbac_v1.UpdatePermissionRequest) (*rbac_v1.PermissionReply, error) {
	reply, err := s.uc.UpdatePermission(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) DeletePermission(ctx context.Context, req *rbac_v1.PermissionRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeletePermission(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) GetPermission(ctx context.Context, req *rbac_v1.PermissionRequest) (*rbac_v1.PermissionReply, error) {
	reply, err := s.uc.GetPermission(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) ListPermissions(ctx context.Context, req *rbac_v1.ListPermissionsRequest) (*rbac_v1.ListPermissionsReply, error) {
	reply, err := s.uc.ListPermissions(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) CreateRole(ctx context.Context, req *rbac_v1.CreateRoleRequest) (*rbac_v1.RoleReply, error) {
	reply, err := s.uc.CreateRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) UpdateRole(ctx context.Context, req *rbac_v1.UpdateRoleRequest) (*rbac_v1.RoleReply, error) {
	reply, err := s.uc.UpdateRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) DeleteRole(ctx context.Context, req *rbac_v1.RoleRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) GetRole(ctx context.Context, req *rbac_v1.RoleRequest) (*rbac_v1.RoleReply, error) {
	reply, err := s.uc.GetRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) ListRoles(ctx context.Context, req *rbac_v1.ListRolesRequest) (*rbac_v1.ListRolesReply, error) {
	reply, err := s.uc.ListRoles(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) AddPermissionToRole(ctx context.Context, req *rbac_v1.AddPermissionToRoleRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.AddPermissionToRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) RemovePermissionFromRole(ctx context.Context, req *rbac_v1.RemovePermissionFromRoleRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.RemovePermissionFromRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) ListRolePermissions(ctx context.Context, req *rbac_v1.RoleRequest) (*rbac_v1.RolePermissionsReply, error) {
	reply, err := s.uc.ListRolePermissions(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) CreateTeam(ctx context.Context, req *rbac_v1.CreateTeamRequest) (*rbac_v1.TeamReply, error) {
	reply, err := s.uc.CreateTeam(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) UpdateTeam(ctx context.Context, req *rbac_v1.UpdateTeamRequest) (*rbac_v1.TeamReply, error) {
	reply, err := s.uc.UpdateTeam(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) DeleteTeam(ctx context.Context, req *rbac_v1.TeamRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteTeam(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) GetTeam(ctx context.Context, req *rbac_v1.TeamRequest) (*rbac_v1.TeamReply, error) {
	req.WithTree = false
	reply, err := s.uc.GetTeam(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) GetTeamTree(ctx context.Context, req *rbac_v1.TeamRequest) (*rbac_v1.TeamReply, error) {
	req.WithTree = true
	reply, err := s.uc.GetTeam(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) ListTeams(ctx context.Context, req *rbac_v1.ListTeamsRequest) (*rbac_v1.ListTeamsReply, error) {
	reply, err := s.uc.ListTeams(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) AssignRole(ctx context.Context, req *rbac_v1.AssignRoleRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.AssignRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) AssignRoles(ctx context.Context, req *rbac_v1.AssignRolesRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.AssignRoles(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) UnassignRole(ctx context.Context, req *rbac_v1.AssignRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.UnassignRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) ListAssigns(ctx context.Context, req *rbac_v1.ListAssignsRequest) (*rbac_v1.ListAssignsReply, error) {
	reply, err := s.uc.ListAssigns(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffRbacService) CheckPermissions(ctx context.Context, req *rbac_v1.CheckPermissionsRequest) (*rbac_v1.CheckPermissionsReply, error) {
	reply, err := s.uc.CheckPermissions(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}
