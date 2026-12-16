// The columns, outcome ranking, and order keys that say which setups a
// comparison returns and in what order, and the function that runs a
// request's setups through internal/clause to find them. A column reads a
// figure a setup already holds and computes nothing new. The outcome ranking
// is the table's fixed first key, so a setup that misses the fit never sorts
// above one that reaches it.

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

// CompareLimits cap the rows a comparison returns. PerFrame applies first, and
// Total then counts only the rows it kept. In either, 0 means no limit and a
// negative number is an error.
type CompareLimits struct {
	// PerFrame is the most rows kept for each frame.
	PerFrame int
	// Total is the most rows kept in the whole list.
	Total int
}

// SelectCompareSetups returns the result of the comparison req describes,
// best first. Each frame, size, and fork at its sag contributes its best
// setup, and limits then cut the list. To find them it visits every setup of
// every row on one thread and hands each to internal/clause, which drops a
// setup as soon as it can no longer be in the result. Only the setups left at
// the end are placed.
func SelectCompareSetups(req compare.Request, limits CompareLimits) ([]PlacedSetup, error) {
	selection, err := newCompareSetupSelection(limits)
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
	frameIDColumn           = "frame.id"
	sizeNameColumn          = "size.name"
	forkIDColumn            = "fork.id"
	forkSagPercentColumn    = "fork.sag_pct"
	brpAngleMissSizeColumn  = "brp.angle_miss_size_deg"
	brpHeightMissSizeColumn = "brp.height_miss_size_mm"
	gripRadiusColumn        = "grip_r"
	spacersColumn           = "spacers_mm"
	stemLengthColumn        = "stem.length_mm"
	stemAngleSizeColumn     = "stem.angle_size_deg"
	stemAngleColumn         = "stem.angle_deg"
)

// compareSetupColumns are the columns the comparison's order and grouping
// read from a setup.
type compareSetupColumns struct {
	frameID, sizeName, forkID, forkSagPercent clause.Column[compare.Setup]
	brpAngleMissSize, brpHeightMissSize       clause.Column[compare.Setup]
	gripRadius, spacers                       clause.Column[compare.Setup]
	stemLength, stemAngleSize, stemAngle      clause.Column[compare.Setup]
}

func newCompareSetupColumns() compareSetupColumns {
	return compareSetupColumns{
		frameID:  clause.NewTextColumn(frameIDColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.FrameID) }),
		sizeName: clause.NewTextColumn(sizeNameColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.SizeName) }),
		forkID:   clause.NewTextColumn(forkIDColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.ForkID) }),
		forkSagPercent: clause.NewNumberColumn(forkSagPercentColumn, func(s *compare.Setup) clause.Optional[float64] {
			return clause.Present(s.SagPercent)
		}),
		// For the reached and hands-out-of-range outcomes the saddle reached
		// the BRP target, so the angle miss is 0. When the height is out of
		// range, no seatpost position reaches the target's height, so there is
		// no angle to miss by, and the figure is missing rather than 0.
		brpAngleMissSize: clause.NewNumberColumn(brpAngleMissSizeColumn, func(s *compare.Setup) clause.Optional[float64] {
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
		brpHeightMissSize: clause.NewNumberColumn(brpHeightMissSizeColumn, func(s *compare.Setup) clause.Optional[float64] {
			switch s.Status {
			case fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit:
				return clause.Present(0.0)
			case fit.StatusHeightOutOfRange:
				return clause.Present(math.Abs(s.BRPHeightMissMm))
			}
			panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
		}),
		gripRadius: clause.NewNumberColumn(gripRadiusColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.GripRadius) }),
		spacers:    clause.NewNumberColumn(spacersColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.SpacersMm) }),
		stemLength: clause.NewNumberColumn(stemLengthColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.StemLengthMm) }),
		stemAngleSize: clause.NewNumberColumn(stemAngleSizeColumn, func(s *compare.Setup) clause.Optional[float64] {
			return clause.Present(math.Abs(float64(s.StemAngleDeg)))
		}),
		stemAngle: clause.NewNumberColumn(stemAngleColumn, func(s *compare.Setup) clause.Optional[float64] {
			return clause.Present(float64(s.StemAngleDeg))
		}),
	}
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

// compareSetupOrder is the comparison's order: the size of each BRP miss,
// then HandGrip's normalized radius, then hardware tie-breaks, which prefer
// fewer spacers, a shorter stem, a smaller stem angle in either direction, and
// then a positive stem angle over a negative one.
func compareSetupOrder(c compareSetupColumns) []clause.OrderKey[compare.Setup] {
	return []clause.OrderKey[compare.Setup]{
		{Column: c.brpAngleMissSize},
		{Column: c.brpHeightMissSize},
		{Column: c.gripRadius},
		{Column: c.spacers},
		{Column: c.stemLength},
		{Column: c.stemAngleSize},
		{Column: c.stemAngle, Direction: clause.Descending},
	}
}

// newCompareSetupSelection starts a selection of the comparison's rows: the
// best setup of each frame, size, fork, and sag, cut by limits.
func newCompareSetupSelection(limits CompareLimits) (*clause.Selection[compare.Setup], error) {
	columns := newCompareSetupColumns()
	q := clause.Query[compare.Setup]{
		Order:    compareSetupOrder(columns),
		Grouping: []clause.Column[compare.Setup]{columns.frameID, columns.sizeName, columns.forkID, columns.forkSagPercent},
	}
	// internal/clause keeps no rows for a limit of 0, but a comparison's limit
	// of 0 means no limit, so a 0 leaves the limit unset.
	if limits.PerFrame != 0 {
		q.PerGroup = &clause.GroupLimit[compare.Setup]{Columns: []clause.Column[compare.Setup]{columns.frameID}, Rows: limits.PerFrame}
	}
	if limits.Total != 0 {
		q.Limit = &limits.Total
	}
	return newCompareSetupTable().Select(q)
}

// newCompareSetupTable describes setups to internal/clause, with the outcome
// ranking as the fixed first key every query on them orders by.
func newCompareSetupTable() clause.Table[compare.Setup] {
	return clause.NewTable(func(a, b *compare.Setup) int {
		return cmp.Compare(outcomeRank(a.Status), outcomeRank(b.Status))
	})
}
