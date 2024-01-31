package biz

import "context"

var ActorKey struct{}

func NewActorContext(ctx context.Context, actorId int64) context.Context {
	return context.WithValue(ctx, ActorKey, actorId)
}

func GetActorId(ctx context.Context) int64 {
	actorId, ok := ctx.Value(ActorKey).(int64)
	if !ok {
		return 0
	}

	return actorId
}
