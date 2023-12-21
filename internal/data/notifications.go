package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	notifications_v1 "gitlab.calendaria.team/services/notifications/api/notifications/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/dialer"
)

type NotificationsRemote struct {
	dialer *dialer.Dialer
	conf   *conf.Bootstrap
}

func NewNotificationsRemote(dialer *dialer.Dialer, conf *conf.Bootstrap) (*NotificationsRemote, error) {
	return &NotificationsRemote{
		dialer: dialer,
		conf:   conf,
	}, nil
}

func (r *NotificationsRemote) GetNotificationClient(ctx context.Context) (notifications_v1.NotificationsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, notifications_v1.NewNotificationsClient).
		SetEndpoint(r.conf.Discovery.Notifications).
		SetTimeout(r.conf.Discovery.NotificationsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *NotificationsRemote) GetSenderClient(ctx context.Context) (notifications_v1.SenderClient, error) {
	return dialer.NewDialerBuilder(r.dialer, notifications_v1.NewSenderClient).
		SetEndpoint(r.conf.Discovery.Notifications).
		SetTimeout(r.conf.Discovery.NotificationsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *NotificationsRemote) ListNotifications(
	ctx context.Context,
	req *notifications_v1.ListNotificationsRequest,
) (*notifications_v1.ListNotificationsReply, error) {
	notificationsClient, err := r.GetNotificationClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to notifications: %v", err)
	}
	defer r.dialer.Close()

	replyNotifications, err := notificationsClient.ListNotifications(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyNotifications, nil
}

func (r *NotificationsRemote) GetNotificationsCounters(
	ctx context.Context,
	req *utils_v1.EmptyRequest,
) (*notifications_v1.NotificationCountersReply, error) {
	notificationsClient, err := r.GetNotificationClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to notifications: %v", err)
	}
	defer r.dialer.Close()

	replyNotifications, err := notificationsClient.GetNotificationsCounters(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyNotifications, nil
}

func (r *NotificationsRemote) DoActionOnNotification(
	ctx context.Context,
	req *notifications_v1.DoActionOnNotificationRequest,
) (*utils_v1.EmptyReply, error) {
	notificationsClient, err := r.GetNotificationClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to notifications: %v", err)
	}
	defer r.dialer.Close()

	replyNotifications, err := notificationsClient.DoActionOnNotification(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyNotifications, nil
}

func (r *NotificationsRemote) CreateFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	senderClient, err := r.GetSenderClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to notifications: %v", err)
	}
	defer r.dialer.Close()

	replyNotifications, err := senderClient.CreateFcmDevice(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyNotifications, nil
}

func (r *NotificationsRemote) DeleteFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	senderClient, err := r.GetSenderClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to notifications: %v", err)
	}
	defer r.dialer.Close()

	replyNotifications, err := senderClient.DeleteFcmDevice(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyNotifications, nil
}
