package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
)

type BffChatsService struct {
	v1.UnimplementedBffChatsServer

	uc *biz.BffChatsUseCase
}

func NewBffChatsService(uc *biz.BffChatsUseCase) *BffChatsService {
	return &BffChatsService{
		uc: uc,
	}
}

func (s *BffChatsService) ChangeMemberAutosave(ctx context.Context, req *chats_v1.ChangeMemberAutosaveRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.ChangeMemberAutosave(ctx, req)
}
func (s *BffChatsService) ChangeMemberRole(ctx context.Context, req *chats_v1.ChangeMemberRoleRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.ChangeMemberRole(ctx, req)
}
func (s *BffChatsService) ClearChat(ctx context.Context, req *chats_v1.ClearChatRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.ClearChat(ctx, req)
}
func (s *BffChatsService) CreateDirectChat(ctx context.Context, req *chats_v1.CreateDirectChatRequest) (*chats_v1.ChatReply, error) {
	return s.uc.CreateDirectChat(ctx, req)
}
func (s *BffChatsService) CreateGroupChat(ctx context.Context, req *chats_v1.CreateGroupChatRequest) (*chats_v1.ChatReply, error) {
	return s.uc.CreateGroupChat(ctx, req)
}
func (s *BffChatsService) DeleteAttachment(ctx context.Context, req *chats_v1.DeleteAttachmentRequest) (*chats_v1.DeleteAttachmentReply, error) {
	return s.uc.DeleteAttachment(ctx, req)
}
func (s *BffChatsService) DeleteChat(ctx context.Context, req *chats_v1.DeleteChatRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.DeleteChat(ctx, req)
}
func (s *BffChatsService) DeleteMessage(ctx context.Context, req *chats_v1.MessageRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.DeleteMessage(ctx, req)
}
func (s *BffChatsService) DoActionOnChat(ctx context.Context, req *chats_v1.ChatActionRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.DoActionOnChat(ctx, req)
}
func (s *BffChatsService) DoActionOnMessage(ctx context.Context, req *chats_v1.MessageActionRequest) (*chats_v1.MessageReply, error) {
	return s.uc.DoActionOnMessage(ctx, req)
}
func (s *BffChatsService) GetChat(ctx context.Context, req *chats_v1.ChatRequest) (*chats_v1.ChatReply, error) {
	return s.uc.GetChat(ctx, req)
}
func (s *BffChatsService) InviteMembers(ctx context.Context, req *chats_v1.InviteMembersRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.InviteMembers(ctx, req)
}
func (s *BffChatsService) JoinChat(ctx context.Context, req *chats_v1.ChatRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.JoinChat(ctx, req)
}
func (s *BffChatsService) KickMember(ctx context.Context, req *chats_v1.ChatMemberRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.KickMember(ctx, req)
}
func (s *BffChatsService) ListAttachments(ctx context.Context, req *chats_v1.ListAttachmentsRequest) (*chats_v1.ListAttachmentsReply, error) {
	return s.uc.ListAttachments(ctx, req)
}
func (s *BffChatsService) ListChatContacts(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatContactsReply, error) {
	return s.uc.ListChatContacts(ctx, req)
}
func (s *BffChatsService) ListChatEvents(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatEventsReply, error) {
	return s.uc.ListChatEvents(ctx, req)
}
func (s *BffChatsService) ListChatLinks(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLinksReply, error) {
	return s.uc.ListChatLinks(ctx, req)
}
func (s *BffChatsService) ListChatLocations(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLocationsReply, error) {
	return s.uc.ListChatLocations(ctx, req)
}
func (s *BffChatsService) ListChats(ctx context.Context, req *chats_v1.ListChatsRequest) (*chats_v1.ListChatsReply, error) {
	return s.uc.ListChats(ctx, req)
}
func (s *BffChatsService) ListMembers(ctx context.Context, req *chats_v1.ListMembersRequest) (*chats_v1.ListMembersReply, error) {
	return s.uc.ListMembers(ctx, req)
}
func (s *BffChatsService) ListMessages(ctx context.Context, req *chats_v1.ListMessagesRequest) (*chats_v1.ListMessagesReply, error) {
	return s.uc.ListMessages(ctx, req)
}
func (s *BffChatsService) SendMessage(ctx context.Context, req *chats_v1.SendMessageRequest) (*chats_v1.MessageReply, error) {
	return s.uc.SendMessage(ctx, req)
}
func (s *BffChatsService) UpdateGroupChat(ctx context.Context, req *chats_v1.UpdateGroupChatRequest) (*chats_v1.EmptyReply, error) {
	return s.uc.UpdateGroupChat(ctx, req)
}
