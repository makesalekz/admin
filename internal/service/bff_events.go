package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffEventsService struct {
	v1.UnimplementedBffEventsServer

	uc *biz.BffEventsUseCase
	eh *ErrorHelper
}

func NewBffEventsService(
	uc *biz.BffEventsUseCase,
	eh *ErrorHelper,
) *BffEventsService {
	return &BffEventsService{
		uc: uc,
		eh: eh,
	}
}

func (s *BffEventsService) CreateEvent(ctx context.Context, req *events_v1.CreateEventRequest) (*v1.EventReply, error) {
	if req.Event == nil {
		return nil, v1.ErrorInvalidRequest("event dto is required")
	}

	reply, err := s.uc.CreateEvent(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) UpdateEvent(ctx context.Context, req *events_v1.UpdateEventRequest) (*v1.EventReply, error) {
	if req.Event == nil {
		return nil, v1.ErrorInvalidRequest("event dto is required")
	}

	reply, err := s.uc.UpdateEvent(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) DeleteEvent(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteEvent(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) DeleteEventCover(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteEventCover(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) GetEvent(ctx context.Context, req *events_v1.EventRequest) (*v1.EventReply, error) {
	reply, err := s.uc.GetEvent(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) ListEvents(ctx context.Context, req *events_v1.ListEventsRequest) (*v1.ListEventsReply, error) {
	reply, err := s.uc.ListEvents(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) CommonEvents(ctx context.Context, req *events_v1.CommonEventsRequest) (*v1.ListEventsReply, error) {
	reply, err := s.uc.CommonEvents(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) CreateAttachments(ctx context.Context, req *events_v1.CreateAttachmentsRequest) (*events_v1.AttachmentsReply, error) {
	reply, err := s.uc.CreateAttachments(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) DeleteAttachment(ctx context.Context, req *events_v1.DeleteAttachmentRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteAttachment(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) ListAttachments(ctx context.Context, req *events_v1.ListAttachmentsRequest) (*events_v1.ListAttachmentsReply, error) {
	reply, err := s.uc.ListAttachments(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) CreateLinks(ctx context.Context, req *events_v1.CreateLinksRequest) (*events_v1.CreateLinksReply, error) {
	reply, err := s.uc.CreateLinks(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) DeleteLinks(ctx context.Context, req *events_v1.DeleteLinksRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteLinks(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) ListLinks(ctx context.Context, req *events_v1.ListLinksRequest) (*v1.ListLinksReply, error) {
	reply, err := s.uc.ListLinks(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) DeleteEventLocation(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.DeleteEventLocation(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) InviteMembers(ctx context.Context, req *events_v1.InviteMembersRequest) (*events_v1.InviteMembersReply, error) {
	reply, err := s.uc.InviteMembers(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) UpdateMemberStatus(ctx context.Context, req *events_v1.UpdateMemberStatusRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.UpdateMemberStatus(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) UpdateMemberRemind(ctx context.Context, req *events_v1.UpdateMemberRemindRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.UpdateMemberRemind(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) UpdateMemberRole(ctx context.Context, req *events_v1.UpdateMemberRoleRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.UpdateMemberRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) KickMember(ctx context.Context, req *events_v1.KickMemberRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.KickMember(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) GetMember(ctx context.Context, req *events_v1.GetMemberRequest) (*events_v1.GetMemberReply, error) {
	reply, err := s.uc.GetMember(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) ListMembers(ctx context.Context, req *events_v1.ListMembersRequest) (*events_v1.ListMembersReply, error) {
	reply, err := s.uc.ListMembers(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffEventsService) GetMemberHistory(ctx context.Context, req *events_v1.GetMemberHistoryRequest) (*v1.GetMemberHistoryReply, error) {
	reply, err := s.uc.GetMemberHistory(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}
