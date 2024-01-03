package service

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/biz"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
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

func (s *BffContactsService) ListContacts(ctx context.Context, req *contacts_v1.ListContactsRequest) (*v1.ListContactsReply, error) {
	contacts, err := s.uc.ListContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	return contacts, nil
}

func (s *BffContactsService) CreateContact(ctx context.Context, req *contacts_v1.CreateContactRequest) (*contacts_v1.ContactReply, error) {
	contact, err := s.uc.CreateContact(ctx, req)
	if err != nil {
		return nil, err
	}

	return contact, nil
}

func (s *BffContactsService) CreateContacts(ctx context.Context, req *contacts_v1.CreateContactsRequest) (*utils_v1.EmptyReply, error) {
	contact, err := s.uc.CreateContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	return contact, nil
}

func (s *BffContactsService) DeleteContact(ctx context.Context, req *contacts_v1.DeleteContactRequest) (*utils_v1.EmptyReply, error) {
	contact, err := s.uc.DeleteContact(ctx, req)
	if err != nil {
		return nil, err
	}

	return contact, nil
}

func (s *BffContactsService) GetLabelsByUserId(ctx context.Context, req *contacts_v1.GetLabelsByUserIdRequest) (*contacts_v1.GetLabelsByUserIdResponse, error) {
	contactReply, err := s.uc.GetLabelsByUserId(ctx, req)
	if err != nil {
		return nil, err
	}

	return contactReply, nil
}

func (s *BffContactsService) UpdateContact(ctx context.Context, req *contacts_v1.UpdateContactRequest) (*contacts_v1.ContactReply, error) {
	contactReply, err := s.uc.UpdateContact(ctx, req)
	if err != nil {
		return nil, err
	}

	return contactReply, nil
}

func (s *BffContactsService) GetBlockedUsers(ctx context.Context, req *contacts_v1.UserRequest) (*contacts_v1.UsersReply, error) {
	blockedUsers, err := s.uc.GetBlockedUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	return blockedUsers, nil
}

func (s *BffContactsService) UpdateRelation(ctx context.Context, req *contacts_v1.RelationUserRequest) (*utils_v1.EmptyReply, error) {
	relationReply, err := s.uc.UpdateRelation(ctx, req)
	if err != nil {
		return nil, err
	}

	return relationReply, nil
}
