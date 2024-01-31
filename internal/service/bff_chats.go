package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/jwt"
)

type BffChatsService struct {
	v1.UnimplementedBffChatsServer

	jwt *jwt.JwtProcessor
	uc  *biz.BffChatsUseCase
}

func NewBffChatsService(
	uc *biz.BffChatsUseCase,
	jwt *jwt.JwtProcessor,
) *BffChatsService {
	return &BffChatsService{
		uc:  uc,
		jwt: jwt,
	}
}

func (s *BffChatsService) ChangeMemberAutosave(ctx context.Context, req *chats_v1.ChangeMemberAutosaveRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ChangeMemberAutosave(ctx, req)
}
func (s *BffChatsService) ChangeMemberRole(ctx context.Context, req *chats_v1.ChangeMemberRoleRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ChangeMemberRole(ctx, req)
}
func (s *BffChatsService) ClearChat(ctx context.Context, req *chats_v1.ClearChatRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ClearChat(ctx, req)
}
func (s *BffChatsService) CreateDirectChat(ctx context.Context, req *chats_v1.CreateDirectChatRequest) (*v1.ChatReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.CreateDirectChat(ctx, req)
}
func (s *BffChatsService) CreateGroupChat(ctx context.Context, req *chats_v1.CreateGroupChatRequest) (*v1.ChatReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.CreateGroupChat(ctx, req)
}
func (s *BffChatsService) DeleteAttachment(ctx context.Context, req *chats_v1.DeleteAttachmentRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.DeleteAttachment(ctx, req)
}
func (s *BffChatsService) DeleteChat(ctx context.Context, req *chats_v1.DeleteChatRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.DeleteChat(ctx, req)
}
func (s *BffChatsService) DeleteMessage(ctx context.Context, req *chats_v1.MessageRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.DeleteMessage(ctx, req)
}
func (s *BffChatsService) DoActionOnChat(ctx context.Context, req *chats_v1.ChatActionRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.DoActionOnChat(ctx, req)
}
func (s *BffChatsService) DoActionOnMessage(ctx context.Context, req *chats_v1.MessageActionRequest) (*v1.MessageReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.DoActionOnMessage(ctx, req)
}
func (s *BffChatsService) GetChat(ctx context.Context, req *chats_v1.ChatRequest) (*v1.ChatReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.GetChat(ctx, req)
}
func (s *BffChatsService) InviteMembers(ctx context.Context, req *chats_v1.InviteMembersRequest) (*chats_v1.InviteMembersReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.InviteMembers(ctx, req)
}
func (s *BffChatsService) JoinChat(ctx context.Context, req *chats_v1.ChatRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.JoinChat(ctx, req)
}
func (s *BffChatsService) KickMember(ctx context.Context, req *chats_v1.ChatMemberRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.KickMember(ctx, req)
}
func (s *BffChatsService) ListAttachments(ctx context.Context, req *chats_v1.ListAttachmentsRequest) (*v1.ListAttachmentsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListAttachments(ctx, req)
}

func (s *BffChatsService) ListChats(ctx context.Context, req *chats_v1.ListChatsRequest) (*v1.ListChatsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListChats(ctx, req)
}
func (s *BffChatsService) ListMembers(ctx context.Context, req *chats_v1.ListMembersRequest) (*v1.ListMembersReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListMembers(ctx, req)
}
func (s *BffChatsService) ListMessages(ctx context.Context, req *chats_v1.ListMessagesRequest) (*v1.ListMessagesReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListMessages(ctx, req)
}
func (s *BffChatsService) SendMessage(ctx context.Context, req *chats_v1.SendMessageRequest) (*v1.MessageReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.SendMessage(ctx, req)
}
func (s *BffChatsService) UpdateGroupChat(ctx context.Context, req *chats_v1.UpdateGroupChatRequest) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.UpdateGroupChat(ctx, req)
}

func (s *BffChatsService) ListChatContacts(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatContactsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListChatContacts(ctx, req)
}
func (s *BffChatsService) ListChatEvents(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatEventsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListChatEvents(ctx, req)
}
func (s *BffChatsService) ListChatLinks(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatLinksReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListChatLinks(ctx, req)
}
func (s *BffChatsService) ListChatLocations(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLocationsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListChatLocations(ctx, req)
}

func (s *BffChatsService) ListDirectChatAttachments(ctx context.Context, req *v1.DirectChatListAttachmentsRequest) (*v1.ListAttachmentsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListDirectChatAttachments(ctx, req)
}

func (s *BffChatsService) ListDirectChatLinks(ctx context.Context, req *v1.DirectChatListLinksRequest) (*v1.ListChatLinksReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	return s.uc.ListDirectChatLinks(ctx, req)
}
