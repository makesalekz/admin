package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	notifications_v1 "gitlab.calendaria.team/services/notifications/api/notifications/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffNotificationsService struct {
	v1.UnimplementedBffNotificationsServer

	uc *biz.BffNotificationsUseCase
}

func NewBffNotificationsService(uc *biz.BffNotificationsUseCase) *BffNotificationsService {
	return &BffNotificationsService{
		uc: uc,
	}
}

func (r *BffNotificationsService) ListNotifications(
	ctx context.Context,
	req *notifications_v1.ListNotificationsRequest,
) (*v1.ListNotificationsReply, error) {
	notifications, err := r.uc.ListNotifications(ctx, req)
	if err != nil {
		return nil, err
	}

	return notifications, nil
}

func (r *BffNotificationsService) GetNotificationsCounters(
	ctx context.Context,
	req *utils_v1.EmptyRequest,
) (*notifications_v1.NotificationCountersReply, error) {
	notifications, err := r.uc.GetNotificationsCounters(ctx, req)
	if err != nil {
		return nil, err
	}

	return notifications, nil
}

func (r *BffNotificationsService) DoActionOnNotification(
	ctx context.Context,
	req *notifications_v1.DoActionOnNotificationRequest,
) (*utils_v1.EmptyReply, error) {
	notifications, err := r.uc.DoActionOnNotification(ctx, req)
	if err != nil {
		return nil, err
	}

	return notifications, nil
}

func (r *BffNotificationsService) CreateFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	sender, err := r.uc.CreateFcmDevice(ctx, req)
	if err != nil {
		return nil, err
	}

	return sender, nil
}

func (r *BffNotificationsService) DeleteFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	sender, err := r.uc.DeleteFcmDevice(ctx, req)
	if err != nil {
		return nil, err
	}

	return sender, nil
}
