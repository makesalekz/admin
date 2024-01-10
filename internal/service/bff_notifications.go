package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	notifications_v1 "gitlab.calendaria.team/services/notifications/api/notifications/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/jwt"
)

type BffNotificationsService struct {
	v1.UnimplementedBffNotificationsServer

	jwt *jwt.JwtProcessor
	uc  *biz.BffNotificationsUseCase
}

func NewBffNotificationsService(
	uc *biz.BffNotificationsUseCase,
	jwt *jwt.JwtProcessor) *BffNotificationsService {
	return &BffNotificationsService{
		uc:  uc,
		jwt: jwt,
	}
}

func (s *BffNotificationsService) ListNotifications(
	ctx context.Context,
	req *notifications_v1.ListNotificationsRequest,
) (*v1.ListNotificationsReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	notifications, err := s.uc.ListNotifications(ctx, req)
	if err != nil {
		return nil, err
	}

	return notifications, nil
}

func (s *BffNotificationsService) GetNotificationsCounters(
	ctx context.Context,
	req *utils_v1.ActorRequest,
) (*notifications_v1.NotificationCountersReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	notifications, err := s.uc.GetNotificationsCounters(ctx, req)
	if err != nil {
		return nil, err
	}

	return notifications, nil
}

func (s *BffNotificationsService) DoActionOnNotification(
	ctx context.Context,
	req *notifications_v1.DoActionOnNotificationRequest,
) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	notifications, err := s.uc.DoActionOnNotification(ctx, req)
	if err != nil {
		return nil, err
	}

	return notifications, nil
}

func (s *BffNotificationsService) CreateFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	sender, err := s.uc.CreateFcmDevice(ctx, req)
	if err != nil {
		return nil, err
	}

	return sender, nil
}

func (s *BffNotificationsService) DeleteFcmDevice(
	ctx context.Context,
	req *notifications_v1.FcmDeviceRequest,
) (*utils_v1.EmptyReply, error) {
	req.ActorId = s.jwt.GetUserIdFromContext(ctx)
	if req.ActorId == 0 {
		return nil, v1.ErrorUnauthorized("invalid token")
	}

	sender, err := s.uc.DeleteFcmDevice(ctx, req)
	if err != nil {
		return nil, err
	}

	return sender, nil
}
