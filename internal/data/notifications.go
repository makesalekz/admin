package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	notifications_v1 "gitlab.calendaria.team/services/notifications/api/notifications/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/config"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

type NotificationsRemote struct {
	dialer *dialer.Dialer
}

func NewNotificationsRemote(
	conf *conf.Bootstrap,
	c *config.Config,
	jwt *jwtp.JwtProcessor,
) (*NotificationsRemote, error) {
	dialer, err := dialer.NewServiceDialer(c, jwt, "notifications", conf.Discovery.Notifications)
	if err != nil {
		return nil, err
	}

	return &NotificationsRemote{
		dialer: dialer,
	}, nil
}

func (r *NotificationsRemote) getNotificationClient(ctx context.Context) (notifications_v1.NotificationsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to notifications: %s", err.Error())
	}

	return notifications_v1.NewNotificationsClient(conn), nil
}

func (r *NotificationsRemote) getSenderClient(ctx context.Context) (notifications_v1.SenderClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to notifications: %s", err.Error())
	}

	return notifications_v1.NewSenderClient(conn), nil
}

func (r *NotificationsRemote) ListNotifications(
	ctx context.Context,
	req *notifications_v1.ListNotificationsRequest,
) (*notifications_v1.ListNotificationsReply, error) {
	notificationsClient, err := r.getNotificationClient(ctx)
	if err != nil {
		return nil, err
	}

	replyNotifications, err := notificationsClient.ListNotifications(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyNotifications, nil
}

func (r *NotificationsRemote) GetNotificationsCounters(
	ctx context.Context,
	req *utils_v1.ActorRequest,
) (*notifications_v1.NotificationCountersReply, error) {
	notificationsClient, err := r.getNotificationClient(ctx)
	if err != nil {
		return nil, err
	}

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
	notificationsClient, err := r.getNotificationClient(ctx)
	if err != nil {
		return nil, err
	}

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
	senderClient, err := r.getSenderClient(ctx)
	if err != nil {
		return nil, err
	}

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
	senderClient, err := r.getSenderClient(ctx)
	if err != nil {
		return nil, err
	}

	replyNotifications, err := senderClient.DeleteFcmDevice(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyNotifications, nil
}
