package model

import (
	"fmt"
	"strings"
)

type KilnID string
type FeederID string
type ScaleID string
type ZoneID string
type GateID string
type ScheduleID string
type AlarmCode string

func (id KilnID) String() string     { return string(id) }
func (id FeederID) String() string    { return string(id) }
func (id ScaleID) String() string    { return string(id) }
func (id ZoneID) String() string     { return string(id) }
func (id GateID) String() string     { return string(id) }
func (id ScheduleID) String() string { return string(id) }
func (id AlarmCode) String() string  { return string(id) }

func ParseKilnID(raw string) (KilnID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidID
	}
	return KilnID(raw), nil
}

func ParseFeederID(kiln KilnID, suffix string) (FeederID, error) {
	if kiln == "" || strings.TrimSpace(suffix) == "" {
		return "", ErrInvalidID
	}
	return FeederID(fmt.Sprintf("%s-%s", kiln, strings.TrimSpace(suffix))), nil
}

func ParseScaleID(raw string) (ScaleID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidID
	}
	return ScaleID(raw), nil
}

func ParseZoneID(kiln KilnID, index int) (ZoneID, error) {
	if kiln == "" || index < 0 {
		return "", ErrInvalidID
	}
	return ZoneID(fmt.Sprintf("%s-zone-%02d", kiln, index)), nil
}

func ParseGateID(raw string) (GateID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidID
	}
	return GateID(raw), nil
}

func ParseScheduleID(raw string) (ScheduleID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidID
	}
	return ScheduleID(raw), nil
}
