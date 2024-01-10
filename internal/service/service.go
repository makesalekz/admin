package service

import "github.com/google/wire"

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewBffMediaService,
	NewBffIamService,
	NewBffContactservice,
	NewBffNotificationsService,
	NewBffEventsService,
	NewBffChatsService,
)
