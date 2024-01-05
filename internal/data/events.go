package data

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/conf"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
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

func (r *EventsRemote) GetEventsClient(ctx context.Context) (events_v1.EventsClient, error) {
	return dialer.NewDialerBuilder(r.dialer, events_v1.NewEventsClient).
		SetEndpoint(r.conf.Discovery.Events).
		SetTimeout(r.conf.Discovery.EventsTimeout.AsDuration()).
		Conn(ctx, nil)
}

func (r *EventsRemote) GetEvents(ctx context.Context, req *events_v1.GetEventsRequest) (*events_v1.GetEventsReply, error) {
	eventClient, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	replyEvents, err := eventClient.GetEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyEvents, nil
}

func (r *EventsRemote) GetEvent(ctx context.Context, req *events_v1.EventRequest) (*events_v1.EventReply, error) {
	eventClient, err := r.GetEventsClient(ctx)
	if err != nil {
		return nil, v1.ErrorGrpcConnection("can't connect to events: %v", err)
	}

	replyEvents, err := eventClient.GetEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return replyEvents, nil
}
