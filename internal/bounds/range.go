// Closed limits for moving joints and snapshots of a value within those limits.

package bounds

import (
	"fmt"
	"math"
)

// BoundedRange is a validated closed interval [min, max] in millimeters.
// The zero value is invalid; construct instances with NewBoundedRange.
type BoundedRange struct {
	min, max float64
	valid    bool
}

// NewBoundedRange constructs a validated [min, max] interval. Endpoints must
// not be NaN, min must not be +Inf, max must not be -Inf, and min must not
// exceed max. Infinite endpoints (-Inf for min, +Inf for max) are permitted
// for one-sided solver domains.
func NewBoundedRange(minVal, maxVal float64) (BoundedRange, error) {
	if math.IsNaN(minVal) || math.IsNaN(maxVal) {
		return BoundedRange{}, fmt.Errorf("bounded range endpoints must not be NaN, got [%v, %v]", minVal, maxVal)
	}
	if math.IsInf(minVal, 1) || math.IsInf(maxVal, -1) {
		return BoundedRange{}, fmt.Errorf("bounded range endpoints are degenerate: [%v, %v]", minVal, maxVal)
	}
	if minVal > maxVal {
		return BoundedRange{}, fmt.Errorf("bounded range minimum %v exceeds maximum %v", minVal, maxVal)
	}
	// Normalize -0 to +0 for clean display and equality checks.
	if minVal == 0 {
		minVal = 0
	}
	if maxVal == 0 {
		maxVal = 0
	}
	return BoundedRange{
		min: minVal,
		max: maxVal,

		valid: true,
	}, nil
}

func (r BoundedRange) requireValid() {
	if !r.valid {
		panic("bounds: uninitialized zero-value BoundedRange")
	}
}

// Valid reports whether r was constructed via NewBoundedRange or IntersectRanges.
func (r BoundedRange) Valid() bool {
	return r.valid
}

// Min returns the lower bound of r in millimeters.
func (r BoundedRange) Min() float64 {
	r.requireValid()
	return r.min
}

// Max returns the upper bound of r in millimeters.
func (r BoundedRange) Max() float64 {
	r.requireValid()
	return r.max
}

// Midpoint returns the midpoint of [Min, Max]. For an interval unbounded above
// (+Inf) or below (-Inf), it returns that infinity.
func (r BoundedRange) Midpoint() float64 {
	r.requireValid()
	if math.IsInf(r.min, -1) && math.IsInf(r.max, 1) {
		return 0
	}
	if math.IsInf(r.min, -1) {
		return math.Inf(-1)
	}
	if math.IsInf(r.max, 1) {
		return math.Inf(1)
	}
	return (r.min + r.max) / 2.0
}

// Clamp restricts v to [Min, Max].
func (r BoundedRange) Clamp(v float64) float64 {
	r.requireValid()
	if v < r.min {
		return r.min
	}
	if v > r.max {
		return r.max
	}
	return v
}

// Bind validates that v is finite and lies within [Min, Max], returning a
// BoundStatus readout or an *InputError attributed to field.
func (r BoundedRange) Bind(field InputField, v float64) (BoundStatus, error) {
	r.requireValid()
	if !isFinite(v) {
		return BoundStatus{}, NewInputError(field, "%s must be finite, got %v mm", field, v)
	}
	if v < r.min || v > r.max {
		return BoundStatus{}, NewInputError(field, "%s must be within %v–%v mm, got %v mm", field, r.min, r.max, v)
	}
	return BoundStatus{
		Field: field,
		Value: v,
		Min:   r.min,
		Max:   r.max,
	}, nil
}

// IntersectRanges returns the overlap of two valid intervals. It returns
// false for invalid inputs or when the intervals do not overlap.
func IntersectRanges(a, b BoundedRange) (BoundedRange, bool) {
	if !a.Valid() || !b.Valid() {
		return BoundedRange{}, false
	}
	overlap, err := NewBoundedRange(max(a.Min(), b.Min()), min(a.Max(), b.Max()))
	return overlap, err == nil
}

// BoundStatus is an exported readout snapshot recording a bound value together
// with its physical limits. Unbounded endpoints use -Inf for Min and +Inf for Max.
type BoundStatus struct {
	Field InputField
	Value float64
	Min   float64
	Max   float64
}

// MarginMm returns the smaller clearance in millimeters from Value to Min or Max.
func (b BoundStatus) MarginMm() float64 {
	return min(b.Value-b.Min, b.Max-b.Value)
}

// WithinMargin reports whether Value lies within mm of either bound
// (MarginMm() <= mm).
func (b BoundStatus) WithinMargin(mm float64) bool {
	return b.MarginMm() <= mm
}

// AtMin reports whether Value sits within tolerance of Min.
func (b BoundStatus) AtMin(tolerance float64) bool {
	return math.Abs(b.Value-b.Min) <= tolerance
}

// AtMax reports whether Value sits within tolerance of Max.
func (b BoundStatus) AtMax(tolerance float64) bool {
	return math.Abs(b.Value-b.Max) <= tolerance
}
