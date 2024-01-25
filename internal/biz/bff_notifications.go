package biz

import (
	"context"

	"golang.org/x/exp/maps"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	notifications_v1 "gitlab.calendaria.team/services/notifications/api/notifications/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffNotificationsUseCase struct {
	notifications *data.NotificationsRemote
	contacts      *data.ContactsRemote
	events        *data.EventsRemote
	iam           *data.IamRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffNotificaionsUseCase(
	notifications *data.NotificationsRemote,
	contacts *data.ContactsRemote,
	events *data.EventsRemote,
	iam *data.IamRemote,
) (*BffNotificationsUseCase, error) {
	return &BffNotificationsUseCase{
		notifications: notifications,
		contacts:      contacts,
		events:        events,
		iam:           iam,
	}, nil
}

func (uc *BffNotificationsUseCase) gatherUserIds(
	events []*events_v1.Event,
	contacts []*contacts_v1.Contact,
) []int64 {
	userIds := make(map[int64]struct{})

	for _, event := range events {
		if event != nil {
			userIds[event.OwnerId] = struct{}{}
		}
	}

	for _, contact := range contacts {
		if contact == nil || contact.UserId == nil || *contact.UserId != 0 {
			continue
		}

		userIds[*contact.UserId] = struct{}{}
	}

	return maps.Keys(userIds)
}

func (uc *BffNotificationsUseCase) ListNotifications(
	ctx context.Context,
	req *notifications_v1.ListNotificationsRequest,
) (*v1.ListNotificationsReply, error) {
	notifications, err := uc.notifications.ListNotifications(ctx, req)
	if err != nil {
		return nil, err
	}

	eventIds := make(map[int64]struct{})
	contactsIds := make(map[int64]struct{})
	for _, notification := range notifications.Notifications {
		if notification == nil {
			continue
		}

		if notification.ContactId != 0 {
			contactsIds[notification.ContactId] = struct{}{}
		}

		if notification.EventId != 0 {
			eventIds[notification.EventId] = struct{}{}
		}
	}

	replyEvents, err := uc.events.GetEvents(ctx, &events_v1.GetEventsRequest{EventsIds: maps.Keys(eventIds)})
	if err != nil {
		return nil, err
	}

	replyContacts, err := uc.contacts.GetContacts(ctx, &contacts_v1.GetContactsRequest{Ids: maps.Keys(contactsIds)})
	if err != nil {
		return nil, err
	}

	userIds := uc.gatherUserIds(replyEvents.Events, replyContacts.Contacts)
	replyUsers, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: userIds})
	if err != nil {
		return nil, err
	}

	return &v1.ListNotificationsReply{
		Notifications: notifications.Notifications,
		Events:        replyEvents.Events,
		Contacts:      replyContacts.Contacts,
		Users:         replyUsers.Users,
		Paginate:      notifications.Paginate,
	}, nil
}

func (uc *BffNotificationsUseCase) GetNotificationsCounters(
	ctx context.Context,
	req *utils_v1.ActorRequest,
) (*notifications_v1.NotificationCountersReply, error) {
	return uc.notifications.GetNotificationsCounters(ctx, req)
}

func (uc *BffNotificationsUseCase) DoActionOnNotification(
	ctx context.Context,
	req *notifications_v1.DoActionOnNotificationRequest,
) (*utils_v1.EmptyReply, error) {
	return uc.notifications.DoActionOnNotification(ctx, req)
}

func (uc *BffNotificationsUseCase) CreateFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	return uc.notifications.CreateFcmDevice(ctx, req)
}

func (uc *BffNotificationsUseCase) DeleteFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	return uc.notifications.DeleteFcmDevice(ctx, req)
}
