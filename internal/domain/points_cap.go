package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	PointsCapModeWarn  = "warn"
	PointsCapModeBlock = "block"

	PointsResetUnitDay   = "day"
	PointsResetUnitWeek  = "week"
	PointsResetUnitMonth = "month"
)

// BoardPointsSettings stores owner-managed point caps and reset schedule.
type BoardPointsSettings struct {
	BoardID         uuid.UUID
	PointsCap       *float64
	PointsCapMode   string
	ResetEvery      *int
	ResetUnit       string
	ResetAt         *time.Time
	PeriodStartedAt *time.Time
	UpdatedAt       time.Time
}

// ValidatePointsCap allows a non-negative finite cap or no cap.
func ValidatePointsCap(cap *float64) error {
	if cap == nil {
		return nil
	}
	if *cap < 0 || *cap > MaxCardEstimate {
		return Invalid("points_cap", fmt.Sprintf("must be between 0 and %d", MaxCardEstimate))
	}
	return nil
}

// ValidatePointsCapMode rejects unknown enforcement modes.
func ValidatePointsCapMode(mode string) error {
	if mode != PointsCapModeWarn && mode != PointsCapModeBlock {
		return Invalid("points_cap_mode", "must be warn or block")
	}
	return nil
}

// ValidatePointsReset validates the optional reset interval pair.
func ValidatePointsReset(every *int, unit string) error {
	if every == nil {
		if unit != "" {
			return Invalid("points_reset_unit", "reset unit requires reset_every")
		}
		return nil
	}
	if *every < 1 || *every > 3650 {
		return Invalid("points_reset_every", "must be between 1 and 3650")
	}
	if unit != PointsResetUnitDay && unit != PointsResetUnitWeek && unit != PointsResetUnitMonth {
		return Invalid("points_reset_unit", "must be day, week, or month")
	}
	return nil
}

// AdvancePointsReset adds one reset interval to from.
func AdvancePointsReset(from time.Time, every int, unit string) time.Time {
	switch unit {
	case PointsResetUnitMonth:
		return from.AddDate(0, every, 0)
	case PointsResetUnitWeek:
		return from.AddDate(0, 0, every*7)
	default:
		return from.AddDate(0, 0, every)
	}
}
