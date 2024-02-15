package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff/admin/api/bff-admin/v1"
	"gitlab.calendaria.team/services/bff/admin/internal/conf"
	tenants_v1 "gitlab.calendaria.team/services/tenants/api/tenants/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

type TenantsRemote struct {
	dialer dialer.IDialer
}

func NewTenantsRemote(
	conf *conf.Bootstrap,
	dm dialer.IDialerManager,
) (*TenantsRemote, func(), error) {
	dialer, err := dm.NewServiceDialer("tenants", conf.Discovery.Tenants)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		dialer.Close()
	}

	return &TenantsRemote{
		dialer: dialer,
	}, cleanup, nil
}

func (r *TenantsRemote) getTenantsClient(ctx context.Context) (tenants_v1.TenantsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to tenants: %s", err.Error())
	}

	return tenants_v1.NewTenantsClient(conn), nil
}

func (r *TenantsRemote) getMembersClient(ctx context.Context) (tenants_v1.MembersClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to tenants: %s", err.Error())
	}

	return tenants_v1.NewMembersClient(conn), nil
}

func (r *TenantsRemote) getInvitesClient(ctx context.Context) (tenants_v1.InvitesClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to tenants: %s", err.Error())
	}

	return tenants_v1.NewInvitesClient(conn), nil
}

func (r *TenantsRemote) getGroupsClient(ctx context.Context) (tenants_v1.GroupsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to tenants: %s", err.Error())
	}

	return tenants_v1.NewGroupsClient(conn), nil
}

func (r *TenantsRemote) CreateTenant(ctx context.Context, req *tenants_v1.CreateTenantRequest) (*tenants_v1.TenantReply, error) {
	client, err := r.getTenantsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.CreateTenant(ctx, req)
}

func (r *TenantsRemote) UpdateCurrentTenant(ctx context.Context, req *tenants_v1.UpdateTenantRequest) (*tenants_v1.TenantReply, error) {
	client, err := r.getTenantsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.UpdateCurrentTenant(ctx, req)
}

func (r *TenantsRemote) DeleteCurrentTenant(ctx context.Context, req *utils_v1.EmptyRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getTenantsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.DeleteCurrentTenant(ctx, req)
}

func (r *TenantsRemote) GetCurrentTenant(ctx context.Context, req *utils_v1.EmptyRequest) (*tenants_v1.TenantReply, error) {
	client, err := r.getTenantsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.GetCurrentTenant(ctx, req)
}

func (r *TenantsRemote) ListTenants(ctx context.Context, req *tenants_v1.ListTenantsRequest) (*tenants_v1.ListTenantsReply, error) {
	client, err := r.getTenantsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.ListTenants(ctx, req)
}

func (r *TenantsRemote) CreateMembers(ctx context.Context, req *tenants_v1.CreateMembersRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.CreateMembers(ctx, req)
}

func (r *TenantsRemote) DeleteMember(ctx context.Context, req *tenants_v1.MemberRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.DeleteMember(ctx, req)
}

func (r *TenantsRemote) GetMember(ctx context.Context, req *tenants_v1.MemberRequest) (*tenants_v1.MemberReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.GetMember(ctx, req)
}

func (r *TenantsRemote) ListMembers(ctx context.Context, req *tenants_v1.ListMembersRequest) (*tenants_v1.ListMembersReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.ListMembers(ctx, req)
}

func (r *TenantsRemote) CreateInvites(ctx context.Context, req *tenants_v1.CreateInvitesRequest) (*tenants_v1.ListInvitesReply, error) {
	client, err := r.getInvitesClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.CreateInvites(ctx, req)
}

func (r *TenantsRemote) CancelInvite(ctx context.Context, req *tenants_v1.InviteRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getInvitesClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.CancelInvite(ctx, req)
}

func (r *TenantsRemote) DeleteInvite(ctx context.Context, req *tenants_v1.InviteRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getInvitesClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.DeleteInvite(ctx, req)
}

func (r *TenantsRemote) ListInvites(ctx context.Context, req *tenants_v1.ListInvitesRequest) (*tenants_v1.ListInvitesReply, error) {
	client, err := r.getInvitesClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.ListInvites(ctx, req)
}

func (r *TenantsRemote) AcceptInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*tenants_v1.TenantReply, error) {
	client, err := r.getInvitesClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.AcceptInvite(ctx, req)
}

func (r *TenantsRemote) ShownInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*tenants_v1.TenantReply, error) {
	client, err := r.getInvitesClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.ShownInvite(ctx, req)
}

func (r *TenantsRemote) DeclineInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getInvitesClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.DeclineInvite(ctx, req)
}

func (r *TenantsRemote) CreateGroup(ctx context.Context, req *tenants_v1.CreateGroupRequest) (*tenants_v1.GroupReply, error) {
	client, err := r.getGroupsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.CreateGroup(ctx, req)
}

func (r *TenantsRemote) UpdateGroup(ctx context.Context, req *tenants_v1.UpdateGroupRequest) (*tenants_v1.GroupReply, error) {
	client, err := r.getGroupsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.UpdateGroup(ctx, req)
}

func (r *TenantsRemote) DeleteGroup(ctx context.Context, req *tenants_v1.GroupRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getGroupsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.DeleteGroup(ctx, req)
}

func (r *TenantsRemote) GetGroup(ctx context.Context, req *tenants_v1.GroupRequest) (*tenants_v1.GroupReply, error) {
	client, err := r.getGroupsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.GetGroup(ctx, req)
}

func (r *TenantsRemote) ListGroups(ctx context.Context, req *tenants_v1.ListGroupsRequest) (*tenants_v1.ListGroupsReply, error) {
	client, err := r.getGroupsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.ListGroups(ctx, req)
}

func (r *TenantsRemote) AddMembersToGroup(ctx context.Context, req *tenants_v1.GroupMembersRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getGroupsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.AddMembersToGroup(ctx, req)
}

func (r *TenantsRemote) RemoveMembersFromGroup(ctx context.Context, req *tenants_v1.GroupMembersRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getGroupsClient(ctx)
	if err != nil {
		return nil, err
	}

	return client.RemoveMembersFromGroup(ctx, req)
}
