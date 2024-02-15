package service

import (
	"github.com/google/wire"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewErrorHelper,
	NewBffMediaService,
	NewBffIamService,
	NewBffRbacService,
	NewBffTenantsService,
)
