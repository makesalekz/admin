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
	eh *ErrorHelper
}

func NewBffNotificationsService(
	uc *biz.BffNotificationsUseCase,
	eh *ErrorHelper,
) *BffNotificationsService {
	return &BffNotificationsService{
		uc: uc,
		eh: eh,
	}
}

func (s *BffNotificationsService) ListNotifications(
	ctx context.Context,
	req *notifications_v1.ListNotificationsRequest,
) (*v1.ListNotificationsReply, error) {
	notifications, err := s.uc.ListNotifications(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return notifications, nil
}

func (s *BffNotificationsService) GetNotificationsCounters(
	ctx context.Context,
	req *utils_v1.ActorRequest,
) (*notifications_v1.NotificationCountersReply, error) {
	notifications, err := s.uc.GetNotificationsCounters(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return notifications, nil
}

func (s *BffNotificationsService) DoActionOnNotification(
	ctx context.Context,
	req *notifications_v1.DoActionOnNotificationRequest,
) (*utils_v1.EmptyReply, error) {
	notifications, err := s.uc.DoActionOnNotification(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return notifications, nil
}

func (s *BffNotificationsService) CreateFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	sender, err := s.uc.CreateFcmDevice(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return sender, nil
}

func (s *BffNotificationsService) DeleteFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	sender, err := s.uc.DeleteFcmDevice(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return sender, nil
}
