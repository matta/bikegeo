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

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/condition"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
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
	forkKindColumn               = "fork.kind"
	forkTravelColumn             = "fork.travel_mm"
	forkOffsetColumn             = "fork.offset_mm"
	forkStaticA2cColumn          = "fork.static_a2c_mm"
	forkDynamicA2cColumn         = "fork.dynamic_a2c_mm"
	forkSagPercentColumn         = "fork.sag_pct"
	statusColumn                 = "status"
	brpAngleMissMagnitudeColumn  = "brp_angle_miss_magnitude_deg"
	brpHeightMissMagnitudeColumn = "brp_height_miss_magnitude_mm"
	gripMissRatioColumn          = "grip_miss_ratio"
	gripMissDistanceColumn       = "grip_miss_distance_mm"
	spacersColumn                = "spacers_mm"
	stemIDColumn                 = "stem.id"
	stemLengthColumn             = "stem.length_mm"
	stemAngleMagnitudeColumn     = "stem.angle_magnitude_deg"
	stemAngleColumn              = "stem.angle_deg"
	seatpostInsertionColumn      = "seatpost_insertion_mm"
	seatpostExposedColumn        = "seatpost_exposed_mm"
	railOffsetColumn             = "rail_offset_mm"
	railPitchColumn              = "rail_pitch_deg"
	railRoomForwardColumn        = "rail_room_forward_mm"
	railRoomBackColumn           = "rail_room_back_mm"
	railRoomMinColumn            = "rail_room_min_mm"
	insertionRoomDeeperColumn    = "insertion_room_deeper_mm"
	insertionRoomShallowerColumn = "insertion_room_shallower_mm"
	insertionRoomMinColumn       = "insertion_room_min_mm"
	saddleRoomForwardColumn      = "saddle_room_forward_deg"
	saddleRoomBackColumn         = "saddle_room_back_deg"
	saddleRoomMinColumn          = "saddle_room_min_deg"
	framePitchColumn             = "frame_pitch_deg"
	headTubeAngleColumn          = "head_tube_angle_deg"
	seatTubeAngleColumn          = "seat_tube_angle_deg"
	wheelbaseColumn              = "wheelbase_mm"
	trailColumn                  = "trail_mm"
	rearCenterColumn             = "rear_center_mm"
	rcWbRatioColumn              = "rc_wb_ratio_pct"
	bbDropColumn                 = "bb_drop_mm"
	bbHeightColumn               = "bb_height_mm"
	reachColumn                  = "reach_mm"
	stackColumn                  = "stack_mm"
	effectiveTopTubeColumn       = "effective_top_tube_mm"
	seatAxisToPostTopColumn      = "seat_axis_to_post_top_mm"
	brpHeightColumn              = "brp_height_mm"
	brpToGripDistanceColumn      = "brp_to_grip_distance_mm"
	sitBonesToGripRiseColumn     = "sit_bones_to_grip_rise_mm"
)

// The quantities the number columns measure. A condition may compare two columns
// only when they share one, and its error prints both, so each reads as the end
// of "this column measures". All the angles are in degrees, but comparing a stem's
// angle with a head tube's means nothing, so each way of measuring one is its own
// quantity.
const (
	lengthQuantity         condition.Quantity = "length"
	stemAngleQuantity      condition.Quantity = "stem angle"
	frameAngleQuantity     condition.Quantity = "frame angle"
	pitchQuantity          condition.Quantity = "pitch"
	angleAboutBBQuantity   condition.Quantity = "angle about BB"
	sagQuantity            condition.Quantity = "sag"
	gripMissRatioQuantity  condition.Quantity = "grip miss ratio"
	wheelbaseShareQuantity condition.Quantity = "share of wheelbase"
)

// figureRequirements declares which targets or saddle position a query must
// supply for a figure column to exist. A zero value means the column exists on
// every setup.
type figureRequirements struct {
	brpTarget  bool
	gripTarget bool
	saddle     bool
}

// queryAvailability reports which targets and saddle position a query
// supplies, so clauses can reject figures the query cannot compute at parse
// time.
type queryAvailability struct {
	hasBRPTarget  bool
	hasGripTarget bool
	hasSaddle     bool
}

var allQueryFiguresAvailable = queryAvailability{
	hasBRPTarget:  true,
	hasGripTarget: true,
	hasSaddle:     true,
}

func (req figureRequirements) check(name string, avail queryAvailability) string {
	var needs []string
	if req.brpTarget && !avail.hasBRPTarget {
		needs = append(needs, "a BRP target")
	} else if req.saddle && !avail.hasSaddle {
		needs = append(needs, "a saddle position (a BRP target or stated seatpost insertion and rail offset)")
	}
	if req.gripTarget && !avail.hasGripTarget {
		needs = append(needs, "a HandGrip target")
	}
	if len(needs) == 0 {
		return ""
	}
	return fmt.Sprintf("column %q requires %s", name, strings.Join(needs, " and "))
}

// setupColumn pairs a column with its availability requirements and the text
// that explains it in bikegeo compare --help. Keeping the text beside the code
// that reads the value means a column can't be added without one, and a change
// to either is made in sight of the other.
type setupColumn struct {
	condition.Column[compare.Setup]
	requires figureRequirements
	// readNumber is set on numeric columns so tests can inspect the exact
	// value a column reads from a setup alongside its marshaled JSON readout.
	readNumber func(*compare.Setup) (float64, bool)
	// meaning is a phrase, not a sentence: what the number or text is, which
	// way its sign runs, and which outcomes leave it 0 or without a value.
	meaning string
}

// textSetupColumn returns a column of text that every setup has. allowed is as
// in condition.NewTextColumn.
func textSetupColumn(name string, allowed []string, read func(*compare.Setup) string, meaning string) setupColumn {
	return setupColumn{
		Column: condition.NewTextColumn(name, allowed, func(s *compare.Setup) clause.Optional[string] {
			return clause.Present(read(s))
		}),
		meaning: meaning,
	}
}

func numberSetupColumn(name string, quantity condition.Quantity, req figureRequirements, read func(*compare.Setup) (float64, bool), meaning string) setupColumn {
	return setupColumn{
		Column: condition.NewNumberColumn(name, quantity, func(s *compare.Setup) clause.Optional[float64] {
			if value, ok := read(s); ok {
				return clause.Present(value)
			}
			return clause.Missing[float64]()
		}),
		requires:   req,
		readNumber: read,
		meaning:    meaning,
	}
}

func saddleRoomSetupColumn(name string, read func(assembly.SaddleRoom) pose.Deg, meaning string) setupColumn {
	return numberSetupColumn(name, angleAboutBBQuantity, reqBRP, func(s *compare.Setup) (float64, bool) {
		switch s.Status {
		case fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit:
			return float64(read(s.SaddleRoom)), true
		case fit.StatusHeightOutOfRange:
			return 0, false
		}
		panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
	}, meaning)
}

var (
	reqNone   = figureRequirements{}
	reqBRP    = figureRequirements{brpTarget: true, saddle: true}
	reqGrip   = figureRequirements{gripTarget: true}
	reqSaddle = figureRequirements{saddle: true}
)

// The values of fork.kind.
const (
	forkKindRigid      = "rigid"
	forkKindSuspension = "suspension"
)

// setupColumns are all the columns a comparison query may name; any other name
// is an error. The help prints them in this order.
var setupColumns = []setupColumn{
	textSetupColumn(frameIDColumn, nil, func(s *compare.Setup) string { return s.FrameID }, "the frame's catalog ID"),
	textSetupColumn(sizeNameColumn, nil, func(s *compare.Setup) string { return s.SizeName }, "the frame size's name, which sorts as text, so L comes before M"),
	textSetupColumn(forkIDColumn, nil, func(s *compare.Setup) string { return s.ForkEntryID }, "the fork's catalog ID, shared by every configuration of a fork that comes in several, which fork.offset_mm tells apart"),
	textSetupColumn(forkKindColumn, []string{forkKindRigid, forkKindSuspension}, func(s *compare.Setup) string {
		if s.ForkTravel.IsSuspension() {
			return forkKindSuspension
		}
		return forkKindRigid
	}, "rigid or suspension"),
	numberSetupColumn(forkTravelColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.ForkTravel.Mm(), true
	}, "the fork's suspension travel, 0 for a rigid fork"),
	numberSetupColumn(forkOffsetColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.ForkOffsetMm, true
	}, "how far the axle sits in front of the steerer axis, also called rake"),
	numberSetupColumn(forkStaticA2cColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.ForkStaticA2cMm, true
	}, "the fork's axle-to-crown length with no weight on it, before any sag"),
	numberSetupColumn(forkDynamicA2cColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.ForkDynamicA2cMm, true
	}, "the fork's axle-to-crown length at the row's sag, equal to fork.static_a2c_mm for a rigid fork"),
	numberSetupColumn(forkSagPercentColumn, sagQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.SagPercent, true
	}, "the fork's seated sag, 0 for a rigid fork"),
	textSetupColumn(statusColumn, fitStatusNames(), func(s *compare.Setup) string { return string(s.Status) },
		"the fit outcome, one of "+strings.Join(fitStatusNames(), ", ")+"; rows always sort by it first, best first as listed here, so naming it in order changes nothing"),
	// For the reached and hands-out-of-range outcomes the saddle reached
	// the BRP target, so the angle miss is 0. When the height is out of
	// range, no seatpost position reaches the target's height, so there is
	// no angle to miss by, and the figure is missing rather than 0.
	numberSetupColumn(brpAngleMissMagnitudeColumn, angleAboutBBQuantity, reqBRP, func(s *compare.Setup) (float64, bool) {
		switch s.Status {
		case fit.StatusReached, fit.StatusHandsOutOfRange:
			return 0.0, true
		case fit.StatusRearLimit:
			return math.Abs(float64(s.BRPAngleMissDeg)), true
		case fit.StatusHeightOutOfRange:
			return 0, false
		}
		panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
	}, "how far BRP is from its target as an angle about BB, forward or back alike; 0 unless the outcome is rear_limit, and no value when it is height_out_of_range"),
	// A saddle held off the target's angle still sits at the target's
	// height, so a rear limit has no height miss: 0.
	numberSetupColumn(brpHeightMissMagnitudeColumn, lengthQuantity, reqBRP, func(s *compare.Setup) (float64, bool) {
		switch s.Status {
		case fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit:
			return 0.0, true
		case fit.StatusHeightOutOfRange:
			return math.Abs(s.BRPHeightMissMm), true
		}
		panic(fmt.Sprintf("query: invalid fit status %q", s.Status))
	}, "how far BRP is above or below its target; 0 unless the outcome is height_out_of_range"),
	numberSetupColumn(gripMissRatioColumn, gripMissRatioQuantity, reqGrip, func(s *compare.Setup) (float64, bool) {
		return s.GripMissRatio, true
	}, "how far the hands are from the HandGrip target, divided by how far the grip oval reaches in that direction; 0 is the target, 1 is the oval's edge, and more than 1 is out of range"),
	numberSetupColumn(gripMissDistanceColumn, lengthQuantity, reqGrip, func(s *compare.Setup) (float64, bool) {
		return s.GripMissDistanceMm, true
	}, "straight-line distance from the placed HandGrip to its target"),
	numberSetupColumn(spacersColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.SpacersMm, true
	}, "the spacer stack under the stem"),
	textSetupColumn(stemIDColumn, nil, func(s *compare.Setup) string { return s.Stem.ID }, "the stem's catalog ID"),
	numberSetupColumn(stemLengthColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Stem.Part.LengthMm(), true
	}, "the stem's length"),
	numberSetupColumn(stemAngleMagnitudeColumn, stemAngleQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return math.Abs(float64(s.Stem.Part.AngleDeg())), true
	}, "the size of stem.angle_deg, up or down alike"),
	numberSetupColumn(stemAngleColumn, stemAngleQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return float64(s.Stem.Part.AngleDeg()), true
	}, "the stem's angle from perpendicular to the steerer, positive up and negative down"),
	numberSetupColumn(seatpostInsertionColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.PostInsertMm, true
	}, "seatpost depth inside the seat tube below the collar"),
	numberSetupColumn(seatpostExposedColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.PostExposedMm, true
	}, "exposed seatpost shaft above the seat tube collar"),
	numberSetupColumn(railOffsetColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.RailOffsetMm, true
	}, "fore-aft saddle rail clamp offset from rail center, positive with the saddle forward"),
	numberSetupColumn(railPitchColumn, pitchQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return float64(s.RailPitchDeg), true
	}, "dynamic saddle rail angle from horizontal, positive nose-up"),
	numberSetupColumn(railRoomForwardColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.RailRoom.ForwardMm, true
	}, "remaining rail travel to slide the saddle forward"),
	numberSetupColumn(railRoomBackColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.RailRoom.BackMm, true
	}, "remaining rail travel to slide the saddle back"),
	numberSetupColumn(railRoomMinColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.RailRoom.MinMm(), true
	}, "smaller of rail_room_forward_mm and rail_room_back_mm"),
	numberSetupColumn(insertionRoomDeeperColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.InsertionRoom.DeeperMm, true
	}, "remaining seatpost travel deeper into the seat tube"),
	numberSetupColumn(insertionRoomShallowerColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.InsertionRoom.ShallowerMm, true
	}, "remaining seatpost travel shallower out of the seat tube"),
	numberSetupColumn(insertionRoomMinColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.InsertionRoom.MinMm(), true
	}, "smaller of insertion_room_deeper_mm and insertion_room_shallower_mm"),
	saddleRoomSetupColumn(saddleRoomForwardColumn, func(r assembly.SaddleRoom) pose.Deg { return r.ForwardDeg },
		"remaining forward BRP angle room about BB at the target BRP height; 0 when blocked forward on rear_limit, and no value on height_out_of_range"),
	saddleRoomSetupColumn(saddleRoomBackColumn, func(r assembly.SaddleRoom) pose.Deg { return r.BackDeg },
		"remaining rearward BRP angle room about BB at the target BRP height; 0 when blocked rearward on rear_limit, and no value on height_out_of_range"),
	saddleRoomSetupColumn(saddleRoomMinColumn, func(r assembly.SaddleRoom) pose.Deg { return r.MinDeg() },
		"smaller of saddle_room_forward_deg and saddle_room_back_deg; 0 on rear_limit, and no value on height_out_of_range"),
	numberSetupColumn(framePitchColumn, pitchQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return float64(s.Summary.PitchDeg), true
	}, "counter-clockwise frame leveling pitch at BB, positive front-up"),
	numberSetupColumn(headTubeAngleColumn, frameAngleQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return float64(s.Summary.LeveledHeadTubeDeg), true
	}, "dynamic leveled head tube angle from horizontal"),
	numberSetupColumn(seatTubeAngleColumn, frameAngleQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return float64(s.Summary.LeveledSeatTubeDeg), true
	}, "dynamic leveled seat tube angle from horizontal"),
	numberSetupColumn(wheelbaseColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.WheelbaseMm, true
	}, "dynamic horizontal distance between rear and front axles"),
	numberSetupColumn(trailColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.TrailMm, true
	}, "dynamic ground trail, positive when the front tire contact sits behind the steering axis"),
	numberSetupColumn(rearCenterColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.RearCenterMm, true
	}, "dynamic horizontal distance from the rear axle to BB"),
	numberSetupColumn(rcWbRatioColumn, wheelbaseShareQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.RcWbRatioPct, true
	}, "rear_center_mm as a percentage of wheelbase_mm"),
	numberSetupColumn(bbDropColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.LeveledBbDropMm, true
	}, "dynamic vertical drop from the leveled axle line to BB, positive when BB sits below the axles"),
	numberSetupColumn(bbHeightColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.BBHeightMm, true
	}, "dynamic height of BB above the ground"),
	numberSetupColumn(reachColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.LeveledReachMm, true
	}, "dynamic horizontal distance from BB to head tube top"),
	numberSetupColumn(stackColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.LeveledStackMm, true
	}, "dynamic vertical distance from BB to head tube top"),
	numberSetupColumn(effectiveTopTubeColumn, lengthQuantity, reqNone, func(s *compare.Setup) (float64, bool) {
		return s.Summary.EttMm, true
	}, "dynamic horizontal distance at head tube top height from the seat axis to head tube top"),
	numberSetupColumn(seatAxisToPostTopColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.Summary.SeatAxisToPostTopMm, true
	}, "distance from BB along the seat axis to the top of the exposed seatpost shaft"),
	numberSetupColumn(brpHeightColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.Summary.BRPHeightMm, true
	}, "straight-line distance from BB to the placed BRP"),
	numberSetupColumn(brpToGripDistanceColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.Summary.BrpToGripDistMm, true
	}, "straight-line distance from the placed BRP to HandGrip"),
	numberSetupColumn(sitBonesToGripRiseColumn, lengthQuantity, reqSaddle, func(s *compare.Setup) (float64, bool) {
		return s.Summary.SitBonesToGripRiseMm, true
	}, "vertical rise of HandGrip above SitBones, positive when grips sit higher"),
}

// fitStatusNames lists the fit outcomes as queries and readouts write them, best
// first.
func fitStatusNames() []string {
	var names []string
	for _, status := range fit.AllStatuses() {
		names = append(names, string(status))
	}
	return names
}

// lookupSetupColumnEntry returns the setupColumn entry named name, or false
// when no column has that name.
func lookupSetupColumnEntry(name string) (setupColumn, bool) {
	for _, column := range setupColumns {
		if column.Name() == name {
			return column, true
		}
	}
	return setupColumn{}, false
}

// lookupSetupColumn returns the setup column named name, or false when no
// column has that name.
func lookupSetupColumn(name string) (clause.Column[compare.Setup], bool) {
	entry, ok := lookupSetupColumnEntry(name)
	return entry.ClauseColumn(), ok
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
func resolveSetupOrder(path string, entries []string, avail queryAvailability, errs *document.Errors) []clause.OrderKey[compare.Setup] {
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
		column, ok := lookupSetupColumnEntry(name)
		if !ok {
			reject("unknown column %q", name)
			continue
		}
		if msg := column.requires.check(name, avail); msg != "" {
			reject("%s", msg)
			continue
		}
		if named[name] {
			reject("names column %q twice", name)
			continue
		}
		named[name] = true
		keys = append(keys, clause.OrderKey[compare.Setup]{Column: column.ClauseColumn(), Direction: direction})
	}
	return keys
}

// compareSetupClauses builds the comparison's clause query. It keeps the first
// setup under order for each frame, size, fork, offset, and sag, then at most
// perFrame of those for each frame, and at most total overall. A limit of 0 is
// no limit.
func compareSetupClauses(order []clause.OrderKey[compare.Setup], perFrame, total int) clause.Query[compare.Setup] {
	q := clause.Query[compare.Setup]{
		Order: order,
		Grouping: []clause.Column[compare.Setup]{
			mustSetupColumn(frameIDColumn),
			mustSetupColumn(sizeNameColumn),
			mustSetupColumn(forkIDColumn),
			mustSetupColumn(forkOffsetColumn),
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
