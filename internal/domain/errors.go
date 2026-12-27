package domain

import "errors"

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrAlreadyCheckedIn  = errors.New("ticket already checked in")
	ErrTicketNotValid    = errors.New("ticket is not valid")
	ErrPaymentNotPending = errors.New("payment is not pending")
	ErrTicketingClosed   = errors.New("ticketing is currently closed")
)
