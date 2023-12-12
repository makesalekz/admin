package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
)

type BffContactsService struct {
	v1.UnimplementedBffContactsServer

	uc *biz.BffContactsUseCase
}

func NewBffContactservice(uc *biz.BffContactsUseCase) *BffContactsService {
	return &BffContactsService{
		uc: uc,
	}
}

func (s *BffContactsService) CreateContacts(context.Context, *contacts_v1.CreateContactsRequest) (*utils_v1.EmptyReply, error) {

}

func (s *BffContactsService) DeleteContact(context.Context, *contacts_v1.DeleteContactRequest) (*utils_v1.EmptyReply, error) {

}

func (s *BffContactsService) GetBlockedUsers(context.Context, *utils_v1.EmptyRequest) (*contacts_v1.BlockedUsersReply, error) {

}

func (s *BffContactsService) GetLabelsByUserId(context.Context, *contacts_v1.GetLabelsByUserIdRequest) (*contacts_v1.GetLabelsByUserIdResponse, error) {

}

func (s *BffContactsService) ListContacts(context.Context, *contacts_v1.ListContactsRequest) (*v1.ListContactsReply, error) {

}

func (s *BffContactsService) UpdateContact(context.Context, *contacts_v1.UpdateContactRequest) (*utils_v1.EmptyReply, error) {

}

func (s *BffContactsService) UpdateRelation(context.Context, *contacts_v1.RelationUserRequest) (*utils_v1.EmptyReply, error) {

}
