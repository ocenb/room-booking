package errs

import "errors"

var (
	ErrBookingNotFound        = errors.New("booking not found")
	ErrBookingNotBelongToUser = errors.New("booking not belong to user")
	ErrSlotAlreadyBooked      = errors.New("slot already booked")
	ErrSlotInPast             = errors.New("cannot book a slot in the past")
)
