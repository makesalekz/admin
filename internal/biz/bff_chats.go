package biz

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	"gitlab.calendaria.team/services/utils/v1/jwt"
)

type BffChatsUseCase struct {
	chats *data.ChatsRemote
	iam   *data.IamRemote
	jwt   jwt.JwtProcessor
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffChatsUseCase(
	chats *data.ChatsRemote,
	iam *data.IamRemote,
) (*BffChatsUseCase, error) {
	return &BffChatsUseCase{
		chats: chats,
		iam:   iam,
	}, nil
}

func (uc *BffChatsUseCase) CreateDirectChat(ctx context.Context, req *chats_v1.CreateDirectChatRequest) (*v1.ChatReply, error) {
	directChat, err := uc.chats.CreateDirectChat(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ChatReply{Chat: directChat.Chat}

	companionId := req.UserId

	companion, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{UserId: companionId})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Users = []*iam_v1.UserShort{companion.User}

	return chatReply, nil
}

func (uc *BffChatsUseCase) CreateGroupChat(ctx context.Context, req *chats_v1.CreateGroupChatRequest) (*v1.ChatReply, error) {
	groupChat, err := uc.chats.CreateGroupChat(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ChatReply{Chat: groupChat.Chat}

	ownerId := uc.jwt.GetUserIdFromContext(ctx)
	if ownerId == 0 {
		return nil, chats_v1.ErrorUnauthorized("invalid token")
	}

	owner, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{UserId: ownerId})
	if err != nil {
		return nil, chats_v1.ErrorServiceFailed("iam (get user): %s", err.Error())
	}
	chatReply.Users = []*iam_v1.UserShort{owner.User}

	return chatReply, nil
}

func (uc *BffChatsUseCase) CreateEventChat(ctx context.Context, req *chats_v1.CreateEventChatRequest) (*v1.ChatReply, error) {
	eventChat, err := uc.chats.CreateEventChat(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ChatReply{Chat: eventChat.Chat}

	ownerId := uc.jwt.GetUserIdFromContext(ctx)
	if ownerId == 0 {
		return nil, chats_v1.ErrorUnauthorized("invalid token")
	}

	owner, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{UserId: ownerId})
	if err != nil {
		return nil, chats_v1.ErrorServiceFailed("iam (get user): %s", err.Error())
	}
	chatReply.Users = []*iam_v1.UserShort{owner.User}

	return chatReply, nil
}

func (uc *BffChatsUseCase) GetChat(ctx context.Context, req *chats_v1.ChatRequest) (*v1.ChatReply, error) {
	chat, err := uc.chats.GetChat(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ChatReply{Chat: chat.Chat}

	// ownerId := uc.jwt.GetUserIdFromContext(ctx)
	// if ownerId == 0 {
	// 	return nil, chats_v1.ErrorUnauthorized("invalid token")
	// }
	// userIds := map[int64]struct{}{ownerId: struct{}{}}
	// userIds[*chat.Chat.CompanionId] = struct{}{}
	// userIds[chat.Chat.LastMessage.UserId] = struct{}{}
	// userIds[chat.Chat.LastMessage.Content.ReplyTo.UserId]

	// eventIds := map[int64]struct{}{}
	// eventIds[chat.Chat.EventId] = struct{}{}
	// eventIds[*chat.Chat.LastMessage.Content.EventId] = struct{}{}

	return chatReply, nil

}

func (uc *BffChatsUseCase) ListChats(ctx context.Context, req *chats_v1.ListChatsRequest) (*v1.ListChatsReply, error) {
	chat, err := uc.chats.ListChats(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ListChatsReply{Chat: chat.Chat}

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListChatLocations(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatLocationsReply, error) {
	return uc.chats.ListChatLocations(ctx, req)
}

func (uc *BffChatsUseCase) ListChatLinks(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatLinksReply, error) {
	return uc.chats.ListChatLinks(ctx, req)
}

func (uc *BffChatsUseCase) ListChatEvents(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatEventsReply, error) {
	return uc.chats.ListChatEvents(ctx, req)
}

func (uc *BffChatsUseCase) ListChatContacts(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatContactsReply, error) {
	return uc.chats.ListChatContacts(ctx, req)
}

func (uc *BffChatsUseCase) ListAttachments(ctx context.Context, req *chats_v1.ListAttachmentsRequest) (*v1.ListAttachmentsReply, error) {
	return uc.chats.ListAttachments(ctx, req)
}

func (uc *BffChatsUseCase) ListMembers(ctx context.Context, req *chats_v1.ListMembersRequest) (*v1.ListMembersReply, error) {
	return uc.chats.ListMembers(ctx, req)
}

func (uc *BffChatsUseCase) SendMessage(ctx context.Context, req *chats_v1.SendMessageRequest) (*v1.MessageReply, error) {
	return uc.chats.SendMessage(ctx, req)
}

func (uc *BffChatsUseCase) ListMessages(ctx context.Context, req *chats_v1.ListMessagesRequest) (*v1.ListMessagesReply, error) {
	return uc.chats.ListMessages(ctx, req)
}

func (uc *BffChatsUseCase) DoActionOnMessage(ctx context.Context, req *chats_v1.MessageActionRequest) (*v1.MessageReply, error) {
	return uc.chats.DoActionOnMessage(ctx, req)
}

func (uc *BffChatsUseCase) DeleteMessage(ctx context.Context, req *chats_v1.MessageRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.DeleteMessage(ctx, req)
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

func (uc *BffChatsUseCase) InviteMembers(ctx context.Context, req *chats_v1.InviteMembersRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.InviteMembers(ctx, req)
}

func (uc *BffChatsUseCase) DeleteAttachment(ctx context.Context, req *chats_v1.DeleteAttachmentRequest) (*chats_v1.DeleteAttachmentReply, error) {
	return uc.chats.DeleteAttachment(ctx, req)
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

func (uc *BffChatsUseCase) UpdateGroupChat(ctx context.Context, req *chats_v1.UpdateGroupChatRequest) (*chats_v1.EmptyReply, error) {
	return uc.chats.UpdateGroupChat(ctx, req)
}
