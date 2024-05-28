package biz

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff/admin/api/bff-admin/v1"
	"gitlab.calendaria.team/services/bff/admin/internal/data"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	rbac_v1 "gitlab.calendaria.team/services/rbac/api/rbac/v1"
	tenants_v1 "gitlab.calendaria.team/services/tenants/api/tenants/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffTenantsUseCase struct {
	iam     *data.IamRemote
	rbac    *data.RbacRemote
	tenants *data.TenantsRemote
}

func NewBffTenantsUseCase(
	iam *data.IamRemote,
	rbac *data.RbacRemote,
	tenants *data.TenantsRemote,
) (*BffTenantsUseCase, error) {
	return &BffTenantsUseCase{
		iam:     iam,
		rbac:    rbac,
		tenants: tenants,
	}, nil
}

func (uc *BffTenantsUseCase) CreateTenant(ctx context.Context, req *tenants_v1.CreateTenantRequest) (*tenants_v1.TenantReply, error) {
	return uc.tenants.CreateTenant(ctx, req)
}

func (uc *BffTenantsUseCase) UpdateTenant(ctx context.Context, req *tenants_v1.UpdateTenantRequest) (*tenants_v1.TenantReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.tenant.update")
	if err != nil {
		return nil, err
	}

	return uc.tenants.UpdateTenant(ctx, req)
}

func (uc *BffTenantsUseCase) DeleteTenant(ctx context.Context, req *tenants_v1.TenantRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.tenant.delete")
	if err != nil {
		return nil, err
	}

	return uc.tenants.DeleteTenant(ctx, req)
}

func (uc *BffTenantsUseCase) GetTenant(ctx context.Context, req *tenants_v1.TenantRequest) (*tenants_v1.TenantReply, error) {
	return uc.tenants.GetTenant(ctx, req)
}

func (uc *BffTenantsUseCase) ListTenants(ctx context.Context, req *tenants_v1.ListTenantsRequest) (*tenants_v1.ListTenantsReply, error) {
	return uc.tenants.ListTenants(ctx, req)
}

func (uc *BffTenantsUseCase) DeleteMember(ctx context.Context, req *tenants_v1.MemberRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.member.delete")
	if err != nil {
		return nil, err
	}

	return uc.tenants.DeleteMember(ctx, req)
}

func (uc *BffTenantsUseCase) GetMember(ctx context.Context, req *tenants_v1.MemberRequest) (*tenants_v1.MemberReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.member.read")
	if err != nil {
		return nil, err
	}

	return uc.tenants.GetMember(ctx, req)
}

func (uc *BffTenantsUseCase) ListMembers(ctx context.Context, req *tenants_v1.ListMembersRequest) (*v1.ListMembersReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.member.read")
	if err != nil {
		return nil, err
	}

	membersReply, err := uc.tenants.ListMembers(ctx, req)
	if err != nil {
		return nil, err
	}

	var usersIds []int64
	for _, member := range membersReply.Members {
		usersIds = append(usersIds, member.UserId)
	}

	usersReply, err := uc.iam.ListUsers(ctx, &iam_v1.ListUsersRequest{
		Ids: usersIds,
	})
	if err != nil {
		return nil, err
	}

	usersMap := make(map[int64]*iam_v1.UserShort)
	for _, user := range usersReply.Users {
		usersMap[user.Id] = user
	}

	var members []*v1.TenantMember
	for _, member := range membersReply.Members {
		if user, ok := usersMap[member.UserId]; ok {
			members = append(members, &v1.TenantMember{
				Id:         member.Id,
				IdentityId: member.IdentityId,
				CreatedAt:  member.CreatedAt,
				Groups:     member.Groups,
				User:       user,
			})
		}
	}

	return &v1.ListMembersReply{
		Members:  members,
		Paginate: membersReply.Paginate,
	}, nil
}

func (uc *BffTenantsUseCase) CreateInvites(ctx context.Context, req *tenants_v1.CreateInvitesRequest) (*tenants_v1.ListInvitesReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.invite.create")
	if err != nil {
		return nil, err
	}

	return uc.tenants.CreateInvites(ctx, req)
}

func (uc *BffTenantsUseCase) CancelInvite(ctx context.Context, req *tenants_v1.InviteRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.invite.delete")
	if err != nil {
		return nil, err
	}

	return uc.tenants.CancelInvite(ctx, req)
}

func (uc *BffTenantsUseCase) DeleteInvite(ctx context.Context, req *tenants_v1.InviteRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.invite.delete")
	if err != nil {
		return nil, err
	}

	return uc.tenants.DeleteInvite(ctx, req)
}

func (uc *BffTenantsUseCase) ListInvites(ctx context.Context, req *tenants_v1.ListInvitesRequest) (*tenants_v1.ListInvitesReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.invite.read")
	if err != nil {
		return nil, err
	}

	return uc.tenants.ListInvites(ctx, req)
}

func (uc *BffTenantsUseCase) AcceptInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*tenants_v1.TenantReply, error) {
	return uc.tenants.AcceptInvite(ctx, req)
}

func (uc *BffTenantsUseCase) ShownInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*tenants_v1.TenantReply, error) {
	return uc.tenants.ShownInvite(ctx, req)
}

func (uc *BffTenantsUseCase) DeclineInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*utils_v1.EmptyReply, error) {
	return uc.tenants.DeclineInvite(ctx, req)
}

func (uc *BffTenantsUseCase) CreateGroup(ctx context.Context, req *tenants_v1.CreateGroupRequest) (*tenants_v1.GroupReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.group.create")
	if err != nil {
		return nil, err
	}

	return uc.tenants.CreateGroup(ctx, req)
}

func (uc *BffTenantsUseCase) UpdateGroup(ctx context.Context, req *tenants_v1.UpdateGroupRequest) (*tenants_v1.GroupReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.group.update")
	if err != nil {
		return nil, err
	}

	return uc.tenants.UpdateGroup(ctx, req)
}

func (uc *BffTenantsUseCase) DeleteGroup(ctx context.Context, req *tenants_v1.GroupRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.group.delete")
	if err != nil {
		return nil, err
	}

	return uc.tenants.DeleteGroup(ctx, req)
}

func (uc *BffTenantsUseCase) GetGroupFull(ctx context.Context, req *tenants_v1.GroupRequest) (*v1.GroupFullReply, error) {
	permissions, err := uc.rbac.CheckMetaPermissions(ctx, "admin.group.read", "admin.member.read", "admin.role.read")
	if err != nil {
		return nil, err
	}

	if _, ok := permissions["admin.group.read"]; !ok {
		return nil, v1.ErrorPermissionDenied("permission denied")
	}
	groupReply, err := uc.tenants.GetGroup(ctx, req)
	if err != nil {
		return nil, err
	}
	group := groupReply.Group

	var members []*v1.TenantMember
	if _, ok := permissions["admin.member.read"]; ok {
		membersReply, err := uc.ListMembers(ctx, &tenants_v1.ListMembersRequest{
			GroupId: group.Id,
		})
		if err != nil {
			return nil, err
		}
		members = membersReply.Members
	}

	var roles []*rbac_v1.AssignedRole
	if _, ok := permissions["admin.role.read"]; ok {
		rolesReply, err := uc.rbac.ListAssigns(ctx, &rbac_v1.ListAssignsRequest{
			IdentityIds: []string{group.IdentityId},
		})
		if err != nil {
			return nil, err
		}
		roles = rolesReply.Roles
	}

	return &v1.GroupFullReply{
		Group:   group,
		Members: members,
		Roles:   roles,
	}, nil
}

func (uc *BffTenantsUseCase) ListGroups(ctx context.Context, req *tenants_v1.ListGroupsRequest) (*tenants_v1.ListGroupsReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.group.read")
	if err != nil {
		return nil, err
	}

	return uc.tenants.ListGroups(ctx, req)
}

func (uc *BffTenantsUseCase) AddMembersToGroup(ctx context.Context, req *tenants_v1.GroupMembersRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.group.manage")
	if err != nil {
		return nil, err
	}

	return uc.tenants.AddMembersToGroup(ctx, req)
}

func (uc *BffTenantsUseCase) RemoveMembersFromGroup(ctx context.Context, req *tenants_v1.GroupMembersRequest) (*utils_v1.EmptyReply, error) {
	_, err := uc.rbac.CheckMetaPermissions(ctx, "admin.group.manage")
	if err != nil {
		return nil, err
	}

	return uc.tenants.RemoveMembersFromGroup(ctx, req)
}
