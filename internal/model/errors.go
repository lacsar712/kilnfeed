package model

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidID       = errors.New("kilnfeed: invalid identifier")
	ErrNotFound        = errors.New("kilnfeed: entity not found")
	ErrConflict        = errors.New("kilnfeed: state conflict")
	ErrInterlock       = errors.New("kilnfeed: interlock denied")
	ErrScaleUnstable   = errors.New("kilnfeed: scale unstable")
	ErrRateSetpoint    = errors.New("kilnfeed: rate setpoint violation")
	ErrKilnNotReady    = errors.New("kilnfeed: kiln not ready")
	ErrScheduleEmpty   = errors.New("kilnfeed: schedule empty")
	ErrDosingWindow    = errors.New("kilnfeed: dosing window violation")
	ErrWeightDrift     = errors.New("kilnfeed: weight drift exceeded")
	ErrKilnTemp        = errors.New("kilnfeed: kiln temperature exceeded")
	ErrPreheatHold     = errors.New("kilnfeed: preheat hold not satisfied")
	ErrContextCanceled = errors.New("kilnfeed: operation canceled")
)

type DomainError struct {
	Op   string
	Code string
	Err  error
}

func (e *DomainError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Err != nil {
		return fmt.Sprintf("kilnfeed %s [%s]: %v", e.Op, e.Code, e.Err)
	}
	return fmt.Sprintf("kilnfeed %s [%s]", e.Op, e.Code)
}

func (e *DomainError) Unwrap() error { return e.Err }

func Wrap(op, code string, err error) error {
	if err == nil {
		return nil
	}
	return &DomainError{Op: op, Code: code, Err: err}
}

func Is(err, target error) bool  { return errors.Is(err, target) }
func As(err error, target any) bool { return errors.As(err, target) }
