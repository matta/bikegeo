// The setup columns, outcome ranking, and clauses for a comparison, and the
// function that runs a request's setups through internal/clause to select
// them. A column reads a figure a setup already holds and computes nothing
// new. The outcome ranking is the table's fixed first key, so a setup that
// misses the fit never sorts above one that reaches it.

package query

import (
	"cmp"
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
)

// PlacedSetup is one setup in a comparison's result, along with the
// fit.Build that places every part of that bike.
type PlacedSetup struct {
	Setup compare.Setup
	Build fit.Build
}

// SelectCompareSetups executes clauses over the setups req describes, ordering
// first by outcome ranking, and returns the placed builds best first. To find
// them it visits every setup of every row on one thread and hands each to
// internal/clause, which drops a setup as soon as it can no longer be in the
// result. Only the setups left at the end are placed.
func SelectCompareSetups(req compare.Request, clauses clause.Query[compare.Setup]) ([]PlacedSetup, error) {
	selection, err := newCompareSetupTable().Select(clauses)
	if err != nil {
		return nil, err
	}
	if err := compare.VisitSetups(req, selection.Add); err != nil {
		return nil, err
	}
	kept := selection.Finish()
	placed := make([]PlacedSetup, len(kept))
	for i := range kept {
		build, err := kept[i].Place()
		if err != nil {
			return nil, err
		}
		placed[i] = PlacedSetup{Setup: kept[i], Build: build}
	}
	return placed, nil
}

// The name of each setup column. No query text, output, or page shows them.
const (
	frameIDColumn                = "frame.id"
	sizeNameColumn               = "size.name"
	forkIDColumn                 = "fork.id"
	forkSagPercentColumn         = "fork.sag_pct"
	brpAngleMissMagnitudeColumn  = "brp_angle_miss_magnitude_deg"
	brpHeightMissMagnitudeColumn = "brp_height_miss_magnitude_mm"
	gripMissRatioColumn          = "grip_miss_ratio"
	spacersColumn                = "spacers_mm"
	stemLengthColumn             = "stem.length_mm"
	stemAngleMagnitudeColumn     = "stem.angle_magnitude_deg"
	stemAngleColumn              = "stem.angle_deg"
)

// setupColumns are the columns a comparison query may read from a setup, in
// canonical order.
var setupColumns = []clause.Column[compare.Setup]{
	clause.NewTextColumn(frameIDColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.FrameID) }),
	clause.NewTextColumn(sizeNameColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.SizeName) }),
	clause.NewTextColumn(forkIDColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.ForkID) }),
	clause.NewNumberColumn(forkSagPercentColumn, func(s *compare.Setup) clause.Optional[float64] {
		return clause.Present(s.SagPercent)
	}),
	// For the reached and hands-out-of-range outcomes the saddle reached
	// the BRP target, so the angle miss is 0. When the height is out of
	// range, no seatpost position reaches the target's height, so there is
	// no angle to miss by, and the figure is missing rather than 0.
	clause.NewNumberColumn(brpAngleMissMagnitudeColumn, func(s *compare.Setup) clause.Optional[float64] {
		switch s.Status {
		case fit.StatusReached, fit.StatusHandsOutOfRange:
			return clause.Present(0.0)
		case fit.StatusRearLimit:
			return clause.Present(math.Abs(float64(s.BRPAngleMissDeg)))
		case fit.StatusHeightOutOfRange:
			return clause.Missing[float64]()
		}
		panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
	}),
	// A saddle held off the target's angle still sits at the target's
	// height, so a rear limit has no height miss: 0.
	clause.NewNumberColumn(brpHeightMissMagnitudeColumn, func(s *compare.Setup) clause.Optional[float64] {
		switch s.Status {
		case fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit:
			return clause.Present(0.0)
		case fit.StatusHeightOutOfRange:
			return clause.Present(math.Abs(s.BRPHeightMissMm))
		}
		panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
	}),
	clause.NewNumberColumn(gripMissRatioColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.GripMissRatio) }),
	clause.NewNumberColumn(spacersColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.SpacersMm) }),
	clause.NewNumberColumn(stemLengthColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.StemLengthMm) }),
	clause.NewNumberColumn(stemAngleMagnitudeColumn, func(s *compare.Setup) clause.Optional[float64] {
		return clause.Present(math.Abs(float64(s.StemAngleDeg)))
	}),
	clause.NewNumberColumn(stemAngleColumn, func(s *compare.Setup) clause.Optional[float64] {
		return clause.Present(float64(s.StemAngleDeg))
	}),
}

// lookupSetupColumn returns the setup column named name, or false when no
// column has that name.
func lookupSetupColumn(name string) (clause.Column[compare.Setup], bool) {
	for _, column := range setupColumns {
		if column.Name() == name {
			return column, true
		}
	}
	return clause.Column[compare.Setup]{}, false
}

// mustSetupColumn returns the setup column named name, panicking if it is not
// in setupColumns.
func mustSetupColumn(name string) clause.Column[compare.Setup] {
	column, ok := lookupSetupColumn(name)
	if !ok {
		panic(fmt.Sprintf("query: missing setup column %q", name))
	}
	return column
}

// outcomeRank is the position of a setup's outcome in the order the comparison
// always sorts by first, best first.
func outcomeRank(status fit.Status) int {
	switch status {
	case fit.StatusReached:
		return 0
	case fit.StatusHandsOutOfRange:
		return 1
	case fit.StatusRearLimit:
		return 2
	case fit.StatusHeightOutOfRange:
		return 3
	}
	panic(fmt.Sprintf("query: invalid fit status %q", status))
}

// compareSetupOrder is the comparison's order: the magnitude of each BRP miss,
// then the grip miss ratio, then hardware tie-breaks, which prefer
// fewer spacers, a shorter stem, a smaller stem angle in either direction, and
// then a positive stem angle over a negative one.
func compareSetupOrder() []clause.OrderKey[compare.Setup] {
	return []clause.OrderKey[compare.Setup]{
		{Column: mustSetupColumn(brpAngleMissMagnitudeColumn)},
		{Column: mustSetupColumn(brpHeightMissMagnitudeColumn)},
		{Column: mustSetupColumn(gripMissRatioColumn)},
		{Column: mustSetupColumn(spacersColumn)},
		{Column: mustSetupColumn(stemLengthColumn)},
		{Column: mustSetupColumn(stemAngleMagnitudeColumn)},
		{Column: mustSetupColumn(stemAngleColumn), Direction: clause.Descending},
	}
}

// compareSetupClauses builds the comparison's clause query: the best setup of
// each frame, size, fork, and sag, ordered by compareSetupOrder and cut by
// perFrame and total.
func compareSetupClauses(perFrame, total int) clause.Query[compare.Setup] {
	q := clause.Query[compare.Setup]{
		Order: compareSetupOrder(),
		Grouping: []clause.Column[compare.Setup]{
			mustSetupColumn(frameIDColumn),
			mustSetupColumn(sizeNameColumn),
			mustSetupColumn(forkIDColumn),
			mustSetupColumn(forkSagPercentColumn),
		},
	}
	// internal/clause keeps no rows for a limit of 0, but a comparison's limit
	// of 0 means no limit, so a 0 leaves the limit unset.
	if perFrame != 0 {
		q.PerGroup = &clause.GroupLimit[compare.Setup]{
			Columns: []clause.Column[compare.Setup]{mustSetupColumn(frameIDColumn)},
			Rows:    perFrame,
		}
	}
	if total != 0 {
		q.Limit = &total
	}
	return q
}

// newCompareSetupTable describes setups to internal/clause, with the outcome
// ranking as the fixed first key every query on them orders by.
func newCompareSetupTable() clause.Table[compare.Setup] {
	return clause.NewTable(func(a, b *compare.Setup) int {
		return cmp.Compare(outcomeRank(a.Status), outcomeRank(b.Status))
	})
}
