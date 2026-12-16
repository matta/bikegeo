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

// SelectCompareSetups returns the result of the comparison req describes,
// best first. Each frame, size, and fork at its sag contributes its best
// setup, and req's limits then cut the list: TopPerFrame caps the setups for
// each frame and Top caps the whole list, where 0 means no limit. To find
// them it visits every setup of every row on one thread and hands each to
// internal/clause, which drops a setup as soon as it can no longer be in the
// result. Only the setups left at the end are placed.
func SelectCompareSetups(req compare.Request) ([]PlacedSetup, error) {
	selection, err := newCompareSetupSelection(req.TopPerFrame, req.Top)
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

// compareSetupColumns are the columns the comparison's order and grouping
// read from a setup. Their names are internal: no query text, output, or page
// shows them.
type compareSetupColumns struct {
	frameID, sizeName, forkID, forkSagPercent clause.Column[compare.Setup]
	brpAngleMissSize, brpHeightMissSize       clause.Column[compare.Setup]
	gripRadius, spacers                       clause.Column[compare.Setup]
	stemLength, stemAngleSize, stemAngle      clause.Column[compare.Setup]
}

func newCompareSetupColumns() compareSetupColumns {
	return compareSetupColumns{
		frameID:  clause.NewTextColumn("frame.id", func(s *compare.Setup) (string, bool) { return s.FrameID, true }),
		sizeName: clause.NewTextColumn("size.name", func(s *compare.Setup) (string, bool) { return s.SizeName, true }),
		forkID:   clause.NewTextColumn("fork.id", func(s *compare.Setup) (string, bool) { return s.ForkID, true }),
		forkSagPercent: clause.NewNumberColumn("fork.sag_pct", func(s *compare.Setup) (float64, bool) {
			return s.SagPercent, true
		}),
		// For the reached and hands-out-of-range outcomes the saddle reached
		// the BRP target, so the angle miss is 0. When the height is out of
		// range, no seatpost position reaches the target's height, so there is
		// no angle to miss by, and the figure is missing rather than 0.
		brpAngleMissSize: clause.NewNumberColumn("brp.angle_miss_size_deg", func(s *compare.Setup) (float64, bool) {
			switch s.Status {
			case fit.StatusReached, fit.StatusHandsOutOfRange:
				return 0, true
			case fit.StatusRearLimit:
				return math.Abs(float64(s.BRPAngleMissDeg)), true
			case fit.StatusHeightOutOfRange:
				return 0, false
			}
			panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
		}),
		// A saddle held off the target's angle still sits at the target's
		// height, so a rear limit has no height miss: 0.
		brpHeightMissSize: clause.NewNumberColumn("brp.height_miss_size_mm", func(s *compare.Setup) (float64, bool) {
			switch s.Status {
			case fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit:
				return 0, true
			case fit.StatusHeightOutOfRange:
				return math.Abs(s.BRPHeightMissMm), true
			}
			panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
		}),
		gripRadius: clause.NewNumberColumn("grip_r", func(s *compare.Setup) (float64, bool) { return s.GripRadius, true }),
		spacers:    clause.NewNumberColumn("spacers_mm", func(s *compare.Setup) (float64, bool) { return s.SpacersMm, true }),
		stemLength: clause.NewNumberColumn("stem.length_mm", func(s *compare.Setup) (float64, bool) { return s.StemLengthMm, true }),
		stemAngleSize: clause.NewNumberColumn("stem.angle_size_deg", func(s *compare.Setup) (float64, bool) {
			return math.Abs(float64(s.StemAngleDeg)), true
		}),
		stemAngle: clause.NewNumberColumn("stem.angle_deg", func(s *compare.Setup) (float64, bool) {
			return float64(s.StemAngleDeg), true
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
// best setup of each frame, size, fork, and sag, at most topPerFrame of them
// for each frame, and at most top overall. A limit of 0 means no limit.
func newCompareSetupSelection(topPerFrame, top int) (*clause.Selection[compare.Setup], error) {
	columns := newCompareSetupColumns()
	table := clause.NewTable(func(a, b *compare.Setup) int {
		return cmp.Compare(outcomeRank(a.Status), outcomeRank(b.Status))
	})
	q := clause.Query[compare.Setup]{
		Order:    compareSetupOrder(columns),
		Grouping: []clause.Column[compare.Setup]{columns.frameID, columns.sizeName, columns.forkID, columns.forkSagPercent},
	}
	// internal/clause keeps no rows for a limit of 0, but a request's limit of 0
	// means no limit, so a 0 leaves the limit unset.
	if topPerFrame != 0 {
		q.PerGroup = &clause.GroupLimit[compare.Setup]{Columns: []clause.Column[compare.Setup]{columns.frameID}, Rows: topPerFrame}
	}
	if top != 0 {
		q.Limit = &top
	}
	return table.Select(q)
}
