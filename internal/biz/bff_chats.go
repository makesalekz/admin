package biz

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	"gitlab.calendaria.team/services/utils/v1/jwt"
	"golang.org/x/exp/maps"
)

type BffChatsUseCase struct {
	chats    *data.ChatsRemote
	iam      *data.IamRemote
	events   *data.EventsRemote
	contacts *data.ContactsRemote
	jwt      jwt.JwtProcessor
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffChatsUseCase(
	chats *data.ChatsRemote,
	iam *data.IamRemote,
	events *data.EventsRemote,
	contacts *data.ContactsRemote,
) (*BffChatsUseCase, error) {
	return &BffChatsUseCase{
		chats:    chats,
		iam:      iam,
		events:   events,
		contacts: contacts,
	}, nil
}

func (uc *BffChatsUseCase) gatherEventIds(chats ...*chats_v1.Chat) []int64 {
	eventIds := make(map[int64]struct{})
	for _, chat := range chats {
		lastMessage := chat.LastMessage
		eventIds[*chat.EventId] = struct{}{}

		if lastMessage != nil && lastMessage.Content != nil {
			eventIds[*lastMessage.Content.EventId] = struct{}{}
		}
	}

	return maps.Keys(eventIds)
}

func (uc *BffChatsUseCase) gatherContactIds(chats ...*chats_v1.Chat) []int64 {
	contactIds := make(map[int64]struct{})
	for _, chat := range chats {
		lastMessage := chat.LastMessage

		if lastMessage != nil && lastMessage.Content != nil && lastMessage.Content.ContactId != nil {
			contactIds[*lastMessage.Content.ContactId] = struct{}{}
		}
	}

	return maps.Keys(contactIds)
}

func (uc *BffChatsUseCase) gatherUserIds(events []*events_v1.Event, chats ...*chats_v1.Chat) []int64 {
	userIds := make(map[int64]struct{})

	for _, chat := range chats {
		lastMessage := chat.LastMessage
		if lastMessage != nil && lastMessage.Action != nil && lastMessage.Action.Message != nil {
			userIds[lastMessage.Action.Message.UserId] = struct{}{}
		}

		if lastMessage != nil && lastMessage.Action != nil {
			for _, targetUserId := range lastMessage.Action.TargetUsersIds {
				userIds[targetUserId] = struct{}{}
			}
		}
	}

	for _, event := range events {
		userIds[event.OwnerId] = struct{}{}
	}

	return maps.Keys(userIds)
}

func (uc *BffChatsUseCase) gatherMessagesEventIds(messages ...*chats_v1.Message) []int64 {
	eventIds := map[int64]struct{}{}
	for _, message := range messages {
		if message.Content != nil {
			eventIds[*message.Content.EventId] = struct{}{}
		}
	}

	return maps.Keys(eventIds)
}

func (uc *BffChatsUseCase) gatherMessagesContactIds(messages ...*chats_v1.Message) []int64 {
	contactIds := map[int64]struct{}{}
	for _, message := range messages {
		if message.Content != nil {
			contactIds[*message.Content.ContactId] = struct{}{}
		}
	}

	return maps.Keys(contactIds)
}

func (uc *BffChatsUseCase) gatherMessagesUserIds(ctx context.Context, messages ...*chats_v1.Message) []int64 {
	userId := uc.jwt.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil
	}

	userIds := map[int64]struct{}{userId: {}}

	for _, message := range messages {
		userIds[message.UserId] = struct{}{}

		if message.Action != nil {
			for _, targetUserId := range message.Action.TargetUsersIds {
				userIds[targetUserId] = struct{}{}
			}
		}

		if message.Content != nil && message.Content.ReplyTo != nil {
			userIds[message.Content.ReplyTo.UserId] = struct{}{}
		}

		if message.Action != nil && message.Action.Message != nil {
			userIds[message.Action.Message.UserId] = struct{}{}
		}
	}

	return maps.Keys(userIds)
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

	eventIds := uc.gatherEventIds(chat.Chat)
	events, err := uc.events.GetEvents(ctx, &events_v1.GetEventsRequest{EventsIds: eventIds})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Events = events.Events

	userIds := uc.gatherUserIds(events.Events, chat.Chat)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Users = users.Users

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListChats(ctx context.Context, req *chats_v1.ListChatsRequest) (*v1.ListChatsReply, error) {
	chats, err := uc.chats.ListChats(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ListChatsReply{
		Chats:    chats.Chats,
		Paginate: chats.Paginate,
	}

	eventIds := uc.gatherEventIds(chats.Chats...)
	events, err := uc.events.GetEvents(ctx, &events_v1.GetEventsRequest{EventsIds: eventIds})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Events = events.Events

	userIds := uc.gatherUserIds(events.Events, chats.Chats...)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Users = users.Users

	contactIds := uc.gatherContactIds(chats.Chats...)
	contacts, err := uc.contacts.GetContacts(ctx, &contacts_v1.GetContactsRequest{Ids: contactIds})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Contacts = contacts.Contacts

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListChatLinks(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatLinksReply, error) {
	links, err := uc.chats.ListChatLinks(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ListChatLinksReply{
		Links:    links.Links,
		Paginate: links.Paginate,
	}

	userIds := make(map[int64]struct{})
	for _, link := range links.Links {
		userIds[link.OwnerId] = struct{}{}
	}

	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: maps.Keys(userIds)})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Users = users.Users

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListChatEvents(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatEventsReply, error) {
	chatEvents, err := uc.chats.ListChatEvents(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ListChatEventsReply{
		Paginate: chatEvents.Paginate,
	}

	events, err := uc.events.GetEvents(ctx, &events_v1.GetEventsRequest{EventsIds: chatEvents.EventIds})
	if err != nil {
		return nil, err
	}
	chatReply.Events = events.Events

	userIds := uc.gatherUserIds(events.Events)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Users = users.Users

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListChatContacts(ctx context.Context, req *chats_v1.ChatListRequest) (*v1.ListChatContactsReply, error) {
	chatContacts, err := uc.chats.ListChatContacts(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ListChatContactsReply{
		Paginate: chatContacts.Paginate,
	}

	contacts, err := uc.contacts.GetContacts(ctx, &contacts_v1.GetContactsRequest{Ids: chatContacts.ContactIds})
	if err != nil {
		return nil, err
	}
	chatReply.Contacts = contacts.Contacts

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListAttachments(ctx context.Context, req *chats_v1.ListAttachmentsRequest) (*v1.ListAttachmentsReply, error) {
	attachments, err := uc.chats.ListAttachments(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ListAttachmentsReply{
		Attachments: attachments.Attachments,
		Members:     attachments.Members,
		Paginate:    attachments.Paginate,
	}

	userIds := map[int64]struct{}{}
	for _, attachment := range attachments.Attachments {
		if attachment.Media != nil && attachment.Media.OwnerId != 0 {
			userIds[attachment.Media.OwnerId] = struct{}{}
		}
	}

	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: maps.Keys(userIds)})
	if err != nil {
		return chatReply, nil
	}
	chatReply.Users = users.Users

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListMembers(ctx context.Context, req *chats_v1.ListMembersRequest) (*v1.ListMembersReply, error) {
	members, err := uc.chats.ListMembers(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply := &v1.ListMembersReply{
		Members:  members.Members,
		Paginate: members.Paginate,
	}

	userIds := map[int64]struct{}{}
	for _, member := range members.Members {
		if member.UserId != nil {
			userIds[*member.UserId] = struct{}{}
		}
	}

	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: maps.Keys(userIds)})
	if err != nil {
		return nil, chats_v1.ErrorServiceFailed("iam (get users): %s", err.Error())
	}
	chatReply.Users = users.Users

	return chatReply, nil
}

func (uc *BffChatsUseCase) SendMessage(ctx context.Context, req *chats_v1.SendMessageRequest) (*v1.MessageReply, error) {
	message, err := uc.chats.SendMessage(ctx, req)
	if err != nil {
		return nil, err
	}
	messageReply := &v1.MessageReply{
		Message: message.Message,
	}

	userIds := uc.gatherMessagesUserIds(ctx, message.Message)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		return messageReply, nil
	}
	messageReply.Users = users.Users

	contact, err := uc.contacts.GetContact(ctx, &contacts_v1.GetContactRequest{ContactId: *req.ContactId})
	if err != nil {
		return messageReply, nil
	}
	messageReply.Contacts = []*contacts_v1.Contact{contact.Contact}

	event, err := uc.events.GetEvent(ctx, &events_v1.EventRequest{EventId: *req.EventId})
	if err != nil {
		return messageReply, nil
	}
	messageReply.Events = []*events_v1.Event{event.Event}

	return messageReply, nil
}

func (uc *BffChatsUseCase) ListMessages(ctx context.Context, req *chats_v1.ListMessagesRequest) (*v1.ListMessagesReply, error) {
	messages, err := uc.chats.ListMessages(ctx, req)
	if err != nil {
		return nil, err
	}
	messagesReply := &v1.ListMessagesReply{
		Messages: messages.Messages,
		Paginate: messages.Paginate,
	}

	userIds := uc.gatherMessagesUserIds(ctx, messages.Messages...)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		return messagesReply, nil
	}
	messagesReply.Users = users.Users

	eventIds := uc.gatherMessagesEventIds(messages.Messages...)
	events, err := uc.events.GetEvents(ctx, &events_v1.GetEventsRequest{EventsIds: eventIds})
	if err != nil {
		return messagesReply, nil
	}
	messagesReply.Events = events.Events

	contactIds := uc.gatherMessagesContactIds(messages.Messages...)
	contacts, err := uc.contacts.GetContacts(ctx, &contacts_v1.GetContactsRequest{Ids: contactIds})
	if err != nil {
		return messagesReply, nil
	}
	messagesReply.Contacts = contacts.Contacts

	return messagesReply, nil
}

func (uc *BffChatsUseCase) DoActionOnMessage(ctx context.Context, req *chats_v1.MessageActionRequest) (*v1.MessageReply, error) {
	message, err := uc.chats.DoActionOnMessage(ctx, req)
	if err != nil {
		return nil, err
	}
	messagesReply := &v1.MessageReply{
		Message: message.Message,
	}

	userIds := uc.gatherMessagesUserIds(ctx, message.Message)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		return messagesReply, nil
	}
	messagesReply.Users = users.Users

	return messagesReply, nil
}

func (uc *BffChatsUseCase) ListChatLocations(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLocationsReply, error) {
	return uc.chats.ListChatLocations(ctx, req)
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
