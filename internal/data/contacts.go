package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/dialer"
)

type ContactsRemote struct {
	dialer *dialer.Dialer
	conf   *conf.Bootstrap
}

func NewContactsRemote(dialer *dialer.Dialer, conf *conf.Bootstrap) (*ContactsRemote, error) {
	return &ContactsRemote{
		dialer: dialer,
		conf:   conf,
	}, nil
}

func (r *ContactsRemote) GetContactsClient(ctx context.Context) (contacts_v1.ContactsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, contacts_v1.NewContactsClient).
		SetEndpoint(r.conf.Discovery.Contacts).
		SetTimeout(r.conf.Discovery.ContactsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *ContactsRemote) GetRelationClient(ctx context.Context) (contacts_v1.RelationsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, contacts_v1.NewRelationsClient).
		SetEndpoint(r.conf.Discovery.Contacts).
		SetTimeout(r.conf.Discovery.ContactsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *ContactsRemote) CreateContact(ctx context.Context, req *contacts_v1.CreateContactRequest) (*contacts_v1.ContactReply, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contactReply, err := contactClient.CreateContact(ctx, req)
	if err != nil {
		return nil, err
	}

	return contactReply, nil
}

func (r *ContactsRemote) GetContact(ctx context.Context, req *contacts_v1.GetContactRequest) (*contacts_v1.ContactReply, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contactReply, err := contactClient.GetContact(ctx, req)
	if err != nil {
		return nil, err
	}

	return contactReply, nil
}

func (r *ContactsRemote) CreateContacts(ctx context.Context, req *contacts_v1.CreateContactsRequest) (*utils_v1.EmptyReply, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contactReply, err := contactClient.CreateContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	return contactReply, nil
}

func (r *ContactsRemote) DeleteContact(ctx context.Context, req *contacts_v1.DeleteContactRequest) (*utils_v1.EmptyReply, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contactReply, err := contactClient.DeleteContact(ctx, req)
	if err != nil {
		return nil, err
	}

	return contactReply, nil
}

func (r *ContactsRemote) ListContacts(ctx context.Context, req *contacts_v1.ListContactsRequest) (*contacts_v1.ListContactsReply, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contactReply, err := contactClient.ListContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	return contactReply, nil
}

func (r *ContactsRemote) UpdateContact(ctx context.Context, req *contacts_v1.UpdateContactRequest) (*contacts_v1.ContactReply, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contactReply, err := contactClient.UpdateContact(ctx, req)
	if err != nil {
		return nil, err
	}

	return contactReply, nil
}

func (r *ContactsRemote) GetLabelsByUserId(ctx context.Context, req *contacts_v1.UserIdRequest) (*contacts_v1.GetLabelsByUserIdResponse, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	labels, err := contactClient.GetLabelsByUserId(ctx, req)
	if err != nil {
		return nil, err
	}

	return labels, nil
}

func (r *ContactsRemote) GetContacts(ctx context.Context, req *contacts_v1.GetContactsRequest) (*contacts_v1.GetContactsReply, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contacts, err := contactClient.GetContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	return contacts, nil
}

func (r *ContactsRemote) UpdateRelation(ctx context.Context, req *contacts_v1.RelationUserRequest) (*utils_v1.EmptyReply, error) {
	relationsClient, err := r.GetRelationClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	relationReply, err := relationsClient.UpdateRelation(ctx, req)
	if err != nil {
		return nil, err
	}

	return relationReply, nil
}

func (r *ContactsRemote) GetBlockedUsers(ctx context.Context, req *contacts_v1.UserRequest) (*contacts_v1.UsersReply, error) {
	relationsClient, err := r.GetRelationClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	relationReply, err := relationsClient.GetBlockedUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	return relationReply, nil
}

func (r *ContactsRemote) GetRelations(ctx context.Context, req *contacts_v1.GetRelationsRequest) (*contacts_v1.UserRelationsReply, error) {
	relationsClient, err := r.GetRelationClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	relations, err := relationsClient.GetRelations(ctx, req)
	if err != nil {
		return nil, err
	}

	return relations, nil
}

func (r *ContactsRemote) GetContactsByUserId(ctx context.Context, req *contacts_v1.UserIdRequest) (*contacts_v1.GetContactsReply, error) {
	client, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contacts, err := client.GetContactsByUserId(ctx, req)
	if err != nil {
		return nil, err
	}

	return contacts, nil
}

func (r *ContactsRemote) GetContactsByUserIds(ctx context.Context, req *contacts_v1.UserIdsRequest) (*contacts_v1.GetContactsReply, error) {
	client, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	contacts, err := client.GetContactsByUserIds(ctx, req)
	if err != nil {
		return nil, err
	}

	return contacts, nil
}
