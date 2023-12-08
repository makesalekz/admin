package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	chats_v1 "gitlab.calendaria.team/services/chats/api/chats/v1"
	"gitlab.calendaria.team/services/utils/v1/dialer"
)

type ChatsRemote struct {
	dialer *dialer.Dialer
	conf   *conf.Bootstrap
}

func NewChatsRemote(d *dialer.Dialer, conf *conf.Bootstrap) (*ChatsRemote, error) {
	return &ChatsRemote{
		dialer: d,
		conf:   conf,
	}, nil
}

func (r *ChatsRemote) GetChatsClient(ctx context.Context) (chats_v1.ChatsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, chats_v1.NewChatsClient).
		SetEndpoint(r.conf.Discovery.Chats).
		SetTimeout(r.conf.Discovery.ChatsTimeout.AsDuration()).
		Conn(ctx)
}

func (r *ChatsRemote) GetMembersClient(ctx context.Context) (chats_v1.MembersClient, error) {
	return dialer.NewDialerBuilder(r.dialer, chats_v1.NewMembersClient).
		SetEndpoint(r.conf.Discovery.Chats).
		SetTimeout(r.conf.Discovery.ChatsTimeout.AsDuration()).
		Conn(ctx)
}

func (r *ChatsRemote) GetDirectChatMembership(ctx context.Context, userId int64) (*chats_v1.MembershipReply, error) {
	membersClient, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to chats: %s", err.Error())
	}

	replyMembers, err := membersClient.GetDirectChatMembership(ctx, &chats_v1.DirectChatMembershipRequest{UserId: userId})
	if err != nil {
		return nil, err
	}

	return replyMembers, nil
}
