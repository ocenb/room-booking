package errs

import "errors"

var (
	ErrScheduleExists         = errors.New("schedule already exists for this room")
	ErrScheduleParseStartTime = errors.New("failed to parse startTime")
	ErrScheduleParseEndTime   = errors.New("failed to parse endTime")
)
