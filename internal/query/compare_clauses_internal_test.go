package query

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/condition"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// These tests hold the setup columns, the outcome ranking, and the order
// to hand-written setups: no geometry runs, so each one fails only for the
// rule it names.

// selectSetups runs setups through a comparison's clauses, offering them in the
// order listed, and returns the ones that survive, best first. A limit of 0 is
// no limit.
func selectSetups(t *testing.T, order []clause.OrderKey[compare.Setup], topPerFrame, top int, setups ...compare.Setup) []compare.Setup {
	t.Helper()
	selection, err := newCompareSetupTable().Select(compareSetupClauses(order, topPerFrame, top))
	if err != nil {
		t.Fatalf("Select(%d, %d): %v", topPerFrame, top, err)
	}
	for i := range setups {
		selection.Add(&setups[i])
	}
	return selection.Finish()
}

func TestSetupColumnsLookup(t *testing.T) {
	if len(setupColumns) == 0 {
		t.Fatal("setupColumns is empty")
	}
	seen := make(map[string]bool, len(setupColumns))
	for _, want := range setupColumns {
		name := want.Name()
		if seen[name] {
			t.Fatalf("duplicate setup column %q", name)
		}
		seen[name] = true
		if want.meaning == "" {
			t.Errorf("setup column %q has no meaning for the help to print", name)
		}
		got, ok := lookupSetupColumn(name)
		if !ok {
			t.Errorf("lookupSetupColumn(%q) = false, want true", name)
			continue
		}
		if got.Name() != name {
			t.Errorf("lookupSetupColumn(%q).Name() = %q", name, got.Name())
		}
	}
	if _, ok := lookupSetupColumn("no_such_column"); ok {
		t.Error(`lookupSetupColumn("no_such_column") = true, want false`)
	}
}

func testStem(id string, lengthMm float64, angleDeg pose.Deg) fit.StemOption {
	stem, err := parts.NewStem(40, lengthMm, angleDeg)
	if err != nil {
		panic(err)
	}
	return fit.StemOption{ID: id, Part: stem}
}

// plainSetup is one setup of a single frame, size, and fork. Tests change the
// fields they are about.
func plainSetup(stemID string) compare.Setup {
	return compare.Setup{
		FrameID: "frame", SizeName: "M", ForkID: "fork", ForkEntryID: "fork",
		ForkTravel: parts.Travel100, ForkOffsetMm: 44, ForkStaticA2cMm: 506, ForkDynamicA2cMm: 491,
		SagPercent:    10,
		Status:        fit.StatusReached,
		GripMissRatio: 0.5,
		SpacersMm:     10,
		Stem:          testStem(stemID, 80, 6),
	}
}

// assertBestOfPair checks that better is the only setup kept of the pair, which
// share a frame, size, fork, and sag, whichever of them is offered first.
// Every selection breaks a tie between peers at random, so a key that is
// missing leaves each trial a coin flip; many trials make a missing key fail
// the test every time in practice.
func assertBestOfPair(t *testing.T, order []clause.OrderKey[compare.Setup], better, worse compare.Setup) {
	t.Helper()
	const trials = 32
	for _, offered := range [][]compare.Setup{{better, worse}, {worse, better}} {
		for range trials {
			kept := selectSetups(t, order, 0, 0, offered...)
			if len(kept) != 1 || kept[0].Stem.ID != better.Stem.ID {
				ids := make([]string, len(kept))
				for i, s := range kept {
					ids[i] = s.Stem.ID
				}
				t.Fatalf("offered %s then %s, kept %v, want only %s", offered[0].Stem.ID, offered[1].Stem.ID, ids, better.Stem.ID)
			}
		}
	}
}

// TestStartCompareOrderKeys gives each key of the starting query's order two
// setups that tie on every key before it, with the winner of that key worse on
// every key after it. A key that is missing, reversed, signed where it ignores
// sign, or out of place fails its case.
//
// It reads the starting query because nothing else would notice a hardware
// tie-break missing from that file: none of them decides a row of the starting
// query's answer.
func TestStartCompareOrderKeys(t *testing.T) {
	order := mustSetupOrder(t, StartCompare().Order)
	cases := []struct {
		name string
		// edit makes better win this key and worse lose it, and then worse
		// win every later key.
		edit func(better, worse *compare.Setup)
	}{
		{"BRP angle miss size ignores sign", func(better, worse *compare.Setup) {
			better.Status, worse.Status = fit.StatusRearLimit, fit.StatusRearLimit
			better.BRPAngleMissDeg, worse.BRPAngleMissDeg = 1, -2
			worse.GripMissRatio, worse.SpacersMm = 0.1, 0
			worse.Stem = testStem(worse.Stem.ID, 60, 0)
		}},
		{"BRP height miss size ignores sign", func(better, worse *compare.Setup) {
			better.Status, worse.Status = fit.StatusHeightOutOfRange, fit.StatusHeightOutOfRange
			better.BRPHeightMissMm, worse.BRPHeightMissMm = 1, -3
			worse.GripMissRatio, worse.SpacersMm = 0.1, 0
			worse.Stem = testStem(worse.Stem.ID, 60, 0)
		}},
		{"grip_miss_ratio", func(better, worse *compare.Setup) {
			better.GripMissRatio, worse.GripMissRatio = 0.2, 0.5
			worse.SpacersMm = 0
			worse.Stem = testStem(worse.Stem.ID, 60, 0)
		}},
		{"spacers", func(better, worse *compare.Setup) {
			better.SpacersMm, worse.SpacersMm = 0, 5
			worse.Stem = testStem(worse.Stem.ID, 60, 0)
		}},
		{"stem length", func(better, worse *compare.Setup) {
			better.Stem = testStem(better.Stem.ID, 60, better.Stem.Part.AngleDeg())
			worse.Stem = testStem(worse.Stem.ID, 80, 0)
		}},
		{"stem angle size ignores sign", func(better, worse *compare.Setup) {
			better.Stem = testStem(better.Stem.ID, better.Stem.Part.LengthMm(), -3)
			worse.Stem = testStem(worse.Stem.ID, worse.Stem.Part.LengthMm(), 6)
		}},
		{"stem angle, positive first", func(better, worse *compare.Setup) {
			better.Stem = testStem(better.Stem.ID, better.Stem.Part.LengthMm(), 6)
			worse.Stem = testStem(worse.Stem.ID, worse.Stem.Part.LengthMm(), -6)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			better, worse := plainSetup("better"), plainSetup("worse")
			tc.edit(&better, &worse)
			assertBestOfPair(t, order, better, worse)
		})
	}
	if len(order) != len(cases) {
		t.Errorf("the starting order has %d keys and this test covers %d", len(order), len(cases))
	}
}

func TestCompareSetupOutcomeSortsBeforeEveryKey(t *testing.T) {
	// Each setup is better on every key than the one before it in outcome
	// order, so only the outcome puts them in order.
	statuses := []fit.Status{fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit, fit.StatusHeightOutOfRange}
	var offered []compare.Setup
	for i, status := range statuses {
		s := plainSetup(string(status))
		s.ForkID = string(status) // each its own group, so every one is kept
		s.ForkEntryID = string(status)
		s.Status = status
		s.GripMissRatio = 0.9 - 0.2*float64(i)
		s.SpacersMm = 20 - 5*float64(i)
		s.Stem = testStem(s.Stem.ID, 100-10*float64(i), s.Stem.Part.AngleDeg())
		offered = append(offered, s)
	}
	for rotation := range offered {
		rotated := slices.Concat(offered[rotation:], offered[:rotation])
		kept := selectSetups(t, comparisonOrderKeys(t), 0, 0, rotated...)
		if len(kept) != len(statuses) {
			t.Fatalf("kept %d setups, want %d", len(kept), len(statuses))
		}
		for i, s := range kept {
			if s.Status != statuses[i] {
				t.Errorf("offered from %s, row %d has outcome %s, want %s", offered[rotation].Status, i, s.Status, statuses[i])
			}
		}
	}
}

func TestOutcomeRankCoversEveryStatusInOrder(t *testing.T) {
	statuses := fit.AllStatuses()
	if len(statuses) == 0 {
		t.Fatal("no fit statuses")
	}
	for i, status := range statuses {
		if got := outcomeRank(status); got != i {
			t.Errorf("outcomeRank(%s) = %d, want %d", status, got, i)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("outcomeRank accepted an invalid status")
		}
	}()
	outcomeRank("nonsense")
}

// TestBRPMissColumnsFollowTheOutcome holds each miss column to the outcome
// that gives it a value, whatever a hand-written setup stores in the miss
// fields that outcome does not report.
func TestBRPMissColumnsFollowTheOutcome(t *testing.T) {
	order := comparisonOrderKeys(t)
	t.Run("a height-out-of-range angle miss is missing, not 0", func(t *testing.T) {
		// Grouping on the column puts missing and 0 in different groups.
		heightOut, reached := plainSetup("height out"), plainSetup("reached")
		heightOut.Status = fit.StatusHeightOutOfRange
		heightOut.BRPAngleMissDeg = 4 // not reported for this outcome
		selection, err := clause.NewTable(func(a, b *compare.Setup) int { return 0 }).Select(clause.Query[compare.Setup]{
			Grouping: []clause.Column[compare.Setup]{mustSetupColumn(brpAngleMissMagnitudeColumn)},
		})
		if err != nil {
			t.Fatalf("Select: %v", err)
		}
		selection.Add(&heightOut)
		selection.Add(&reached)
		if got := len(selection.Finish()); got != 2 {
			t.Fatalf("kept %d groups, want the missing angle miss apart from a miss of 0", got)
		}
	})
	t.Run("a height-out-of-range angle miss is ignored in the order", func(t *testing.T) {
		better, worse := plainSetup("better"), plainSetup("worse")
		better.Status, worse.Status = fit.StatusHeightOutOfRange, fit.StatusHeightOutOfRange
		better.BRPAngleMissDeg, worse.BRPAngleMissDeg = 9, 1
		better.BRPHeightMissMm, worse.BRPHeightMissMm = 2, 5
		assertBestOfPair(t, order, better, worse)
	})
	t.Run("a rear-limit height miss is 0", func(t *testing.T) {
		better, worse := plainSetup("better"), plainSetup("worse")
		better.Status, worse.Status = fit.StatusRearLimit, fit.StatusRearLimit
		better.BRPAngleMissDeg, worse.BRPAngleMissDeg = 2, 2
		better.BRPHeightMissMm, worse.BRPHeightMissMm = 50, 0 // not reported for this outcome
		better.GripMissRatio, worse.GripMissRatio = 0.2, 0.5
		assertBestOfPair(t, order, better, worse)
	})
	for _, status := range []fit.Status{fit.StatusReached, fit.StatusHandsOutOfRange} {
		t.Run(string(status)+" has a miss of 0 on both keys", func(t *testing.T) {
			better, worse := plainSetup("better"), plainSetup("worse")
			better.Status, worse.Status = status, status
			better.BRPAngleMissDeg, worse.BRPAngleMissDeg = pose.Deg(5), 0 // not reported for this outcome
			better.BRPHeightMissMm, worse.BRPHeightMissMm = 7, 0
			better.GripMissRatio, worse.GripMissRatio = 0.2, 0.5
			assertBestOfPair(t, order, better, worse)
		})
	}
}

func TestCompareSetupGroupsAreFrameSizeForkOffsetAndSag(t *testing.T) {
	base := plainSetup("base")
	cases := []struct {
		name string
		edit func(*compare.Setup)
	}{
		{"frame", func(s *compare.Setup) { s.FrameID = "other frame" }},
		{"size", func(s *compare.Setup) { s.SizeName = "L" }},
		{"fork", func(s *compare.Setup) { s.ForkEntryID = "other fork" }},
		{"offset", func(s *compare.Setup) { s.ForkOffsetMm = 51 }},
		{"sag", func(s *compare.Setup) { s.SagPercent = 20 }},
	}
	for _, tc := range cases {
		t.Run(tc.name+" separates groups", func(t *testing.T) {
			other := plainSetup("other")
			tc.edit(&other)
			if got := len(selectSetups(t, comparisonOrderKeys(t), 0, 0, base, other)); got != 2 {
				t.Errorf("setups differing only in %s kept %d rows, want 2", tc.name, got)
			}
		})
	}
	t.Run("stem and spacers do not", func(t *testing.T) {
		other := plainSetup("other")
		other.SpacersMm, other.GripMissRatio = 5, 0.4
		other.Stem = testStem("other", 60, other.Stem.Part.AngleDeg())
		if got := len(selectSetups(t, comparisonOrderKeys(t), 0, 0, base, other)); got != 1 {
			t.Errorf("setups of one row kept %d rows, want 1", got)
		}
	})
}

// TestCatalogForkVariantsDifferByOffset checks that no catalog fork has two
// variants with the same offset. A comparison groups a fork's variants by
// fork.offset_mm alone, so two that shared one would merge into a single row.
func TestCatalogForkVariantsDifferByOffset(t *testing.T) {
	hasMultiVariant := false
	for _, fork := range catalog.Forks() {
		if len(fork.Variants) > 1 {
			hasMultiVariant = true
		}
		seen := make(map[float64]bool, len(fork.Variants))
		for _, v := range fork.Variants {
			if seen[v.RakeMm] {
				t.Errorf("catalog fork %q has two variants with offset %v mm", fork.ID, v.RakeMm)
			}
			seen[v.RakeMm] = true
		}
	}
	if !hasMultiVariant {
		t.Error("catalog has no fork with several variants")
	}
}

func TestCompareSetupLimits(t *testing.T) {
	// Frame a has two forks, one of them in two sizes, and frame b has one
	// fork. The best of the four is a's fork 2, then b's fork, then a's
	// fork 1 in size M, then a's fork 1 in size L.
	build := func(frame, fork string, gripMissRatio float64) compare.Setup {
		s := plainSetup(frame + "/" + fork)
		s.FrameID, s.ForkID, s.ForkEntryID, s.GripMissRatio = frame, fork, fork, gripMissRatio
		return s
	}
	otherSize := build("a", "fork 1 size L", 0.95)
	otherSize.ForkID, otherSize.SizeName = "fork 1", "L"
	offered := []compare.Setup{build("a", "fork 1", 0.9), build("b", "fork", 0.5), build("a", "fork 2", 0.1), otherSize}
	ids := func(setups []compare.Setup) []string {
		var out []string
		for _, s := range setups {
			out = append(out, s.Stem.ID)
		}
		return out
	}
	cases := []struct {
		name             string
		topPerFrame, top int
		want             []string
	}{
		{"0 means no limit of either kind", 0, 0, []string{"a/fork 2", "b/fork", "a/fork 1", "a/fork 1 size L"}},
		{"per frame", 1, 0, []string{"a/fork 2", "b/fork"}},
		{"per frame above the count", 3, 0, []string{"a/fork 2", "b/fork", "a/fork 1", "a/fork 1 size L"}},
		{"per frame counts every size and fork of the frame", 2, 0, []string{"a/fork 2", "b/fork", "a/fork 1"}},
		{"overall", 0, 2, []string{"a/fork 2", "b/fork"}},
		{"both", 2, 1, []string{"a/fork 2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ids(selectSetups(t, comparisonOrderKeys(t), tc.topPerFrame, tc.top, offered...)); !slices.Equal(got, tc.want) {
				t.Errorf("limits (%d per frame, %d overall) kept %v, want %v", tc.topPerFrame, tc.top, got, tc.want)
			}
		})
	}
	for _, tc := range []struct {
		name             string
		topPerFrame, top int
		clause           clause.Clause
	}{
		{"negative per-frame limit", -1, 0, clause.PerGroup},
		{"negative overall limit", 0, -1, clause.Limit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newCompareSetupTable().Select(compareSetupClauses(nil, tc.topPerFrame, tc.top))
			if negative, ok := errors.AsType[*clause.NegativeLimitError](err); !ok || negative.Clause != tc.clause {
				t.Errorf("error = %v, want a *clause.NegativeLimitError for the %s", err, tc.clause)
			}
		})
	}
}

func TestResolveSetupOrderAvailability(t *testing.T) {
	noTargetsNoSaddle := queryAvailability{}
	brpOnly := queryAvailability{hasBRPTarget: true, hasSaddle: true}
	gripWithSaddle := queryAvailability{hasGripTarget: true, hasSaddle: true}
	gripNoSaddle := queryAvailability{hasGripTarget: true}

	expectRejected := func(t *testing.T, col string, avail queryAvailability, wantSubstr string) {
		t.Helper()
		var errs document.Errors
		resolveSetupOrder(compareOrderPath, []string{col}, avail, &errs)
		if len(errs) != 1 {
			t.Fatalf("resolveSetupOrder(%q, %+v): got %d errors (%v), want 1", col, avail, len(errs), errs)
		}
		fe := errs[0]
		if fe.Path != "order[0]" {
			t.Errorf("Path = %q, want order[0]", fe.Path)
		}
		if !strings.Contains(fe.Err.Error(), col) || !strings.Contains(fe.Err.Error(), wantSubstr) {
			t.Errorf("Err = %q, want it to mention %q and %q", fe.Err, col, wantSubstr)
		}
	}
	expectAccepted := func(t *testing.T, col string, avail queryAvailability) {
		t.Helper()
		var errs document.Errors
		keys := resolveSetupOrder(compareOrderPath, []string{col}, avail, &errs)
		if len(errs) != 0 || len(keys) != 1 {
			t.Fatalf("resolveSetupOrder(%q, %+v): keys=%d errs=%v, want 1 key and no errors", col, avail, len(keys), errs)
		}
	}

	brpCols := []string{
		brpAngleMissMagnitudeColumn,
		brpHeightMissMagnitudeColumn,
		saddleRoomForwardColumn,
		saddleRoomBackColumn,
		saddleRoomMinColumn,
	}
	gripCols := []string{
		gripMissRatioColumn,
		gripMissDistanceColumn,
	}
	saddleCols := []string{
		seatpostInsertionColumn,
		seatpostExposedColumn,
		railOffsetColumn,
		railPitchColumn,
		railRoomForwardColumn,
		railRoomBackColumn,
		railRoomMinColumn,
		insertionRoomDeeperColumn,
		insertionRoomShallowerColumn,
		insertionRoomMinColumn,
		seatAxisToPostTopColumn,
		brpHeightColumn,
		brpToGripDistanceColumn,
		sitBonesToGripRiseColumn,
	}
	alwaysCols := []string{
		frameIDColumn,
		sizeNameColumn,
		forkIDColumn,
		forkKindColumn,
		forkTravelColumn,
		forkOffsetColumn,
		forkStaticA2cColumn,
		forkDynamicA2cColumn,
		forkSagPercentColumn,
		statusColumn,
		spacersColumn,
		stemIDColumn,
		stemLengthColumn,
		stemAngleMagnitudeColumn,
		stemAngleColumn,
		framePitchColumn,
		headTubeAngleColumn,
		seatTubeAngleColumn,
		wheelbaseColumn,
		trailColumn,
		rearCenterColumn,
		rcWbRatioColumn,
		bbDropColumn,
		bbHeightColumn,
		reachColumn,
		stackColumn,
		effectiveTopTubeColumn,
	}

	covered := make(map[string]bool, len(setupColumns))
	for _, col := range brpCols {
		covered[col] = true
		expectRejected(t, col, gripWithSaddle, "BRP target")
		expectRejected(t, col, noTargetsNoSaddle, "BRP target")
		expectAccepted(t, col, brpOnly)
		expectAccepted(t, col, allQueryFiguresAvailable)
	}
	for _, col := range gripCols {
		covered[col] = true
		expectRejected(t, col, brpOnly, "HandGrip target")
		expectRejected(t, col, noTargetsNoSaddle, "HandGrip target")
		expectAccepted(t, col, gripNoSaddle)
		expectAccepted(t, col, allQueryFiguresAvailable)
	}
	for _, col := range saddleCols {
		covered[col] = true
		expectRejected(t, col, gripNoSaddle, "saddle position")
		expectRejected(t, col, noTargetsNoSaddle, "saddle position")
		expectAccepted(t, col, gripWithSaddle)
		expectAccepted(t, col, brpOnly)
		expectAccepted(t, col, allQueryFiguresAvailable)
	}
	for _, col := range alwaysCols {
		covered[col] = true
		expectAccepted(t, col, noTargetsNoSaddle)
	}

	for _, col := range setupColumns {
		if !covered[col.Name()] {
			t.Errorf("setup column %q is not classified in TestResolveSetupOrderAvailability", col.Name())
		}
	}
}

// parseSetupCondition parses text over every setup column. Building the list
// also fails on a column that a condition could not name.
func parseSetupCondition(text string) (condition.Condition[compare.Setup], error) {
	columns := make([]condition.Column[compare.Setup], len(setupColumns))
	for i, column := range setupColumns {
		columns[i] = column.Column
	}
	return condition.Parse(condition.NewColumns(columns...), text)
}

// TestSetupConditions checks that a condition reads the same figures from a
// setup that its readout reports.
func TestSetupConditions(t *testing.T) {
	fits := plainSetup("short") // 10 mm of spacers under an 80 mm, 6 degree stem
	fits.SaddleRoom = assembly.SaddleRoom{ForwardDeg: 2, BackDeg: 1}
	tooHigh := plainSetup("short")
	tooHigh.Status = fit.StatusHeightOutOfRange
	// A rigid fork, where the setup that fits has a suspension fork.
	tooHigh.ForkTravel = parts.TravelRigid
	tooHigh.ForkDynamicA2cMm = tooHigh.ForkStaticA2cMm
	tooHigh.SagPercent = 0
	for _, tc := range []struct {
		text          string
		fits, tooHigh bool
	}{
		{"status = 'reached'", true, false},
		{"status <> 'reached'", false, true},
		{"status in ('rear_limit', 'height_out_of_range')", false, true},
		{"frame.id = 'frame' and size.name = 'M' and fork.id = 'fork' and stem.id = 'short'", true, true},
		{"fork.kind = 'suspension'", true, false},
		{"fork.travel_mm = 0", false, true},
		{"fork.offset_mm = 44 and fork.static_a2c_mm > fork.dynamic_a2c_mm", true, false},
		{"stem.id = 'long'", false, false},
		{"stem.length_mm between 60 and 80 and stem.angle_deg = 6 and spacers_mm <= 10", true, true},
		{"spacers_mm > stem.length_mm", false, false},
		{"saddle_room_forward_deg > saddle_room_back_deg", true, false},
		// No position reaches the target height, so the saddle has no room to
		// compare, and "not" doesn't turn that into a match.
		{"not saddle_room_forward_deg > saddle_room_back_deg", false, false},
		{"saddle_room_min_deg is null", false, true},
	} {
		parsed, err := parseSetupCondition(tc.text)
		if err != nil {
			t.Errorf("%s: %v", tc.text, err)
			continue
		}
		if got := parsed.Holds(&fits); got != tc.fits {
			t.Errorf("%s: holds for the setup that fits = %v, want %v", tc.text, got, tc.fits)
		}
		if got := parsed.Holds(&tooHigh); got != tc.tooHigh {
			t.Errorf("%s: holds for the height-out-of-range setup = %v, want %v", tc.text, got, tc.tooHigh)
		}
	}
	if _, err := parseSetupCondition("fork.kind = 'air'"); err == nil {
		t.Error(`fork.kind = 'air' succeeded, want unknown value error`)
	} else if mistake, ok := errors.AsType[*condition.Error](err); !ok || mistake.Problem != condition.UnknownValue {
		t.Errorf("fork.kind = 'air': error = %v, want %s", err, condition.UnknownValue)
	}
}

func TestStatusConditionKnowsEveryOutcome(t *testing.T) {
	statuses := fit.AllStatuses()
	if len(statuses) == 0 {
		t.Fatal("no fit statuses")
	}
	for _, status := range statuses {
		if _, err := parseSetupCondition("status = '" + string(status) + "'"); err != nil {
			t.Errorf("status %s: %v", status, err)
		}
	}
	_, err := parseSetupCondition("status = 'rear_limits'")
	if mistake, ok := errors.AsType[*condition.Error](err); !ok || mistake.Problem != condition.UnknownValue {
		t.Errorf("misspelled status: error = %v, want %s", err, condition.UnknownValue)
	}
}

// TestSetupColumnSuggestions holds near matches to slips a person is likely to
// make with the real column names.
func TestSetupColumnSuggestions(t *testing.T) {
	for typed, want := range map[string]string{
		"trail":             "trail_mm",
		"stack":             "stack_mm",
		"reach":             "reach_mm",
		"size":              "size.name",
		"wheelbase":         "wheelbase_mm",
		"spacer_mm":         "spacers_mm",
		"stem_length_mm":    "stem.length_mm",
		"stem.angle":        "stem.angle_deg",
		"head_angle_deg":    "head_tube_angle_deg",
		"frame":             "", // frame.id or frame_pitch_deg
		"grip_miss":         "", // grip_miss_ratio or grip_miss_distance_mm
		"rail_room_rear_mm": "", // back means rear, but forward is spelled as closely
	} {
		_, err := parseSetupCondition(typed + " > 5")
		mistake, ok := errors.AsType[*condition.Error](err)
		if !ok || mistake.Problem != condition.UnknownColumn || mistake.Suggestion != want {
			t.Errorf("%s: error = %v, want %s suggesting %q", typed, err, condition.UnknownColumn, want)
		}
	}
}

// TestSetupColumnsCompareOnlyWithTheirOwnKind tries every pair of number columns
// in a condition. Columns in different units never compare, any two lengths do,
// and columns in degrees or percent compare only within the groups listed here.
func TestSetupColumnsCompareOnlyWithTheirOwnKind(t *testing.T) {
	kinds := map[string]string{
		stemAngleColumn:             "stem",
		stemAngleMagnitudeColumn:    "stem",
		headTubeAngleColumn:         "frame",
		seatTubeAngleColumn:         "frame",
		framePitchColumn:            "pitch",
		railPitchColumn:             "pitch",
		brpAngleMissMagnitudeColumn: "about BB",
		saddleRoomForwardColumn:     "about BB",
		saddleRoomBackColumn:        "about BB",
		saddleRoomMinColumn:         "about BB",
		forkSagPercentColumn:        "sag",
		rcWbRatioColumn:             "share of wheelbase",
		gripMissRatioColumn:         "share of grip oval",
	}
	var numbers []string
	for _, column := range setupColumns {
		if column.readNumber == nil {
			continue
		}
		name := column.Name()
		if strings.HasSuffix(name, "_mm") {
			kinds[name] = "length"
		} else if kinds[name] == "" {
			t.Errorf("column %s has no kind in this test", name)
		}
		numbers = append(numbers, name)
	}
	if len(numbers) != len(kinds) {
		t.Errorf("%d number columns, but kinds for %d", len(numbers), len(kinds))
	}
	for _, left := range numbers {
		for _, right := range numbers {
			_, err := parseSetupCondition(left + " < " + right)
			if kinds[left] == kinds[right] {
				if err != nil {
					t.Errorf("%s < %s: %v", left, right, err)
				}
				continue
			}
			if mistake, ok := errors.AsType[*condition.Error](err); !ok || mistake.Problem != condition.MismatchedQuantities {
				t.Errorf("%s < %s: error = %v, want %s", left, right, err, condition.MismatchedQuantities)
			}
		}
	}
}

func TestSaddleRoomColumnsMissingOnHeightOutOfRangeSortLast(t *testing.T) {
	noOutcomeTable := clause.NewTable(func(*compare.Setup, *compare.Setup) int { return 0 })
	for _, colName := range []string{saddleRoomForwardColumn, saddleRoomBackColumn, saddleRoomMinColumn} {
		for _, tc := range []struct {
			name string
			dir  clause.Direction
		}{
			{"asc", clause.Ascending},
			{"desc", clause.Descending},
		} {
			t.Run(colName+"/"+tc.name, func(t *testing.T) {
				low := plainSetup("low")
				low.ForkID = "low"
				low.SaddleRoom = assembly.SaddleRoom{ForwardDeg: 1, BackDeg: 2}
				high := plainSetup("high")
				high.ForkID = "high"
				high.SaddleRoom = assembly.SaddleRoom{ForwardDeg: 4, BackDeg: 5}
				missing := plainSetup("missing")
				missing.ForkID = "missing"
				missing.Status = fit.StatusHeightOutOfRange
				// Populate a non-zero value to verify height_out_of_range
				// ignores it and treats the column as missing.
				missing.SaddleRoom = assembly.SaddleRoom{ForwardDeg: 99, BackDeg: 99}

				sel, err := noOutcomeTable.Select(clause.Query[compare.Setup]{
					Order: []clause.OrderKey[compare.Setup]{{Column: mustSetupColumn(colName), Direction: tc.dir}},
				})
				if err != nil {
					t.Fatalf("Select: %v", err)
				}
				sel.Add(&missing)
				sel.Add(&low)
				sel.Add(&high)
				got := sel.Finish()
				if len(got) != 3 {
					t.Fatalf("got %d rows, want 3", len(got))
				}
				want := []string{"low", "high", "missing"}
				if tc.dir == clause.Descending {
					want = []string{"high", "low", "missing"}
				}
				for i, s := range got {
					if s.Stem.ID != want[i] {
						t.Errorf("row %d = %q, want %q (full order: %q, %q, %q)", i, s.Stem.ID, want[i], got[0].Stem.ID, got[1].Stem.ID, got[2].Stem.ID)
					}
				}
			})
		}
	}
}
