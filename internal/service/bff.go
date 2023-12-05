package service

import (
	"github.com/go-kratos/kratos/v2/log"
	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
)

type BffMobileService struct {
	v1.UnimplementedBffMobileServer

	log *log.Helper
	uc  *biz.BffUseCase
}

func NewBffMobileService(logger log.Logger, uc *biz.BffUseCase) *BffMobileService {
	return &BffMobileService{
		log: log.NewHelper(logger),
		uc:  uc,
	}
}
