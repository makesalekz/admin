package biz

import (
	"context"
	"sync"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v2/auth"

	"github.com/go-kratos/kratos/v2/log"
	"golang.org/x/exp/maps"
	"golang.org/x/exp/slices"
)

type BffChatsUseCase struct {
	log      *log.Helper
	chats    *data.ChatsRemote
	iam      *data.IamRemote
	events   *data.EventsRemote
	contacts *data.ContactsRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffChatsUseCase(
	logger log.Logger,
	chats *data.ChatsRemote,
	iam *data.IamRemote,
	events *data.EventsRemote,
	contacts *data.ContactsRemote,
) (*BffChatsUseCase, error) {
	return &BffChatsUseCase{
		log:      log.NewHelper(log.With(logger, "module", "usecase/bff_chats")),
		chats:    chats,
		iam:      iam,
		events:   events,
		contacts: contacts,
	}, nil
}

func (uc *BffChatsUseCase) excludeContactIds(contacts []*contacts_v1.Contact, contactIds []int64) []int64 {
	contactMap := make(map[int64]*contacts_v1.Contact)
	for _, contact := range contacts {
		contactMap[contact.Id] = contact
	}

	contactIds = slices.DeleteFunc(contactIds, func(id int64) bool {
		_, ok := contactMap[id]
		return ok
	})

	return contactIds
}

func (uc *BffChatsUseCase) gatherMessagesEventIds(messages ...*chats_v1.Message) map[int64]struct{} {
	eventIds := map[int64]struct{}{}
	for _, message := range messages {
		if message == nil {
			continue
		}

		if message.Content != nil && message.Content.EventId != nil {
			eventIds[*message.Content.EventId] = struct{}{}
		}
	}

	return eventIds
}

func (uc *BffChatsUseCase) gatherMessagesContactIds(messages ...*chats_v1.Message) map[int64]struct{} {
	contactIds := map[int64]struct{}{}
	for _, message := range messages {
		if message == nil {
			continue
		}

		if message.Content != nil && message.Content.ContactId != nil {
			contactIds[*message.Content.ContactId] = struct{}{}
		}
	}

	return contactIds
}

func (uc *BffChatsUseCase) gatherMessagesUserIds(userId int64, messages ...*chats_v1.Message) map[int64]struct{} {
	userIds := map[int64]struct{}{userId: {}}

	for _, message := range messages {
		if message == nil {
			continue
		}

		userIds[message.UserId] = struct{}{}

		if message.Action != nil {
			if message.Action.Message != nil {
				userIds[message.Action.Message.UserId] = struct{}{}
			}

			for _, targetUserId := range message.Action.TargetUsersIds {
				userIds[targetUserId] = struct{}{}
			}
		}

		if message.Content != nil && message.Content.ReplyTo != nil {
			userIds[message.Content.ReplyTo.UserId] = struct{}{}
		}

		if message.Content != nil && message.Content.Event != nil {
			userIds[message.Content.Event.OwnerId] = struct{}{}
		}
	}

	return userIds
}

func (uc *BffChatsUseCase) gatherEventIds(chats ...*chats_v1.Chat) []int64 {
	eventIds := make(map[int64]struct{})
	for _, chat := range chats {
		if chat == nil {
			continue
		}

		lastMessage := chat.LastMessage
		if lastMessage != nil {
			lastMessageEventIds := uc.gatherMessagesEventIds(lastMessage)
			maps.Copy(eventIds, lastMessageEventIds)
		}

		if chat.EventId != nil {
			eventIds[*chat.EventId] = struct{}{}
		}
	}

	return maps.Keys(eventIds)
}

func (uc *BffChatsUseCase) gatherContactIds(chats ...*chats_v1.Chat) []int64 {
	contactIds := make(map[int64]struct{})
	for _, chat := range chats {
		if chat == nil {
			continue
		}

		lastMessage := chat.LastMessage
		if lastMessage != nil {
			lastMessageContactIds := uc.gatherMessagesContactIds(lastMessage)
			maps.Copy(contactIds, lastMessageContactIds)
		}
	}

	return maps.Keys(contactIds)
}

func (uc *BffChatsUseCase) gatherUserIds(
	actorId int64,
	events []*events_v1.Event,
	attachments []*chats_v1.Attachment,
	members []*chats_v1.Member,
	links []*chats_v1.Link,
	contacts []*contacts_v1.Contact,
	chats ...*chats_v1.Chat,
) []int64 {
	userIds := make(map[int64]struct{})

	for _, chat := range chats {
		if chat == nil {
			continue
		}

		if chat.CompanionId != nil && *chat.CompanionId != 0 {
			userIds[*chat.CompanionId] = struct{}{}
		}

		lastMessage := chat.LastMessage
		if lastMessage != nil {
			lastMessageUserIds := uc.gatherMessagesUserIds(actorId, lastMessage)
			maps.Copy(userIds, lastMessageUserIds)
		}
	}

	for _, event := range events {
		if event != nil {
			userIds[event.OwnerId] = struct{}{}
		}
	}

	for _, attachment := range attachments {
		if attachment == nil {
			continue
		}

		if attachment.Media != nil && attachment.Media.OwnerId != 0 {
			userIds[attachment.Media.OwnerId] = struct{}{}
		}
	}

	for _, member := range members {
		if member == nil {
			continue
		}

		if member.UserId != nil {
			userIds[*member.UserId] = struct{}{}
		}
	}

	for _, link := range links {
		if link == nil {
			continue
		}

		userIds[link.OwnerId] = struct{}{}
	}

	for _, contact := range contacts {
		if contact == nil {
			continue
		}

		if contact.UserId != nil {
			userIds[*contact.UserId] = struct{}{}
		}
	}

	return maps.Keys(userIds)
}

func (uc *BffChatsUseCase) CreateDirectChat(ctx context.Context, req *chats_v1.CreateDirectChatRequest) (*v1.ChatReply, error) {
	chatReply := &v1.ChatReply{}

	user, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{UserId: req.UserId})
	if err != nil {
		return nil, chats_v1.ErrorServiceFailed("iam (get user): %s", err.Error())
	}
	chatReply.Users = []*iam_v1.UserShort{user.User}

	directChat, err := uc.chats.CreateDirectChat(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply.Chat = directChat.Chat

	if directChat.Chat.CompanionId != nil {
		contact, err := uc.contacts.GetContactsByUserId(ctx, &contacts_v1.UserIdRequest{ActorId: auth.GetActorIdFromContext(ctx), UserId: *directChat.Chat.CompanionId})
		if err != nil {
			uc.log.Error("can't get contacts, %s", err.Error())

			return chatReply, nil
		}
		chatReply.Contacts = contact.Contacts
	}

	return chatReply, nil
}

func (uc *BffChatsUseCase) CreateGroupChat(ctx context.Context, req *chats_v1.CreateGroupChatRequest) (*v1.ChatReply, error) {
	chatReply := &v1.ChatReply{}

	owner, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{UserId: auth.GetActorIdFromContext(ctx)})
	if err != nil {
		return nil, chats_v1.ErrorServiceFailed("iam (get user): %s", err.Error())
	}
	chatReply.Users = []*iam_v1.UserShort{owner.User}

	groupChat, err := uc.chats.CreateGroupChat(ctx, req)
	if err != nil {
		return nil, err
	}
	chatReply.Chat = groupChat.Chat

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
		uc.log.Error("can't get events, %s", err.Error())

		return chatReply, nil
	}
	chatReply.Events = events.Events

	actorId := auth.GetActorIdFromContext(ctx)
	userIds := uc.gatherUserIds(
		actorId,
		events.Events,
		nil,
		nil,
		nil,
		nil,
		chat.Chat,
	)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

		return chatReply, nil
	}
	chatReply.Users = users.Users

	contacts, err := uc.contacts.GetContactsByUserIds(ctx, &contacts_v1.UserIdsRequest{ActorId: actorId, UserIds: userIds})
	if err != nil {
		return nil, err
	}
	chatReply.Contacts = contacts.Contacts

	contactIds := uc.excludeContactIds(contacts.Contacts, uc.gatherContactIds(chat.Chat))
	if len(contactIds) > 0 {
		contacts, err := uc.contacts.GetContacts(ctx, &contacts_v1.GetContactsRequest{Ids: contactIds})
		if err != nil {
			uc.log.Error("can't get contacts, %s", err.Error())

			return chatReply, nil
		}
		chatReply.Contacts = append(chatReply.Contacts, contacts.Contacts...)
	}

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
		uc.log.Error("can't get events, %s", err.Error())

		return chatReply, nil
	}
	chatReply.Events = events.Events

	actorId := auth.GetActorIdFromContext(ctx)
	userIds := uc.gatherUserIds(
		actorId,
		events.Events,
		nil,
		nil,
		nil,
		nil,
		chats.Chats...,
	)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

		return chatReply, nil
	}
	chatReply.Users = users.Users

	contacts, err := uc.contacts.GetContactsByUserIds(ctx, &contacts_v1.UserIdsRequest{ActorId: actorId, UserIds: userIds})
	if err != nil {
		return nil, err
	}
	chatReply.Contacts = contacts.Contacts

	contactIds := uc.excludeContactIds(contacts.Contacts, uc.gatherContactIds(chatReply.Chats...))
	if len(contactIds) > 0 {
		contacts, err := uc.contacts.GetContacts(ctx, &contacts_v1.GetContactsRequest{Ids: contactIds})
		if err != nil {
			uc.log.Error("can't get contacts, %s", err.Error())

			return chatReply, nil
		}
		chatReply.Contacts = append(chatReply.Contacts, contacts.Contacts...)
	}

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

	userIds := uc.gatherUserIds(
		auth.GetActorIdFromContext(ctx),
		nil,
		nil,
		nil,
		links.Links,
		nil,
	)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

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

	userIds := uc.gatherUserIds(
		auth.GetActorIdFromContext(ctx),
		events.Events,
		nil,
		nil,
		nil,
		nil,
	)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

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

	userIds := uc.gatherUserIds(
		auth.GetActorIdFromContext(ctx),
		nil,
		nil,
		nil,
		nil,
		contacts.Contacts,
	)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

		return chatReply, nil
	}
	chatReply.Users = users.Users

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

	userIds := uc.gatherUserIds(
		auth.GetActorIdFromContext(ctx),
		nil,
		attachments.Attachments,
		attachments.Members,
		nil,
		nil,
	)

	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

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

	userIds := uc.gatherUserIds(
		auth.GetActorIdFromContext(ctx),
		nil,
		nil,
		members.Members,
		nil,
		nil,
	)

	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		return nil, chats_v1.ErrorServiceFailed("iam (get users): %s", err.Error())
	}
	chatReply.Users = users.Users

	return chatReply, nil
}

func (uc *BffChatsUseCase) SendMessage(ctx context.Context, req *chats_v1.SendMessageRequest) (*v1.MessageReply, error) {
	messageReply := &v1.MessageReply{}

	if req.ContactId != nil {
		contact, err := uc.contacts.GetContact(ctx, &contacts_v1.GetContactRequest{ContactId: *req.ContactId})
		if err != nil {
			return nil, err
		}
		messageReply.Contacts = []*contacts_v1.Contact{contact.Contact}
	}

	if req.EventId != nil {
		event, err := uc.events.GetEvent(ctx, &events_v1.EventRequest{EventId: *req.EventId})
		if err != nil {
			return nil, err
		}
		messageReply.Events = []*events_v1.Event{event.Event}
	}

	message, err := uc.chats.SendMessage(ctx, req)
	if err != nil {
		return nil, err
	}
	messageReply.Message = message.Message

	userIds := uc.gatherMessagesUserIds(auth.GetActorIdFromContext(ctx), message.Message)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: maps.Keys(userIds)})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

		return messageReply, nil
	}
	messageReply.Users = users.Users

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

	wg := sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()

		userIds := uc.gatherMessagesUserIds(auth.GetActorIdFromContext(ctx), messages.Messages...)
		users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: maps.Keys(userIds)})
		if err != nil {
			uc.log.Error("can't get users, %s", err.Error())

			return
		}
		messagesReply.Users = users.Users
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		eventIds := uc.gatherMessagesEventIds(messages.Messages...)
		events, err := uc.events.GetEvents(ctx, &events_v1.GetEventsRequest{EventsIds: maps.Keys(eventIds)})
		if err != nil {
			uc.log.Error("can't get events, %s", err.Error())

			return
		}
		messagesReply.Events = events.Events
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		contactIds := uc.gatherMessagesContactIds(messages.Messages...)
		contacts, err := uc.contacts.GetContacts(ctx, &contacts_v1.GetContactsRequest{Ids: maps.Keys(contactIds)})
		if err != nil {
			uc.log.Error("can't get contacts, %s", err.Error())

			return
		}
		messagesReply.Contacts = contacts.Contacts
	}()

	wg.Wait()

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

	userIds := uc.gatherMessagesUserIds(auth.GetActorIdFromContext(ctx), message.Message)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: maps.Keys(userIds)})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

		return messagesReply, nil
	}
	messagesReply.Users = users.Users

	return messagesReply, nil
}

func (uc *BffChatsUseCase) ListDirectChatAttachments(ctx context.Context, req *v1.DirectChatListAttachmentsRequest) (*v1.ListAttachmentsReply, error) {
	actorId := auth.GetActorIdFromContext(ctx)
	directChat, err := uc.chats.GetDirectChatMembership(ctx, &chats_v1.DirectChatMembershipRequest{ActorId: actorId, UserId: req.UserId})
	if err != nil {
		return nil, err
	}

	if directChat.Membership == nil || directChat.Membership.ChatId == 0 {
		return nil, v1.ErrorInternal("can't get direct chat")
	}

	attachments, err := uc.ListAttachments(ctx, &chats_v1.ListAttachmentsRequest{
		ActorId:  actorId,
		ChatId:   directChat.Membership.ChatId,
		Types:    req.Types,
		Paginate: req.Paginate,
	})
	if err != nil {
		return nil, err
	}

	chatReply := &v1.ListAttachmentsReply{
		Attachments: attachments.Attachments,
		Members:     attachments.Members,
		Paginate:    attachments.Paginate,
	}

	userIds := uc.gatherUserIds(
		actorId,
		nil,
		attachments.Attachments,
		attachments.Members,
		nil,
		nil,
	)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

		return chatReply, nil
	}
	chatReply.Users = users.Users

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListDirectChatLinks(ctx context.Context, req *v1.DirectChatListLinksRequest) (*v1.ListChatLinksReply, error) {
	actorId := auth.GetActorIdFromContext(ctx)
	directChat, err := uc.chats.GetDirectChatMembership(ctx, &chats_v1.DirectChatMembershipRequest{ActorId: actorId, UserId: req.UserId})
	if err != nil {
		return nil, err
	}

	if directChat.Membership == nil || directChat.Membership.ChatId == 0 {
		return nil, v1.ErrorInternal("can't get direct chat")
	}

	links, err := uc.ListChatLinks(ctx, &chats_v1.ChatListRequest{
		ActorId:  actorId,
		ChatId:   directChat.Membership.ChatId,
		Paginate: req.Paginate,
	})
	if err != nil {
		return nil, err
	}

	chatReply := &v1.ListChatLinksReply{
		Links:    links.Links,
		Paginate: links.Paginate,
	}

	userIds := uc.gatherUserIds(
		actorId,
		nil,
		nil,
		nil,
		links.Links,
		nil,
	)
	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		uc.log.Error("can't get users, %s", err.Error())

		return chatReply, nil
	}
	chatReply.Users = users.Users

	return chatReply, nil
}

func (uc *BffChatsUseCase) ListChatLocations(ctx context.Context, req *chats_v1.ChatListRequest) (*chats_v1.ListChatLocationsReply, error) {
	return uc.chats.ListChatLocations(ctx, req)
}

func (uc *BffChatsUseCase) DeleteMessage(ctx context.Context, req *chats_v1.MessageRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.DeleteMessage(ctx, req)
}

func (uc *BffChatsUseCase) JoinChat(ctx context.Context, req *chats_v1.ChatRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.JoinChat(ctx, req)
}

func (uc *BffChatsUseCase) KickMember(ctx context.Context, req *chats_v1.ChatMemberRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.KickMember(ctx, req)
}

func (uc *BffChatsUseCase) ChangeMemberRole(ctx context.Context, req *chats_v1.ChangeMemberRoleRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.ChangeMemberRole(ctx, req)
}

func (uc *BffChatsUseCase) ChangeMemberAutosave(ctx context.Context, req *chats_v1.ChangeMemberAutosaveRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.ChangeMemberAutosave(ctx, req)
}

func (uc *BffChatsUseCase) InviteMembers(ctx context.Context, req *chats_v1.InviteMembersRequest) (*chats_v1.InviteMembersReply, error) {
	return uc.chats.InviteMembers(ctx, req)
}

func (uc *BffChatsUseCase) DeleteAttachment(ctx context.Context, req *chats_v1.DeleteAttachmentRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.DeleteAttachment(ctx, req)
}

func (uc *BffChatsUseCase) ClearChat(ctx context.Context, req *chats_v1.ClearChatRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.ClearChat(ctx, req)
}

func (uc *BffChatsUseCase) DeleteChat(ctx context.Context, req *chats_v1.DeleteChatRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.DeleteChat(ctx, req)
}

func (uc *BffChatsUseCase) DoActionOnChat(ctx context.Context, req *chats_v1.ChatActionRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.DoActionOnChat(ctx, req)
}

func (uc *BffChatsUseCase) UpdateGroupChat(ctx context.Context, req *chats_v1.UpdateGroupChatRequest) (*utils_v1.EmptyReply, error) {
	return uc.chats.UpdateGroupChat(ctx, req)
}
