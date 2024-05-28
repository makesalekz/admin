package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff/admin/api/bff-admin/v1"
	"gitlab.calendaria.team/services/bff/admin/internal/conf"
	rbac_v1 "gitlab.calendaria.team/services/rbac/api/rbac/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

type RbacRemote struct {
	dialer dialer.IDialer
}

func NewRbacRemote(
	conf *conf.Bootstrap,
	dm dialer.IDialerManager,
) (*RbacRemote, func(), error) {
	dialer, err := dm.NewServiceDialer("rbac", conf.Discovery.Rbac)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		dialer.Close()
	}

	return &RbacRemote{
		dialer: dialer,
	}, cleanup, nil
}

func (r *RbacRemote) getPermissionsClient(ctx context.Context) (rbac_v1.PermissionsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to rbac: %s", err.Error())
	}

	return rbac_v1.NewPermissionsClient(conn), nil
}

func (r *RbacRemote) getRolesClient(ctx context.Context) (rbac_v1.RolesClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to rbac: %s", err.Error())
	}

	return rbac_v1.NewRolesClient(conn), nil
}

func (r *RbacRemote) getTeamsClient(ctx context.Context) (rbac_v1.TeamsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to rbac: %s", err.Error())
	}

	return rbac_v1.NewTeamsClient(conn), nil
}

func (r *RbacRemote) getAssignsClient(ctx context.Context) (rbac_v1.AssignsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to rbac: %s", err.Error())
	}

	return rbac_v1.NewAssignsClient(conn), nil
}

func (r *RbacRemote) getCheckPermissionsClient(ctx context.Context) (rbac_v1.CheckPermissionsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to rbac: %s", err.Error())
	}

	return rbac_v1.NewCheckPermissionsClient(conn), nil
}

func (r *RbacRemote) CreatePermission(ctx context.Context, req *rbac_v1.CreatePermissionRequest) (*rbac_v1.PermissionReply, error) {
	client, err := r.getPermissionsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.CreatePermission(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) UpdatePermission(ctx context.Context, req *rbac_v1.UpdatePermissionRequest) (*rbac_v1.PermissionReply, error) {
	client, err := r.getPermissionsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.UpdatePermission(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) DeletePermission(ctx context.Context, req *rbac_v1.PermissionRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getPermissionsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.DeletePermission(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) GetPermission(ctx context.Context, req *rbac_v1.PermissionRequest) (*rbac_v1.PermissionReply, error) {
	client, err := r.getPermissionsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.GetPermission(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) ListPermissions(ctx context.Context, req *rbac_v1.ListPermissionsRequest) (*rbac_v1.ListPermissionsReply, error) {
	client, err := r.getPermissionsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListPermissions(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) CreateRole(ctx context.Context, req *rbac_v1.CreateRoleRequest) (*rbac_v1.RoleReply, error) {
	client, err := r.getRolesClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.CreateRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) UpdateRole(ctx context.Context, req *rbac_v1.UpdateRoleRequest) (*rbac_v1.RoleReply, error) {
	client, err := r.getRolesClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.UpdateRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) DeleteRole(ctx context.Context, req *rbac_v1.RoleRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getRolesClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.DeleteRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) GetRole(ctx context.Context, req *rbac_v1.RoleRequest) (*rbac_v1.RoleReply, error) {
	client, err := r.getRolesClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.GetRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) ListRoles(ctx context.Context, req *rbac_v1.ListRolesRequest) (*rbac_v1.ListRolesReply, error) {
	client, err := r.getRolesClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListRoles(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) AddPermissionToRole(ctx context.Context, req *rbac_v1.AddPermissionToRoleRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getRolesClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.AddPermissionToRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) RemovePermissionFromRole(ctx context.Context, req *rbac_v1.RemovePermissionFromRoleRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getRolesClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.RemovePermissionFromRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) ListRolePermissions(ctx context.Context, req *rbac_v1.RoleRequest) (*rbac_v1.RolePermissionsReply, error) {
	client, err := r.getRolesClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListRolePermissions(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) CreateTeam(ctx context.Context, req *rbac_v1.CreateTeamRequest) (*rbac_v1.TeamReply, error) {
	client, err := r.getTeamsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.CreateTeam(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) UpdateTeam(ctx context.Context, req *rbac_v1.UpdateTeamRequest) (*rbac_v1.TeamReply, error) {
	client, err := r.getTeamsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.UpdateTeam(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) DeleteTeam(ctx context.Context, req *rbac_v1.TeamRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getTeamsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.DeleteTeam(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) GetTeam(ctx context.Context, req *rbac_v1.TeamRequest) (*rbac_v1.TeamReply, error) {
	client, err := r.getTeamsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.GetTeam(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) ListTeams(ctx context.Context, req *rbac_v1.ListTeamsRequest) (*rbac_v1.ListTeamsReply, error) {
	client, err := r.getTeamsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListTeams(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) AssignRole(ctx context.Context, req *rbac_v1.AssignRoleRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getAssignsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.AssignRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) AssignRoles(ctx context.Context, req *rbac_v1.AssignRolesRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getAssignsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.AssignRoles(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) UnassignRole(ctx context.Context, req *rbac_v1.AssignRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getAssignsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.UnassignRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) ListAssigns(ctx context.Context, req *rbac_v1.ListAssignsRequest) (*rbac_v1.ListAssignsReply, error) {
	client, err := r.getAssignsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListAssigns(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) CheckPermissions(ctx context.Context, req *rbac_v1.CheckPermissionsRequest) (*rbac_v1.CheckPermissionsReply, error) {
	client, err := r.getCheckPermissionsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.CheckPermissions(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *RbacRemote) CheckMetaPermissions(ctx context.Context, permissions ...string) (map[string]*rbac_v1.ListOfFields, error) {
	reply, err := r.CheckPermissions(ctx, &rbac_v1.CheckPermissionsRequest{
		Permissions: permissions,
	})
	if err != nil {
		return nil, v1.ErrorServiceFailed("failed to check permissions")
	}

	if len(reply.Permissions) == 0 {
		return nil, v1.ErrorPermissionDenied("permission denied")
	}

	return reply.Permissions, nil
}
