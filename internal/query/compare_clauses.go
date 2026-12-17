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
	"strings"

	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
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

// The setup columns' names. Queries are saved with them, so renaming one breaks
// those queries. A dot marks an attribute of one part, such as the stem's
// length, and a figure of the whole setup has none. "Magnitude" marks a figure
// that ignores its sign.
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

// setupColumn pairs a column with the text that explains it in
// bikegeo compare --help. Keeping the text beside the code that reads the value
// means a column can't be added without one, and a change to either is made in
// sight of the other.
type setupColumn struct {
	clause.Column[compare.Setup]
	// meaning is a phrase, not a sentence: what the number or text is, which
	// way its sign runs, and which outcomes leave it 0 or without a value.
	meaning string
}

// setupColumns are all the columns a comparison query may name; any other name
// is an error. The help prints them in this order.
var setupColumns = []setupColumn{
	{clause.NewTextColumn(frameIDColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.FrameID) }), "the frame's catalog ID"},
	{clause.NewTextColumn(sizeNameColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.SizeName) }), "the frame size's name, which sorts as text, so L comes before M"},
	{clause.NewTextColumn(forkIDColumn, func(s *compare.Setup) clause.Optional[string] { return clause.Present(s.ForkID) }), "the fork's ID, with its length and offset where its model has several"},
	{clause.NewNumberColumn(forkSagPercentColumn, func(s *compare.Setup) clause.Optional[float64] {
		return clause.Present(s.SagPercent)
	}), "the fork's seated sag, 0 for a rigid fork"},
	// For the reached and hands-out-of-range outcomes the saddle reached
	// the BRP target, so the angle miss is 0. When the height is out of
	// range, no seatpost position reaches the target's height, so there is
	// no angle to miss by, and the figure is missing rather than 0.
	{clause.NewNumberColumn(brpAngleMissMagnitudeColumn, func(s *compare.Setup) clause.Optional[float64] {
		switch s.Status {
		case fit.StatusReached, fit.StatusHandsOutOfRange:
			return clause.Present(0.0)
		case fit.StatusRearLimit:
			return clause.Present(math.Abs(float64(s.BRPAngleMissDeg)))
		case fit.StatusHeightOutOfRange:
			return clause.Missing[float64]()
		}
		panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
	}), "how far BRP is from its target as an angle about BB, forward or back alike; 0 unless the outcome is rear_limit, and no value when it is height_out_of_range"},
	// A saddle held off the target's angle still sits at the target's
	// height, so a rear limit has no height miss: 0.
	{clause.NewNumberColumn(brpHeightMissMagnitudeColumn, func(s *compare.Setup) clause.Optional[float64] {
		switch s.Status {
		case fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit:
			return clause.Present(0.0)
		case fit.StatusHeightOutOfRange:
			return clause.Present(math.Abs(s.BRPHeightMissMm))
		}
		panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
	}), "how far BRP is above or below its target; 0 unless the outcome is height_out_of_range"},
	{clause.NewNumberColumn(gripMissRatioColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.GripMissRatio) }), "how far the hands are from the HandGrip target, divided by how far the grip oval reaches in that direction; 0 is the target, 1 is the oval's edge, and more than 1 is out of range"},
	{clause.NewNumberColumn(spacersColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.SpacersMm) }), "the spacer stack under the stem"},
	{clause.NewNumberColumn(stemLengthColumn, func(s *compare.Setup) clause.Optional[float64] { return clause.Present(s.Stem.Part.LengthMm()) }), "the stem's length"},
	{clause.NewNumberColumn(stemAngleMagnitudeColumn, func(s *compare.Setup) clause.Optional[float64] {
		return clause.Present(math.Abs(float64(s.Stem.Part.AngleDeg())))
	}), "the size of stem.angle_deg, up or down alike"},
	{clause.NewNumberColumn(stemAngleColumn, func(s *compare.Setup) clause.Optional[float64] {
		return clause.Present(float64(s.Stem.Part.AngleDeg()))
	}), "the stem's angle from perpendicular to the steerer, positive up and negative down"},
}

// lookupSetupColumn returns the setup column named name, or false when no
// column has that name.
func lookupSetupColumn(name string) (clause.Column[compare.Setup], bool) {
	for _, column := range setupColumns {
		if column.Name() == name {
			return column.Column, true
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

// resolveSetupOrder resolves a query's order, given at path, into order keys.
// Each entry is a column, smallest first, or a column followed by "desc",
// largest first. It reports every bad entry in errs, not just the first, each
// at its position in the list. A column named twice is an error because the
// second could never decide anything: setups that reach it already tie on that
// column.
func resolveSetupOrder(path string, entries []string, errs *document.Errors) []clause.OrderKey[compare.Setup] {
	var keys []clause.OrderKey[compare.Setup]
	named := make(map[string]bool, len(entries))
	for i, entry := range entries {
		reject := func(format string, args ...any) {
			*errs = append(*errs, fieldError(fmt.Sprintf("%s[%d]", path, i), format, args...))
		}
		words := strings.Fields(entry)
		if len(words) == 0 {
			reject("must name a column")
			continue
		}
		direction := clause.Ascending
		if len(words) == 2 && words[1] == "desc" {
			direction = clause.Descending
		} else if len(words) > 1 {
			reject("want a column, or a column followed by \"desc\", got %q", entry)
			continue
		}
		name := words[0]
		column, ok := lookupSetupColumn(name)
		if !ok {
			reject("unknown column %q", name)
			continue
		}
		if named[name] {
			reject("names column %q twice", name)
			continue
		}
		named[name] = true
		keys = append(keys, clause.OrderKey[compare.Setup]{Column: column, Direction: direction})
	}
	return keys
}

// compareSetupClauses builds the comparison's clause query. It keeps the first
// setup under order for each frame, size, fork, and sag, then at most perFrame
// of those for each frame, and at most total overall. A limit of 0 is no limit.
func compareSetupClauses(order []clause.OrderKey[compare.Setup], perFrame, total int) clause.Query[compare.Setup] {
	q := clause.Query[compare.Setup]{
		Order: order,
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
