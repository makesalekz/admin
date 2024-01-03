package biz

import (
	"context"

	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
)

type BffChatsUseCase struct {
	chats *data.ChatsRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffChatsUseCase(
	chats *data.ChatsRemote,
) (*BffChatsUseCase, error) {
	return &BffChatsUseCase{
		chats: chats,
	}, nil
}

func (uc *BffChatsUseCase) CreateDirectChat(ctx context.Context, req *chats_v1.CreateDirectChatRequest) (*chats_v1.ChatReply, error) {
	return uc.chats.CreateDirectChat(ctx, req)
}

func (uc *BffChatsUseCase) CreateGroupChat(ctx context.Context, req *chats_v1.CreateGroupChatRequest) (*chats_v1.ChatReply, error) {
	return uc.chats.CreateGroupChat(ctx, req)
}

func (uc *BffChatsUseCase) CreateEventChat(ctx context.Context, req *chats_v1.CreateEventChatRequest) (*chats_v1.ChatReply, error) {
	return uc.chats.CreateEventChat(ctx, req)
}

func (uc *BffChatsUseCase) UpdateGroupChat(ctx context.Context, req *chats_v1.UpdateGroupChatRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.UpdateGroupChat(ctx, req)
}

func (uc *BffChatsUseCase) GetChat(ctx context.Context, req *chats_v1.ChatRequest) (*chats_v1.ChatReply, error) {
	return uc.chats.GetChat(ctx, req)
}

func (uc *BffChatsUseCase) ClearChat(ctx context.Context, req *chats_v1.ClearChatRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.ClearChat(ctx, req)
}

func (uc *BffChatsUseCase) DeleteChat(ctx context.Context, req *chats_v1.DeleteChatRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.DeleteChat(ctx, req)
}

func (uc *BffChatsUseCase) DoActionOnChat(ctx context.Context, req *chats_v1.ChatActionRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.DoActionOnChat(ctx, req)
}

func (uc *BffChatsUseCase) ListChats(ctx context.Context, req *chats_v1.ListChatsRequest) (*chats_v1.ListChatsReply, error) {
	return uc.chats.ListChats(ctx, req)
}

func (uc *BffChatsUseCase) ListChatLocations(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLocationsReply, error) {
	return uc.chats.ListChatLocations(ctx, req)
}

func (uc *BffChatsUseCase) ListChatLinks(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLinksReply, error) {
	return uc.chats.ListChatLinks(ctx, req)
}

func (uc *BffChatsUseCase) ListChatEvents(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatEventsReply, error) {
	return uc.chats.ListChatEvents(ctx, req)
}

func (uc *BffChatsUseCase) ListChatContacts(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatContactsReply, error) {
	return uc.chats.ListChatContacts(ctx, req)
}

func (uc *BffChatsUseCase) DeleteAttachment(ctx context.Context, req *chats_v1.DeleteAttachmentRequest) (*chats_v1.DeleteAttachmentReply, error) {
	return uc.chats.DeleteAttachment(ctx, req)
}

func (uc *BffChatsUseCase) ListAttachments(ctx context.Context, req *chats_v1.ListAttachmentsRequest) (*chats_v1.ListAttachmentsReply, error) {
	return uc.chats.ListAttachments(ctx, req)
}

func (uc *BffChatsUseCase) InviteMembers(ctx context.Context, req *chats_v1.InviteMembersRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.InviteMembers(ctx, req)
}

func (uc *BffChatsUseCase) ListMembers(ctx context.Context, req *chats_v1.ListMembersRequest) (*chats_v1.ListMembersReply, error) {
	return uc.chats.ListMembers(ctx, req)
}

func (uc *BffChatsUseCase) JoinChat(ctx context.Context, req *chats_v1.ChatRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.JoinChat(ctx, req)
}

func (uc *BffChatsUseCase) KickMember(ctx context.Context, req *chats_v1.ChatMemberRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.KickMember(ctx, req)
}

func (uc *BffChatsUseCase) ChangeMemberRole(ctx context.Context, req *chats_v1.ChangeMemberRoleRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.ChangeMemberRole(ctx, req)
}

func (uc *BffChatsUseCase) ChangeMemberAutosave(ctx context.Context, req *chats_v1.ChangeMemberAutosaveRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.ChangeMemberAutosave(ctx, req)
}

func (uc *BffChatsUseCase) GetDirectChatMembership(ctx context.Context, req *chats_v1.DirectChatMembershipRequest) (*chats_v1.MembershipReply, error) {
	return uc.chats.GetDirectChatMembership(ctx, req)
}

func (uc *BffChatsUseCase) SendMessage(ctx context.Context, req *chats_v1.SendMessageRequest) (*chats_v1.MessageReply, error) {
	return uc.chats.SendMessage(ctx, req)
}

func (uc *BffChatsUseCase) ListMessages(ctx context.Context, req *chats_v1.ListMessagesRequest) (*chats_v1.ListMessagesReply, error) {
	return uc.chats.ListMessages(ctx, req)
}

func (uc *BffChatsUseCase) DeleteMessage(ctx context.Context, req *chats_v1.MessageRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.DeleteMessage(ctx, req)
}

func (uc *BffChatsUseCase) DoActionOnMessage(ctx context.Context, req *chats_v1.MessageActionRequest) (*chats_v1.MessageReply, error) {
	return uc.chats.DoActionOnMessage(ctx, req)
}
