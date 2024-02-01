package biz

import (
	"context"

	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
	"gitlab.calendaria.team/services/bff-cal-mobile/internal/data"
	events_v1 "gitlab.calendaria.team/services/events/api/events/v1"
	iam_v1 "gitlab.calendaria.team/services/iam/api/iam/v1"
	utils_v1 "gitlab.calendaria.team/services/utils/api/utils/v1"
	"gitlab.calendaria.team/services/utils/v2/auth"

	"github.com/go-kratos/kratos/v2/log"
	"golang.org/x/exp/maps"
)

type BffEventsUseCase struct {
	log    *log.Helper
	iam    *data.IamRemote
	events *data.EventsRemote
}

// NewGreeterUsecase new a Greeter usecase.
func NewBffEventsUseCase(
	logger log.Logger,
	iam *data.IamRemote,
	events *data.EventsRemote,
) (*BffEventsUseCase, error) {
	return &BffEventsUseCase{
		log:    log.NewHelper(log.With(logger, "module", "usecase/bff_events")),
		iam:    iam,
		events: events,
	}, nil
}

func (uc *BffEventsUseCase) CreateEvent(ctx context.Context, req *events_v1.CreateEventRequest) (*v1.EventReply, error) {
	ownerReply, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{
		UserId: auth.GetActorIdFromContext(ctx),
	})
	if err != nil {
		return nil, err
	}

	eventReply, err := uc.events.CreateEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	return &v1.EventReply{
		Event: eventReply.Event,
		Owner: ownerReply.User,
	}, nil
}

func (uc *BffEventsUseCase) UpdateEvent(ctx context.Context, req *events_v1.UpdateEventRequest) (*v1.EventReply, error) {
	eventReply, err := uc.events.UpdateEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	ownerReply, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{
		UserId: eventReply.Event.OwnerId,
	})
	if err != nil {
		return nil, err
	}

	return &v1.EventReply{
		Event: eventReply.Event,
		Owner: ownerReply.User,
	}, nil
}

func (uc *BffEventsUseCase) DeleteEvent(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.DeleteEvent(ctx, req)
}

func (uc *BffEventsUseCase) DeleteEventCover(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.DeleteEventCover(ctx, req)
}

func (uc *BffEventsUseCase) GetEvent(ctx context.Context, req *events_v1.EventRequest) (*v1.EventReply, error) {
	eventReply, err := uc.events.GetEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	ownerReply, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{
		UserId: eventReply.Event.OwnerId,
	})
	if err != nil {
		return nil, err
	}

	return &v1.EventReply{
		Event: eventReply.Event,
		Owner: ownerReply.User,
	}, nil
}

func (uc *BffEventsUseCase) eventsJoinUsers(ctx context.Context, eventsReply *events_v1.ListEventsReply) (result *v1.ListEventsReply) {
	result = &v1.ListEventsReply{
		Events:   eventsReply.Events,
		Paginate: eventsReply.Paginate,
	}

	if len(result.Events) == 0 {
		return
	}

	usersIdsMap := make(map[int64]bool)
	for _, event := range result.Events {
		usersIdsMap[event.OwnerId] = true
	}

	usersReply, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{
		Ids: maps.Keys(usersIdsMap),
	})
	if err != nil {
		uc.log.Warnf("can't get users: %s", err.Error())
		return
	}

	result.Users = usersReply.Users
	return
}

func (uc *BffEventsUseCase) ListEvents(ctx context.Context, req *events_v1.ListEventsRequest) (*v1.ListEventsReply, error) {
	eventsReply, err := uc.events.ListEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return uc.eventsJoinUsers(ctx, eventsReply), nil
}

func (uc *BffEventsUseCase) CommonEvents(ctx context.Context, req *events_v1.CommonEventsRequest) (*v1.ListEventsReply, error) {
	eventsReply, err := uc.events.CommonEvents(ctx, req)
	if err != nil {
		return nil, err
	}

	return uc.eventsJoinUsers(ctx, eventsReply), nil
}

func (uc *BffEventsUseCase) membersJoinUsers(ctx context.Context, members []*events_v1.Member) {
	if len(members) == 0 {
		return
	}

	usersIdsMap := make(map[int64]bool)
	for _, member := range members {
		usersIdsMap[member.UserId] = true
	}

	usersReply, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{
		Ids: maps.Keys(usersIdsMap),
	})
	if err != nil {
		uc.log.Warnf("can't get users: %s", err.Error())
		return
	}

	usersMap := make(map[int64]*iam_v1.UserShort)
	for _, user := range usersReply.Users {
		usersMap[user.Id] = user
	}

	for _, member := range members {
		member.User = usersMap[member.UserId]
	}
}

func (uc *BffEventsUseCase) CreateAttachments(ctx context.Context, req *events_v1.CreateAttachmentsRequest) (*events_v1.AttachmentsReply, error) {
	return uc.events.CreateAttachments(ctx, req)
}

func (uc *BffEventsUseCase) DeleteAttachment(ctx context.Context, req *events_v1.DeleteAttachmentRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.DeleteAttachment(ctx, req)
}

func (uc *BffEventsUseCase) ListAttachments(ctx context.Context, req *events_v1.ListAttachmentsRequest) (*events_v1.ListAttachmentsReply, error) {
	reply, err := uc.events.ListAttachments(ctx, req)
	if err != nil {
		return nil, err
	}

	uc.membersJoinUsers(ctx, reply.Members)

	return reply, nil
}

func (uc *BffEventsUseCase) CreateLinks(ctx context.Context, req *events_v1.CreateLinksRequest) (*events_v1.CreateLinksReply, error) {
	return uc.events.CreateLinks(ctx, req)
}

func (uc *BffEventsUseCase) DeleteLinks(ctx context.Context, req *events_v1.DeleteLinksRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.DeleteLinks(ctx, req)
}

func (uc *BffEventsUseCase) ListLinks(ctx context.Context, req *events_v1.ListLinksRequest) (*v1.ListLinksReply, error) {
	linksReply, err := uc.events.ListLinks(ctx, req)

	result := &v1.ListLinksReply{
		Links:    linksReply.Links,
		Paginate: linksReply.Paginate,
	}

	if len(result.Links) == 0 {
		return result, nil
	}

	usersIdsMap := make(map[int64]bool)
	for _, link := range result.Links {
		usersIdsMap[link.OwnerId] = true
	}

	usersReply, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{
		Ids: maps.Keys(usersIdsMap),
	})
	if err == nil {
		result.Users = usersReply.Users
	} else {
		uc.log.Warnf("can't get users: %s", err.Error())
	}

	return result, nil
}

func (uc *BffEventsUseCase) DeleteEventLocation(ctx context.Context, req *events_v1.EventRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.DeleteEventLocation(ctx, req)
}

func (uc *BffEventsUseCase) InviteMembers(ctx context.Context, req *events_v1.InviteMembersRequest) (*events_v1.InviteMembersReply, error) {
	return uc.events.InviteMembers(ctx, req)
}

func (uc *BffEventsUseCase) UpdateMemberStatus(ctx context.Context, req *events_v1.UpdateMemberStatusRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.UpdateMemberStatus(ctx, req)
}

func (uc *BffEventsUseCase) UpdateMemberRemind(ctx context.Context, req *events_v1.UpdateMemberRemindRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.UpdateMemberRemind(ctx, req)
}

func (uc *BffEventsUseCase) UpdateMemberRole(ctx context.Context, req *events_v1.UpdateMemberRoleRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.UpdateMemberRole(ctx, req)
}

func (uc *BffEventsUseCase) KickMember(ctx context.Context, req *events_v1.KickMemberRequest) (*utils_v1.EmptyReply, error) {
	return uc.events.KickMember(ctx, req)
}

func (uc *BffEventsUseCase) GetMember(ctx context.Context, req *events_v1.GetMemberRequest) (*events_v1.GetMemberReply, error) {
	memberReply, err := uc.events.GetMember(ctx, req)
	if err != nil {
		return nil, err
	}

	userReply, err := uc.iam.GetUser(ctx, &iam_v1.GetUserRequest{
		UserId: memberReply.Member.UserId,
	})
	if err != nil {
		return nil, err
	}
	memberReply.Member.User = userReply.User

	return memberReply, nil
}

func (uc *BffEventsUseCase) ListMembers(ctx context.Context, req *events_v1.ListMembersRequest) (*events_v1.ListMembersReply, error) {
	reply, err := uc.events.ListMembers(ctx, req)
	if err != nil {
		return nil, err
	}

	uc.membersJoinUsers(ctx, reply.Members)

	return reply, nil
}

func (uc *BffEventsUseCase) GetMemberHistory(ctx context.Context, req *events_v1.GetMemberHistoryRequest) (*v1.GetMemberHistoryReply, error) {
	historyReply, err := uc.events.GetMemberHistory(ctx, req)
	if err != nil {
		return nil, err
	}

	result := &v1.GetMemberHistoryReply{
		History:  historyReply.History,
		Paginate: historyReply.Paginate,
	}

	if len(result.History) == 0 {
		return result, nil
	}

	usersIdsMap := make(map[int64]bool)
	for _, item := range result.History {
		usersIdsMap[item.UserId] = true
	}

	usersReply, err := uc.iam.GetUsers(ctx, &iam_v1.GetUsersRequest{
		Ids: maps.Keys(usersIdsMap),
	})
	if err == nil {
		result.Users = usersReply.Users
	} else {
		uc.log.Warnf("can't get users: %s", err.Error())
	}

	return result, nil
}
