package biz

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
)

type ContactItem struct {
	Contact *contacts_v1.Contact
	User    *iam_v1.UserShort
}

type ContactsList struct {
	Contacts []*ContactItem
	Paginate *contacts_v1.PaginateReply
}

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

func (uc *BffContactsUseCase) createContactItems(ctx context.Context, contacts []*contacts_v1.Contact) ([]*ContactItem, error) {
	contactItems := make([]*ContactItem, len(contacts))
	usersIds := make([]int64, 0, len(contacts))
	for i, contact := range contacts {
		if contact.UserId != nil {
			usersIds = append(usersIds, *contact.UserId)
		}
		contactItems[i] = &ContactItem{Contact: contact}
	}

	if len(usersIds) == 0 {
		return contactItems, nil
	}

	replyUsers, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{Ids: usersIds})
	if err != nil {
		return nil, v1.ErrorServiceFailed("usersClient.GetUsers: %s", err.Error())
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

func (uc *BffContactsUseCase) ListContacts(ctx context.Context, req *contacts_v1.ListContactsRequest) (*ContactsList, error) {
	contacts, err := uc.contacts.ListContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	contactItems, err := uc.createContactItems(ctx, contacts.Contacts)
	if err != nil {
		return nil, err
	}

	return &ContactsList{
		Contacts: contactItems,
		Paginate: contacts.Paginate,
	}, nil
}

func (uc *BffContactsUseCase) CreateContacts(ctx context.Context, req *contacts_v1.CreateContactsRequest) (*contacts_v1.EmptyReply, error) {
	return uc.contacts.CreateContacts(ctx, req)
}

func (uc *BffContactsUseCase) DeleteContact(ctx context.Context, req *contacts_v1.DeleteContactRequest) (*contacts_v1.EmptyReply, error) {
	return uc.contacts.DeleteContact(ctx, req)
}

func (uc *BffContactsUseCase) GetBlockedUsers(ctx context.Context, req *contacts_v1.EmptyRequest) (*contacts_v1.BlockedUsersReply, error) {
	return uc.contacts.GetBlockedUsers(ctx, req)
}

func (uc *BffContactsUseCase) GetLabelsByUserId(ctx context.Context, req *contacts_v1.GetLabelsByUserIdRequest) (*contacts_v1.GetLabelsByUserIdResponse, error) {
	return uc.contacts.GetLabelsByUserId(ctx, req)
}

func (uc *BffContactsUseCase) UpdateContact(ctx context.Context, req *contacts_v1.UpdateContactRequest) (*contacts_v1.EmptyReply, error) {
	return uc.contacts.UpdateContact(ctx, req)
}

func (uc *BffContactsUseCase) UpdateRelation(ctx context.Context, req *contacts_v1.RelationUserRequest) (*contacts_v1.EmptyReply, error) {
	return uc.contacts.UpdateRelation(ctx, req)
}
