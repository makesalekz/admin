package biz

import (
	"context"

	"golang.org/x/exp/maps"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
	notifications_v1 "gitlab.calendaria.team/services/notifications/api/notifications/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffNotificationsUseCase struct {
	notifications *data.NotificationsRemote
	contacts      *data.ContactsRemote
	events        *data.EventsRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffNotificaionsUseCase(
	notifications *data.NotificationsRemote,
	contacts *data.ContactsRemote,
	events *data.EventsRemote,
) (*BffNotificationsUseCase, error) {
	return &BffNotificationsUseCase{
		notifications: notifications,
		contacts:      contacts,
		events:        events,
	}, nil
}

func (uc *BffNotificationsUseCase) getContacts(
	ctx context.Context,
	notifications []*notifications_v1.Notification,
) ([]*contacts_v1.Contact, error) {
	contactsIds := make(map[int64]struct{})
	for _, notification := range notifications {
		if notification == nil {
			continue
		}
		if notification.ContactId == 0 {
			continue
		}

		contactsIds[notification.ContactId] = struct{}{}
	}

	replyContacts, err := uc.contacts.GetContacts(ctx, &contacts_v1.GetContactsRequest{Ids: maps.Keys(contactsIds)})
	if err != nil {
		if contacts_v1.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return replyContacts.GetContacts(), nil
}

func (uc *BffNotificationsUseCase) getEvents(
	ctx context.Context,
	notifications []*notifications_v1.Notification,
) ([]*events_v1.Event, error) {
	eventIds := make(map[int64]struct{})
	for _, notification := range notifications {
		if notification == nil {
			continue
		}
		if notification.EventId == 0 {
			continue
		}

		eventIds[notification.EventId] = struct{}{}
	}

	replyEvents, err := uc.events.GetEvents(ctx, &events_v1.GetEventsRequest{EventsIds: maps.Keys(eventIds)})
	if err != nil {
		if events_v1.IsEventNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return replyEvents.GetEvents(), nil
}

func (uc *BffNotificationsUseCase) ListNotifications(
	ctx context.Context,
	req *notifications_v1.ListNotificationsRequest,
) (*v1.ListNotificationsReply, error) {
	notifications, err := uc.notifications.ListNotifications(ctx, req)
	if err != nil {
		return nil, err
	}

	events, err := uc.getEvents(ctx, notifications.Notifications)
	if err != nil {
		return nil, err
	}

	contacts, err := uc.getContacts(ctx, notifications.Notifications)
	if err != nil {
		return nil, err
	}

	return &v1.ListNotificationsReply{
		Notifications: notifications.Notifications,
		Events:        events,
		Contacts:      contacts,
		Paginate:      notifications.Paginate,
	}, nil
}

func (uc *BffNotificationsUseCase) GetNotificationsCounters(
	ctx context.Context,
	req *utils_v1.EmptyRequest,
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
