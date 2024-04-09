package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff/admin/api/bff-admin/v1"
	"gitlab.calendaria.team/services/bff/admin/internal/biz"
	tenants_v1 "gitlab.calendaria.team/services/tenants/api/tenants/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v2/auth"
)

type BffTenantsService struct {
	v1.UnimplementedBffTenantsServer

	uc *biz.BffTenantsUseCase
	eh *ErrorHelper
}

func NewBffTenantsService(
	uc *biz.BffTenantsUseCase,
	eh *ErrorHelper,
) *BffTenantsService {
	return &BffTenantsService{
		uc: uc,
		eh: eh,
	}
}

func (s *BffTenantsService) CreateTenant(ctx context.Context, req *tenants_v1.CreateTenantRequest) (*tenants_v1.TenantReply, error) {
	reply, err := s.uc.CreateTenant(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) UpdateCurrentTenant(ctx context.Context, req *v1.UpdateTenantRequest) (*tenants_v1.TenantReply, error) {
	tenantId := auth.GetTenantIdFromContext(ctx)
	if tenantId == 0 {
		return nil, v1.ErrorUnauthorized("unauthorized")
	}

	reply, err := s.uc.UpdateTenant(ctx, &tenants_v1.UpdateTenantRequest{
		TenantId: tenantId,
		Name:     req.Name,
	})
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) DeleteCurrentTenant(ctx context.Context, req *utils_v1.EmptyRequest) (*utils_v1.EmptyReply, error) {
	tenantId := auth.GetTenantIdFromContext(ctx)
	if tenantId == 0 {
		return nil, v1.ErrorUnauthorized("unauthorized")
	}

	reply, err := s.uc.DeleteTenant(ctx, &tenants_v1.TenantRequest{
		TenantId: tenantId,
	})
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) GetCurrentTenant(ctx context.Context, req *utils_v1.EmptyRequest) (*tenants_v1.TenantReply, error) {
	tenantId := auth.GetTenantIdFromContext(ctx)
	if tenantId == 0 {
		return nil, v1.ErrorUnauthorized("unauthorized")
	}

	reply, err := s.uc.GetTenant(ctx, &tenants_v1.TenantRequest{
		TenantId: tenantId,
	})
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) ListTenants(ctx context.Context, req *utils_v1.EmptyRequest) (*tenants_v1.ListTenantsReply, error) {
	actorId := auth.GetActorIdFromContext(ctx)
	if actorId == 0 {
		return nil, v1.ErrorUnauthorized("unauthorized")
	}

	reply, err := s.uc.ListTenants(ctx, &tenants_v1.ListTenantsRequest{
		UserId: actorId,
	})
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) CreateMembers(ctx context.Context, req *tenants_v1.CreateMembersRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.CreateMembers(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) DeleteMember(ctx context.Context, req *tenants_v1.MemberRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteMember(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) GetMember(ctx context.Context, req *tenants_v1.MemberRequest) (*tenants_v1.MemberReply, error) {
	reply, err := s.uc.GetMember(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) ListMembers(ctx context.Context, req *tenants_v1.ListMembersRequest) (*tenants_v1.ListMembersReply, error) {
	reply, err := s.uc.ListMembers(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) CreateInvites(ctx context.Context, req *tenants_v1.CreateInvitesRequest) (*tenants_v1.ListInvitesReply, error) {
	reply, err := s.uc.CreateInvites(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) CancelInvite(ctx context.Context, req *tenants_v1.InviteRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.CancelInvite(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) DeleteInvite(ctx context.Context, req *tenants_v1.InviteRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteInvite(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) ListInvites(ctx context.Context, req *tenants_v1.ListInvitesRequest) (*tenants_v1.ListInvitesReply, error) {
	reply, err := s.uc.ListInvites(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) AcceptInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*tenants_v1.TenantReply, error) {
	reply, err := s.uc.AcceptInvite(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) ShownInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*tenants_v1.TenantReply, error) {
	reply, err := s.uc.ShownInvite(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) DeclineInvite(ctx context.Context, req *tenants_v1.InviteCodeRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeclineInvite(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) CreateGroup(ctx context.Context, req *tenants_v1.CreateGroupRequest) (*tenants_v1.GroupReply, error) {
	reply, err := s.uc.CreateGroup(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) UpdateGroup(ctx context.Context, req *tenants_v1.UpdateGroupRequest) (*tenants_v1.GroupReply, error) {
	reply, err := s.uc.UpdateGroup(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) DeleteGroup(ctx context.Context, req *tenants_v1.GroupRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteGroup(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) ListGroups(ctx context.Context, req *tenants_v1.ListGroupsRequest) (*tenants_v1.ListGroupsReply, error) {
	reply, err := s.uc.ListGroups(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) AddMembersToGroup(ctx context.Context, req *tenants_v1.GroupMembersRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.AddMembersToGroup(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffTenantsService) RemoveMembersFromGroup(ctx context.Context, req *tenants_v1.GroupMembersRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.RemoveMembersFromGroup(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}
