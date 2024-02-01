package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v1/config"
	jwtp "gitlab.calendaria.team/services/utils/v1/jwt"
	"gitlab.calendaria.team/services/utils/v2/dialer"
)

type EventsRemote struct {
	dialer *dialer.Dialer
}

func NewEventsRemote(
	conf *conf.Bootstrap,
	c *config.Config,
	jwt *jwtp.JwtProcessor,
) (*EventsRemote, error) {
	dialer, err := dialer.NewServiceDialer(c, jwt, "events", conf.Discovery.Events)
	if err != nil {
		return nil, err
	}

	return &EventsRemote{
		dialer: dialer,
	}, nil
}

func (r *EventsRemote) getAttachmentsClient(ctx context.Context) (events_v1.AttachmentsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %s", err.Error())
	}

	return events_v1.NewAttachmentsClient(conn), nil
}

func (r *EventsRemote) getEventsClient(ctx context.Context) (events_v1.EventsClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %s", err.Error())
	}

	return events_v1.NewEventsClient(conn), nil
}

func (r *EventsRemote) getLinksClient(ctx context.Context) (events_v1.LinksClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %s", err.Error())
	}

	return events_v1.NewLinksClient(conn), nil
}

func (r *EventsRemote) getMembersClient(ctx context.Context) (events_v1.MembersClient, error) {
	conn, err := r.dialer.Connect(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %s", err.Error())
	}

	return events_v1.NewMembersClient(conn), nil
}

func (r *EventsRemote) CreateEvent(ctx context.Context, req *events_v1.CreateEventRequest) (*events_v1.EventReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.CreateEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) UpdateEvent(ctx context.Context, req *events_v1.UpdateEventRequest) (*events_v1.EventReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.UpdateEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteEvent(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.DeleteEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteEventCover(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.DeleteEventCover(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) GetEvent(ctx context.Context, req *events_v1.EventRequest) (*events_v1.EventReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.GetEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) ListEvents(ctx context.Context, req *events_v1.ListEventsRequest) (*events_v1.ListEventsReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) CommonEvents(ctx context.Context, req *events_v1.CommonEventsRequest) (*events_v1.ListEventsReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.CommonEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) GetEvents(ctx context.Context, req *events_v1.GetEventsRequest) (*events_v1.GetEventsReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.GetEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) CreateAttachments(ctx context.Context, req *events_v1.CreateAttachmentsRequest) (*events_v1.AttachmentsReply, error) {
	client, err := r.getAttachmentsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.CreateAttachments(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteAttachment(ctx context.Context, req *events_v1.DeleteAttachmentRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getAttachmentsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.DeleteAttachment(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}
func (r *EventsRemote) ListAttachments(ctx context.Context, req *events_v1.ListAttachmentsRequest) (*events_v1.ListAttachmentsReply, error) {
	client, err := r.getAttachmentsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListAttachments(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) CreateLinks(ctx context.Context, req *events_v1.CreateLinksRequest) (*events_v1.CreateLinksReply, error) {
	client, err := r.getLinksClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.CreateLinks(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteLinks(ctx context.Context, req *events_v1.DeleteLinksRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getLinksClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.DeleteLinks(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) ListLinks(ctx context.Context, req *events_v1.ListLinksRequest) (*events_v1.ListLinksReply, error) {
	client, err := r.getLinksClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListLinks(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) DeleteEventLocation(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getEventsClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.DeleteEventLocation(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) InviteMembers(ctx context.Context, req *events_v1.InviteMembersRequest) (*events_v1.InviteMembersReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.InviteMembers(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) UpdateMemberStatus(ctx context.Context, req *events_v1.UpdateMemberStatusRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.UpdateMemberStatus(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) UpdateMemberRemind(ctx context.Context, req *events_v1.UpdateMemberRemindRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.UpdateMemberRemind(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) UpdateMemberRole(ctx context.Context, req *events_v1.UpdateMemberRoleRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.UpdateMemberRole(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) KickMember(ctx context.Context, req *events_v1.KickMemberRequest) (*utils_v1.EmptyReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.KickMember(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) GetMember(ctx context.Context, req *events_v1.GetMemberRequest) (*events_v1.GetMemberReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.GetMember(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) ListMembers(ctx context.Context, req *events_v1.ListMembersRequest) (*events_v1.ListMembersReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.ListMembers(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (r *EventsRemote) GetMemberHistory(ctx context.Context, req *events_v1.GetMemberHistoryRequest) (*events_v1.GetMemberHistoryReply, error) {
	client, err := r.getMembersClient(ctx)
	if err != nil {
		return nil, err
	}

	reply, err := client.GetMemberHistory(ctx, req)
	if err != nil {
		return nil, err
	}

	return reply, nil
}
