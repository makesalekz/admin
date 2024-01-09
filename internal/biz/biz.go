package biz

import "github.com/google/wire"

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewBffMediaUseCase,
	NewBffIamUseCase,
	NewBffContactsUseCase,
	NewBffNotificaionsUseCase,
	NewBffEventsUseCase,
	NewBffChatsUseCase,
)
