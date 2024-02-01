package service

import (
	"os"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	v1 "gitlab.calendaria.team/services/bff-cal-mobile/api/bff-cal-mobile/v1"
)

type ErrorHelper struct {
	log   *log.Helper
	debug bool
}

func NewErrorHelper(
	logger log.Logger,
) *ErrorHelper {
	debug := os.Getenv("DEBUG")

	return &ErrorHelper{
		log:   log.NewHelper(logger),
		debug: debug != "",
	}
}

func (h *ErrorHelper) wrapError(err error) error {
	if h.debug {
		return err
	}

	e := errors.FromError(err)
	if e.Code >= 500 {
		// log internal errors & don't return them to the client
		h.log.Errorf(err.Error())
		return v1.ErrorInternal("internal error")
	}

	return err
}
