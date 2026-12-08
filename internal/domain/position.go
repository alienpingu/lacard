package domain

import "math"

// PositionStep is the gap used when appending or rebalancing ordered items.
const PositionStep int64 = 1024

// AppendPosition returns max + PositionStep, or ok=false on overflow.
func AppendPosition(max int64) (int64, bool) {
	if max <= 0 {
		return PositionStep, true
	}
	if max > math.MaxInt64-PositionStep {
		return 0, false
	}
	return max + PositionStep, true
}

// BetweenPositions returns a midpoint strictly between prev and next. It
// returns ok=false when the gap is exhausted and the list must be rebalanced.
func BetweenPositions(prev, next int64) (int64, bool) {
	if prev < 0 {
		prev = 0
	}
	if next-prev <= 1 {
		return 0, false
	}
	return prev + (next-prev)/2, true
}
