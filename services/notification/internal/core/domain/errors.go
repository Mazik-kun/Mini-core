package domain

import "errors"

var (
	ErrDuplicate = errors.New("duplicate event")
	ErrNotFound  = errors.New("notification not found")
)