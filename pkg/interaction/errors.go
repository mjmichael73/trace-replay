package interaction

import "errors"

var (
	ErrMissingID        = errors.New("interaction: missing id")
	ErrMissingProtocol  = errors.New("interaction: missing protocol")
	ErrMissingTimestamp = errors.New("interaction: missing timestamp")
)
