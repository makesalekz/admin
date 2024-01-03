package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/dialer"
)

type EventsRemote struct {
	dialer *dialer.Dialer
	conf   *conf.Bootstrap
}

func NewEventsRemote(dialer *dialer.Dialer, conf *conf.Bootstrap) (*EventsRemote, error) {
	return &EventsRemote{
		dialer: dialer,
		conf:   conf,
	}, nil
}

func (r *EventsRemote) GetAttachmentsClient(ctx context.Context) (events_v1.AttachmentsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, events_v1.NewAttachmentsClient).
		SetEndpoint(r.conf.Discovery.Events).
		SetTimeout(r.conf.Discovery.EventsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *EventsRemote) GetEventsClient(ctx context.Context) (events_v1.EventsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, events_v1.NewEventsClient).
		SetEndpoint(r.conf.Discovery.Events).
		SetTimeout(r.conf.Discovery.EventsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *EventsRemote) GetLinksClient(ctx context.Context) (events_v1.LinksClient, error) {
	return dialer.NewDialerBuilder(r.dialer, events_v1.NewLinksClient).
		SetEndpoint(r.conf.Discovery.Events).
		SetTimeout(r.conf.Discovery.EventsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *EventsRemote) GetMembersClient(ctx context.Context) (events_v1.MembersClient, error) {
	return dialer.NewDialerBuilder(r.dialer, events_v1.NewMembersClient).
		SetEndpoint(r.conf.Discovery.Events).
		SetTimeout(r.conf.Discovery.EventsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *EventsRemote) CreateEvent(ctx context.Context, req *events_v1.CreateEventsRequest) (*events_v1.EventReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.CreateEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) UpdateEvent(ctx context.Context, req *events_v1.UpdateEventsRequest) (*events_v1.EventReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.UpdateEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteEvent(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.DeleteEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteEventCover(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.DeleteEventCover(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) GetEvent(ctx context.Context, req *events_v1.EventRequest) (*events_v1.EventReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.GetEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) ListEvents(ctx context.Context, req *events_v1.ListEventsRequest) (*events_v1.ListEventsReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.ListEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) CommonEvents(ctx context.Context, req *events_v1.CommonEventsRequest) (*events_v1.ListEventsReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.CommonEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) GetEvents(ctx context.Context, req *events_v1.GetEventsRequest) (*events_v1.GetEventsReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.GetEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) CreateAttachments(ctx context.Context, req *events_v1.CreateAttachmentsRequest) (*events_v1.AttachmentsReply, error) {
	client, err := r.GetAttachmentsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.CreateAttachments(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteAttachment(ctx context.Context, req *events_v1.DeleteAttachmentRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetAttachmentsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.DeleteAttachment(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}
func (r *EventsRemote) ListAttachments(ctx context.Context, req *events_v1.ListAttachmentsRequest) (*events_v1.ListAttachmentsReply, error) {
	client, err := r.GetAttachmentsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.ListAttachments(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) CreateLinks(ctx context.Context, req *events_v1.CreateLinksRequest) (*events_v1.CreateLinksReply, error) {
	client, err := r.GetLinksClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.CreateLinks(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteLinks(ctx context.Context, req *events_v1.DeleteLinksRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetLinksClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.DeleteLinks(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) ListLinks(ctx context.Context, req *events_v1.ListLinksRequest) (*events_v1.ListLinksReply, error) {
	client, err := r.GetLinksClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.ListLinks(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteEventLocation(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.DeleteEventLocation(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) InviteMembers(ctx context.Context, req *events_v1.InviteMembersRequest) (*events_v1.InviteMembersReply, error) {
	client, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.InviteMembers(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) UpdateMemberStatus(ctx context.Context, req *events_v1.UpdateMemberStatusRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.UpdateMemberStatus(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) UpdateMemberRemind(ctx context.Context, req *events_v1.UpdateMemberRemindRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.UpdateMemberRemind(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) UpdateMemberRole(ctx context.Context, req *events_v1.UpdateMemberRoleRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.UpdateMemberRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) KickMember(ctx context.Context, req *events_v1.KickMemberRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.KickMember(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) GetMember(ctx context.Context, req *events_v1.GetMemberRequest) (*events_v1.GetMemberReply, error) {
	client, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.GetMember(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) ListMembers(ctx context.Context, req *events_v1.ListMembersRequest) (*events_v1.ListMembersReply, error) {
	client, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.ListMembers(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) GetMemberHistory(ctx context.Context, req *events_v1.GetMemberHistoryRequest) (*events_v1.GetMemberHistoryReply, error) {
	client, err := r.GetMembersClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	reply, err := client.GetMemberHistory(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}
