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
	eh *ErrorHelper
}

func NewBffContactservice(
	uc *biz.BffContactsUseCase,
	eh *ErrorHelper,
) *BffContactsService {
	return &BffContactsService{
		uc: uc,
		eh: eh,
	}
}

func (s *BffContactsService) ListContacts(ctx context.Context, req *contacts_v1.ListContactsRequest) (*v1.ListContactsReply, error) {
	contacts, err := s.uc.ListContacts(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return contacts, nil
}

func (s *BffContactsService) CreateContact(ctx context.Context, req *contacts_v1.CreateContactRequest) (*v1.ContactReply, error) {
	contact, err := s.uc.CreateContact(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return contact, nil
}

func (s *BffContactsService) CreateContacts(ctx context.Context, req *contacts_v1.CreateContactsRequest) (*utils_v1.EmptyReply, error) {
	contact, err := s.uc.CreateContacts(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return contact, nil
}

func (s *BffContactsService) DeleteContact(ctx context.Context, req *contacts_v1.DeleteContactRequest) (*utils_v1.EmptyReply, error) {
	contact, err := s.uc.DeleteContact(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return contact, nil
}

func (s *BffContactsService) GetLabelsByUserId(ctx context.Context, req *contacts_v1.UserIdRequest) (*contacts_v1.GetLabelsByUserIdResponse, error) {
	contactReply, err := s.uc.GetLabelsByUserId(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return contactReply, nil
}

func (s *BffContactsService) UpdateContact(ctx context.Context, req *contacts_v1.UpdateContactRequest) (*contacts_v1.ContactReply, error) {
	contactReply, err := s.uc.UpdateContact(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return contactReply, nil
}

func (s *BffContactsService) GetBlockedUsers(ctx context.Context, req *contacts_v1.UserRequest) (*v1.UsersReply, error) {
	blockedUsers, err := s.uc.GetBlockedUsers(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return blockedUsers, nil
}

func (s *BffContactsService) UpdateRelation(ctx context.Context, req *contacts_v1.RelationUserRequest) (*utils_v1.EmptyReply, error) {
	relationReply, err := s.uc.UpdateRelation(ctx, req)
	if err != nil {
		return nil, s.eh.wrapError(err)
	}

	return relationReply, nil
}
