package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	contacts_v1 "gitlab.calendaria.team/services/contacts/api/contacts/v1"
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
		Conn(ctx)
}

func (r *ContactsRemote) GetRelationClient(ctx context.Context) (contacts_v1.RelationsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, contacts_v1.NewRelationsClient).
		SetEndpoint(r.conf.Discovery.Contacts).
		SetTimeout(r.conf.Discovery.ContactsTimeout.AsDuration()).
		Conn(ctx)
}

func (r *ContactsRemote) GetLabelsByUserId(ctx context.Context, userId int64) (*contacts_v1.GetLabelsByUserIdResponse, error) {
	contactClient, err := r.GetContactsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	labels, err := contactClient.GetLabelsByUserId(ctx, &contacts_v1.GetLabelsByUserIdRequest{UserId: userId})
	if err != nil {
		return nil, err
	}

	return labels, nil
}

func (r *ContactsRemote) GetRelations(ctx context.Context, userIds []int64) (*contacts_v1.UserRelationsReply, error) {
	relationsClient, err := r.GetRelationClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to contacts: %s", err.Error())
	}

	relations, err := relationsClient.GetRelations(ctx, &contacts_v1.GetRelationsRequest{UserIds: userIds})
	if err != nil {
		return nil, err
	}

	return relations, nil
}

func FromContactsToV1(relation *contacts_v1.Relation) *v1.Relation {
	if relation == nil {
		return nil
	}

	return &v1.Relation{
		IsBlocked: relation.IsBlocked,
		IsMuted:   relation.IsMuted,
	}
}
