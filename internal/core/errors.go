package core

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrCantParse      = errors.New("can't parse")
	ErrNotFound       = errors.New("not found")
)
