package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/config"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

type ChatsRemote struct {
	dialer *dialer.Dialer
}

func NewChatsRemote(
	conf *conf.Bootstrap,
	c *config.Config,
	jwt *jwtp.JwtProcessor,
) (*ChatsRemote, error) {
	d, err := dialer.NewServiceDialer(c, jwt, "chats", conf.Discovery.Chats)
	if err != nil {
		return nil, err
	}

	return &ChatsRemote{
		dialer: d,
	}, nil
}

func (r *ChatsRemote) getChatsClient(ctx context.Context) (chats_v1.ChatsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to chats: %s", err.Error())
	}

	return chats_v1.NewChatsClient(conn), nil
}

func (r *ChatsRemote) getAttachmentsClient(ctx context.Context) (chats_v1.AttachmentsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to chats: %s", err.Error())
	}

	return chats_v1.NewAttachmentsClient(conn), nil
}

func (r *ChatsRemote) getMembersClient(ctx context.Context) (chats_v1.MembersClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to chats: %s", err.Error())
	}

	return chats_v1.NewMembersClient(conn), nil
}

func (r *ChatsRemote) getMessagesClient(ctx context.Context) (chats_v1.MessagesClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to chats: %s", err.Error())
	}

	return chats_v1.NewMessagesClient(conn), nil
}

func (r *ChatsRemote) CreateDirectChat(ctx context.Context, req *chats_v1.CreateDirectChatRequest) (*chats_v1.ChatReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.CreateDirectChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) CreateGroupChat(ctx context.Context, req *chats_v1.CreateGroupChatRequest) (*chats_v1.ChatReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.CreateGroupChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) CreateEventChat(ctx context.Context, req *chats_v1.CreateEventChatRequest) (*chats_v1.ChatReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.CreateEventChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) UpdateGroupChat(ctx context.Context, req *chats_v1.UpdateGroupChatRequest) (*utils_v1.EmptyReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.UpdateGroupChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) GetChat(ctx context.Context, req *chats_v1.ChatRequest) (*chats_v1.ChatReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.GetChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) ClearChat(ctx context.Context, req *chats_v1.ClearChatRequest) (*utils_v1.EmptyReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.ClearChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) DeleteChat(ctx context.Context, req *chats_v1.DeleteChatRequest) (*utils_v1.EmptyReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.DeleteChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) DoActionOnChat(ctx context.Context, req *chats_v1.ChatActionRequest) (*utils_v1.EmptyReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.DoActionOnChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) ListChats(ctx context.Context, req *chats_v1.ListChatsRequest) (*chats_v1.ListChatsReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.ListChats(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) ListChatLocations(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLocationsReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.ListChatLocations(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) ListChatLinks(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLinksReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.ListChatLinks(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) ListChatEvents(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatEventsReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.ListChatEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) ListChatContacts(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatContactsReply, error) {
	chatsClient, err := r.getChatsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyChats, err := chatsClient.ListChatContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyChats, nil
}

func (r *ChatsRemote) DeleteAttachment(ctx context.Context, req *chats_v1.DeleteAttachmentRequest) (*utils_v1.EmptyReply, error) {
	attachmentsClient, err := r.getAttachmentsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := attachmentsClient.DeleteAttachment(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) ListAttachments(ctx context.Context, req *chats_v1.ListAttachmentsRequest) (*chats_v1.ListAttachmentsReply, error) {
	attachmentsClient, err := r.getAttachmentsClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := attachmentsClient.ListAttachments(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) InviteMembers(ctx context.Context, req *chats_v1.InviteMembersRequest) (*chats_v1.InviteMembersReply, error) {
	membersClient, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := membersClient.InviteMembers(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) ListMembers(ctx context.Context, req *chats_v1.ListMembersRequest) (*chats_v1.ListMembersReply, error) {
	membersClient, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := membersClient.ListMembers(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) JoinChat(ctx context.Context, req *chats_v1.ChatRequest) (*utils_v1.EmptyReply, error) {
	membersClient, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := membersClient.JoinChat(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) KickMember(ctx context.Context, req *chats_v1.ChatMemberRequest) (*utils_v1.EmptyReply, error) {
	membersClient, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := membersClient.KickMember(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) ChangeMemberRole(ctx context.Context, req *chats_v1.ChangeMemberRoleRequest) (*utils_v1.EmptyReply, error) {
	membersClient, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := membersClient.ChangeMemberRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) ChangeMemberAutosave(ctx context.Context, req *chats_v1.ChangeMemberAutosaveRequest) (*utils_v1.EmptyReply, error) {
	membersClient, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := membersClient.ChangeMemberAutosave(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) GetDirectChatMembership(ctx context.Context, req *chats_v1.DirectChatMembershipRequest) (*chats_v1.MembershipReply, error) {
	membersClient, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMembers, err := membersClient.GetDirectChatMembership(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}

func (r *ChatsRemote) SendMessage(ctx context.Context, req *chats_v1.SendMessageRequest) (*chats_v1.MessageReply, error) {
	messagesClient, err := r.getMessagesClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMessages, err := messagesClient.SendMessage(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMessages, nil
}

func (r *ChatsRemote) ListMessages(ctx context.Context, req *chats_v1.ListMessagesRequest) (*chats_v1.ListMessagesReply, error) {
	messagesClient, err := r.getMessagesClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMessages, err := messagesClient.ListMessages(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMessages, nil
}

func (r *ChatsRemote) DeleteMessage(ctx context.Context, req *chats_v1.MessageRequest) (*utils_v1.EmptyReply, error) {
	messagesClient, err := r.getMessagesClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMessages, err := messagesClient.DeleteMessage(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMessages, nil
}

func (r *ChatsRemote) DoActionOnMessage(ctx context.Context, req *chats_v1.MessageActionRequest) (*chats_v1.MessageReply, error) {
	messagesClient, err := r.getMessagesClient(ctx)
	if err != nil {
		return nil, err
	}

	replyMessages, err := messagesClient.DoActionOnMessage(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyMessages, nil
}
