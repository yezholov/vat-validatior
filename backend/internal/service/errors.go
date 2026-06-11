package service

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidVAT      = errors.New("invalid vat number")
	ErrVIESUnavailable = errors.New("vies unavailable")
	ErrCountryOffline  = fmt.Errorf("%w: country offline", ErrVIESUnavailable)
	ErrInternal        = errors.New("internal error")
)

func IsRetryable(err error) bool {
	return errors.Is(err, ErrVIESUnavailable)
}
