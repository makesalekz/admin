package biz

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v2/auth"
)

type BffContactsUseCase struct {
	iam      *data.IamRemote
	contacts *data.ContactsRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffContactsUseCase(
	iam *data.IamRemote,
	contacts *data.ContactsRemote,
) (*BffContactsUseCase, error) {
	return &BffContactsUseCase{
		iam:      iam,
		contacts: contacts,
	}, nil
}

func (uc *BffContactsUseCase) createContactItems(ctx context.Context, contacts []*contacts_v1.Contact) ([]*v1.ContactReply, error) {
	contactItems := make([]*v1.ContactReply, len(contacts))
	usersIds := make([]int64, 0, len(contacts))
	for i, contact := range contacts {
		if contact.UserId != nil {
			usersIds = append(usersIds, *contact.UserId)
		}
		contactItems[i] = &v1.ContactReply{Contact: contact}
	}

	if len(usersIds) == 0 {
		return contactItems, nil
	}

	replyUsers, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: usersIds})
	if err != nil {
		return nil, v1.ErrorServiceFailed("iam (get users): %s", err.Error())
	}

	users := make(map[int64]*iam_v1.UserShort, len(replyUsers.Users))
	for _, user := range replyUsers.Users {
		users[user.Id] = user
	}

	for _, contactItem := range contactItems {
		if contactItem.Contact.UserId != nil {
			if user, ok := users[*contactItem.Contact.UserId]; ok {
				contactItem.User = user
			}
		}
	}

	return contactItems, nil
}

func (uc *BffContactsUseCase) ListContacts(ctx context.Context, req *contacts_v1.ListContactsRequest) (*v1.ListContactsReply, error) {
	contacts, err := uc.contacts.ListContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	contactItems, err := uc.createContactItems(ctx, contacts.Contacts)
	if err != nil {
		return nil, err
	}

	return &v1.ListContactsReply{
		Contacts: contactItems,
		Paginate: contacts.Paginate,
	}, nil
}

func (uc *BffContactsUseCase) CreateContact(ctx context.Context, req *contacts_v1.CreateContactRequest) (*v1.ContactReply, error) {
	contact, err := uc.contacts.CreateContact(ctx, req)
	if err != nil {
		return nil, err
	}
	replyContact := &v1.ContactReply{
		Contact: contact.Contact,
	}

	if contact.Contact.UserId != nil && *contact.Contact.UserId != 0 {
		userReply, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{UserId: *contact.Contact.UserId})
		if err != nil {
			return replyContact, nil
		}

		replyContact.User = userReply.User
	}

	return replyContact, nil
}

func (uc *BffContactsUseCase) GetBlockedUsers(ctx context.Context, req *contacts_v1.UserRequest) (*v1.UsersReply, error) {
	req.UserId = auth.GetActorIdFromContext(ctx)

	reply, err := uc.contacts.GetBlockedUsers(ctx, req)
	if err != nil {
		return nil, err
	}
	replyUsers := &v1.UsersReply{
		UserIds: reply.UserIds,
	}

	users, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: reply.UserIds})
	if err != nil {
		return nil, err
	}
	replyUsers.Users = users.Users

	return replyUsers, nil
}

func (uc *BffContactsUseCase) CreateContacts(ctx context.Context, req *contacts_v1.CreateContactsRequest) (*utils_v1.EmptyReply, error) {
	return uc.contacts.CreateContacts(ctx, req)
}

func (uc *BffContactsUseCase) DeleteContact(ctx context.Context, req *contacts_v1.DeleteContactRequest) (*utils_v1.EmptyReply, error) {
	return uc.contacts.DeleteContact(ctx, req)
}

func (uc *BffContactsUseCase) GetLabelsByUserId(ctx context.Context, req *contacts_v1.UserIdRequest) (*contacts_v1.GetLabelsByUserIdResponse, error) {
	return uc.contacts.GetLabelsByUserId(ctx, req)
}

func (uc *BffContactsUseCase) UpdateContact(ctx context.Context, req *contacts_v1.UpdateContactRequest) (*contacts_v1.ContactReply, error) {
	return uc.contacts.UpdateContact(ctx, req)
}

func (uc *BffContactsUseCase) UpdateRelation(ctx context.Context, req *contacts_v1.RelationUserRequest) (*utils_v1.EmptyReply, error) {
	return uc.contacts.UpdateRelation(ctx, req)
}
