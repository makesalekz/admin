package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffChatsService struct {
	v1.UnimplementedBffChatsServer

	uc *biz.BffChatsUseCase
	eh *ErrorHelper
}

func NewBffChatsService(
	uc *biz.BffChatsUseCase,
	eh *ErrorHelper,
) *BffChatsService {
	return &BffChatsService{
		uc: uc,
		eh: eh,
	}
}

func (s *BffChatsService) ChangeMemberAutosave(ctx context.Context, req *chats_v1.ChangeMemberAutosaveRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.ChangeMemberAutosave(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) ChangeMemberRole(ctx context.Context, req *chats_v1.ChangeMemberRoleRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.ChangeMemberRole(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) ClearChat(ctx context.Context, req *chats_v1.ClearChatRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.ClearChat(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) CreateDirectChat(ctx context.Context, req *chats_v1.CreateDirectChatRequest) (*v1.ChatReply, error) {
	reply, err := s.uc.CreateDirectChat(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) CreateGroupChat(ctx context.Context, req *chats_v1.CreateGroupChatRequest) (*v1.ChatReply, error) {
	reply, err := s.uc.CreateGroupChat(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) DeleteAttachment(ctx context.Context, req *chats_v1.DeleteAttachmentRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.DeleteAttachment(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) DeleteChat(ctx context.Context, req *chats_v1.DeleteChatRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.DeleteChat(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) DeleteMessage(ctx context.Context, req *chats_v1.MessageRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.DeleteMessage(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) DoActionOnChat(ctx context.Context, req *chats_v1.ChatActionRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.DoActionOnChat(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) DoActionOnMessage(ctx context.Context, req *chats_v1.MessageActionRequest) (*v1.MessageReply, error) {
	reply, err := s.uc.DoActionOnMessage(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) GetChat(ctx context.Context, req *chats_v1.ChatRequest) (*v1.ChatReply, error) {
	reply, err := s.uc.GetChat(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) InviteMembers(ctx context.Context, req *chats_v1.InviteMembersRequest) (*chats_v1.InviteMembersReply, error) {
	reply, err := s.uc.InviteMembers(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) JoinChat(ctx context.Context, req *chats_v1.ChatRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.JoinChat(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) KickMember(ctx context.Context, req *chats_v1.ChatMemberRequest) (*utils_v1.EmptyReply, error) {
	_, err := s.uc.KickMember(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return &utils_v1.EmptyReply{}, nil
}

func (s *BffChatsService) ListAttachments(ctx context.Context, req *chats_v1.ListAttachmentsRequest) (*v1.ListAttachmentsReply, error) {
	reply, err := s.uc.ListAttachments(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListChats(ctx context.Context, req *chats_v1.ListChatsRequest) (*v1.ListChatsReply, error) {
	reply, err := s.uc.ListChats(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListMembers(ctx context.Context, req *chats_v1.ListMembersRequest) (*v1.ListMembersReply, error) {
	reply, err := s.uc.ListMembers(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListMessages(ctx context.Context, req *chats_v1.ListMessagesRequest) (*v1.ListMessagesReply, error) {
	reply, err := s.uc.ListMessages(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) SendMessage(ctx context.Context, req *chats_v1.SendMessageRequest) (*v1.MessageReply, error) {
	reply, err := s.uc.SendMessage(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) UpdateGroupChat(ctx context.Context, req *chats_v1.UpdateGroupChatRequest) (*utils_v1.EmptyReply, error) {
	reply, err := s.uc.UpdateGroupChat(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListChatContacts(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatContactsReply, error) {
	reply, err := s.uc.ListChatContacts(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListChatEvents(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatEventsReply, error) {
	reply, err := s.uc.ListChatEvents(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListChatLinks(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatLinksReply, error) {
	reply, err := s.uc.ListChatLinks(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListChatLocations(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLocationsReply, error) {
	reply, err := s.uc.ListChatLocations(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListDirectChatAttachments(ctx context.Context, req *v1.DirectChatListAttachmentsRequest) (*v1.ListAttachmentsReply, error) {
	reply, err := s.uc.ListDirectChatAttachments(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}

func (s *BffChatsService) ListDirectChatLinks(ctx context.Context, req *v1.DirectChatListLinksRequest) (*v1.ListChatLinksReply, error) {
	reply, err := s.uc.ListDirectChatLinks(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return reply, nil
}
