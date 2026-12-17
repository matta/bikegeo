package query

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/clausetest"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// This file builds the table every comparison query is defined over, for a
// small catalog written out here, and describes its columns to clausetest,
// whose literal reference sorts the whole table and cuts it. The table shares
// none of the pipeline's logic: it has its own loops over the request's parts,
// its own spacer stacks, its own reading of each figure from a fully placed
// fit.Build, and its own outcome order and miss rules written from the design.
// It shares the physical core (fitting the rear, placing the cockpit, and the
// fit status), which has its own tests.
//
// Every part, target, and setting is written here, and nothing comes from the
// program's catalog or starting queries, so a catalog change never moves
// these tests.

// The frames, sizes, forks, and stems of the brute-force catalog. A twin is
// physically identical to the part it copies, so its rows tie with that
// part's rows on every figure.
const (
	slackFrameID     = "slack"
	slackTwinFrameID = "slack-twin"
	steepFrameID     = "steep"

	mediumSizeName = "M"
	// The small size's seat tube is too short for the seatposts to reach the
	// BRP target's height.
	smallSizeName = "S"
	// A second medium size, physically identical to the first.
	mediumTwinSizeName = "M-twin"

	rigidForkID      = "rigid-483"
	rigidForkEntryID = "rigid-entry"
	rigidTwinForkID  = "rigid-483-twin"
	suspensionForkID = "suspension-534"

	shortStemID     = "stem-70-+6"
	shortTwinStemID = "stem-70-+6-twin"
	longStemID      = "stem-90--6"
)

// The steep frame's published seatpost insertion limit. The slack frame
// publishes none.
const steepMaxPostInsertionMm = 250.0

// The suspension fork's seated sag in the brute-force requests.
const bruteForceSagPercent = 20

// twinParts says whether a brute-force request carries the twin parts.
type twinParts int

const (
	withTwins twinParts = iota
	withoutTwins
)

func mustBruteForceFrame(t testing.TB, dims parts.FrameDimensions) parts.Frame {
	t.Helper()
	frame, err := parts.NewFrame(dims)
	if err != nil {
		t.Fatalf("NewFrame(%+v): %v", dims, err)
	}
	return frame
}

// bruteForceSizes returns a frame's medium and small sizes at the given seat
// tube angle. The medium size's seat tube lets the seatposts reach the BRP
// target's height; the small size's 380 mm seat tube is about 60 mm too short.
// maxPostInsertionMm is the frame's published insertion limit, 0 when it
// publishes none.
func bruteForceSizes(t testing.TB, seatTubeAngleDeg pose.Deg, maxPostInsertionMm float64) []compare.Size {
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12}
	medium := parts.FrameDimensions{
		ReachMm: 460, StackMm: 615, HeadTubeAngleDeg: 69, SeatTubeAngleDeg: seatTubeAngleDeg,
		HeadTubeLengthMm: 115, BbDropMm: 65, ChainstayMm: 435, SeatTubeLengthMm: 480,
		LowerBore: parts.Bore44Pressed, DefaultLowerCup: cup, MaxPostInsertionMm: maxPostInsertionMm,
	}
	small := parts.FrameDimensions{
		ReachMm: 420, StackMm: 595, HeadTubeAngleDeg: 69, SeatTubeAngleDeg: seatTubeAngleDeg,
		HeadTubeLengthMm: 95, BbDropMm: 65, ChainstayMm: 435, SeatTubeLengthMm: 380,
		LowerBore: parts.Bore44Pressed, DefaultLowerCup: cup, MaxPostInsertionMm: maxPostInsertionMm,
	}
	return []compare.Size{
		{Name: mediumSizeName, Frame: mustBruteForceFrame(t, medium)},
		{Name: smallSizeName, Frame: mustBruteForceFrame(t, small)},
	}
}

func bruteForceRigidFork(sagPercent float64) (parts.PhysicalFork, error) {
	return parts.NewRigidFork(483, 47, parts.PhysicalSteererTapered)
}

func bruteForceSuspensionFork(sagPercent float64) (parts.PhysicalFork, error) {
	return parts.NewSuspensionFork(534, 44, parts.Travel120, parts.PhysicalSteererTapered, sagPercent)
}

func mustBruteForceStem(t testing.TB, id string, lengthMm float64, angleDeg pose.Deg) fit.StemOption {
	t.Helper()
	stem, err := parts.NewStem(40, lengthMm, angleDeg)
	if err != nil {
		t.Fatalf("NewStem(%v, %v): %v", lengthMm, angleDeg, err)
	}
	return fit.StemOption{ID: id, Part: stem}
}

// bruteForceRequest is the brute-force catalog under one seatpost: a slack
// frame that publishes no insertion limit and a steep one that does, each in
// two sizes, each with a rigid and a suspension fork, and two stems. With
// twins, a copy of the slack frame, the rigid fork, and the short stem joins
// under a second ID.
//
// The BRP target sits where, on the setback post, the slack frame's saddle
// reaches it and the steep frame's 75.25° seat tube holds the saddle short of
// it at a rear limit. The inline post holds the slack frame on its rigid fork
// at a rear limit too, so the two seatposts give different tables. Both small
// sizes are too short for the target's height. On the slack medium frame some
// spacer stacks and stems put HandGrip inside the grip oval and some outside.
func bruteForceRequest(t testing.TB, seatpost parts.Seatpost, twins twinParts) compare.Request {
	t.Helper()
	forks := []compare.Fork{
		{ID: rigidForkID, EntryID: rigidForkEntryID, Travel: parts.TravelRigid, Build: bruteForceRigidFork},
		{ID: suspensionForkID, EntryID: suspensionForkID, Travel: parts.Travel120, Build: bruteForceSuspensionFork},
	}
	frames := []compare.Frame{
		{ID: slackFrameID, Sizes: bruteForceSizes(t, 73, 0)},
		{ID: steepFrameID, Sizes: bruteForceSizes(t, 75.25, steepMaxPostInsertionMm)},
	}
	stems := []fit.StemOption{
		mustBruteForceStem(t, shortStemID, 70, 6),
		mustBruteForceStem(t, longStemID, 90, -6),
	}
	if twins == withTwins {
		forks = append(forks, compare.Fork{ID: rigidTwinForkID, EntryID: rigidTwinForkID, Travel: parts.TravelRigid, Build: bruteForceRigidFork})
		frames = append(frames, compare.Frame{ID: slackTwinFrameID, Sizes: bruteForceSizes(t, 73, 0)})
		stems = append(stems, mustBruteForceStem(t, shortTwinStemID, 70, 6))
	}
	for i := range frames {
		frames[i].Forks = forks
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm: 32, RailCenterToSitBonesMm: -48, RailToBrpHeightMm: 45,
		SitBonesElevationMm: 10, RailLengthMm: 60,
		NoseXMm: 150, TailXMm: -130,
	})
	if err != nil {
		t.Fatalf("NewSaddle: %v", err)
	}
	// A flat bar whose grips sit 70 mm behind and 45 mm above the clamp.
	handlebar, err := parts.NewHandlebar(bounds.UnsafeDynamicVector(-70, 45))
	if err != nil {
		t.Fatalf("NewHandlebar: %v", err)
	}
	oval, err := fit.NewGripOval(10, 20, 60)
	if err != nil {
		t.Fatalf("NewGripOval: %v", err)
	}
	brp := bounds.UnsafeDynamicPoint(-200, 713)
	grip := bounds.UnsafeDynamicPoint(448, 726)
	target, err := assembly.NewFitTarget(&brp, &grip, assembly.HandsCoupled)
	if err != nil {
		t.Fatalf("NewFitTarget: %v", err)
	}
	return compare.Request{
		Frames:            frames,
		ForkSagPct:        map[string]float64{suspensionForkID: bruteForceSagPercent},
		Wheels:            assembly.WheelSetup{RadiusMm: 372},
		Seatpost:          seatpost,
		Saddle:            saddle,
		SaddleTopPitchDeg: 0,
		UpperStackMm:      11,
		MaxSpacersMm:      20,
		Stems:             stems,
		SpacerStepMm:      10,
		Handlebar:         handlebar,
		GripOval:          oval,
		Target:            target,
	}
}

// setbackSeatpost and inlineSeatpost are the two seatposts the brute-force
// catalog is tested under, one request each. The inline post moves the saddle
// 12 mm forward of the setback one.
func setbackSeatpost(t testing.TB) parts.Seatpost {
	return mustBruteForcePost(t, 12)
}

func inlineSeatpost(t testing.TB) parts.Seatpost {
	return mustBruteForcePost(t, 0)
}

func mustBruteForcePost(t testing.TB, setbackMm float64) parts.Seatpost {
	t.Helper()
	post, err := parts.NewRigidPost(350, 100, 250, setbackMm, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	return post
}

// tableRow is one setup of the table: its parts, and the figures read from
// its fully placed build.
type tableRow struct {
	FrameID, SizeName, ForkID, ForkEntryID, ForkKind, StemID string
	// MaxPostInsertionMm is the frame's published insertion limit, 0 when it
	// publishes none.
	MaxPostInsertionMm float64
	ForkTravelMm       float64
	ForkOffsetMm       float64
	ForkStaticA2cMm    float64
	ForkDynamicA2cMm   float64
	SagPercent         float64
	SpacersMm          float64
	StemLengthMm       float64
	StemAngleDeg       pose.Deg
	Status             fit.Status
	// The signed BRP misses as the build reports them, each 0 where the build
	// reports none.
	BRPAngleMissDeg pose.Deg
	BRPHeightMissMm float64
	GripMissRatio   float64
	Build           *fit.Build
}

// identity names the row's parts and spacer stack, which no other row of a
// table shares.
func (row tableRow) identity() string {
	return fmt.Sprintf("%s/%s/%s@%v%%/%vmm/%s", row.FrameID, row.SizeName, row.ForkID, row.SagPercent, row.SpacersMm, row.StemID)
}

// buildTable returns every setup of req: every size and fork of every frame,
// every spacer stack from 0 to req.MaxSpacersMm in steps of req.SpacerStepMm,
// and every stem, each fitted and fully placed with the slow constructors.
// The tests choose a step that divides the spacer limit exactly.
func buildTable(t testing.TB, req compare.Request) []tableRow {
	t.Helper()
	targetBRP, hasBRP := req.Target.BRP()
	if !hasBRP {
		t.Fatal("a brute-force request needs a BRP target")
	}
	var table []tableRow
	for _, frame := range req.Frames {
		for _, size := range frame.Sizes {
			for _, forkOption := range frame.Forks {
				sagPercent := req.ForkSagPct[forkOption.ID] // a rigid fork has none, so 0
				fork, err := forkOption.Build(sagPercent)
				if err != nil {
					t.Fatalf("%s: building the fork: %v", forkOption.ID, err)
				}
				lowerCup := size.Frame.DefaultLowerCup()
				if forkOption.LowerCup != (parts.LowerCupSetup{}) {
					lowerCup = forkOption.LowerCup
				}
				frameset, err := assembly.MateFrameset(size.Frame, lowerCup, req.UpperStackMm, fork, req.Wheels)
				if err != nil {
					t.Fatalf("%s %s %s: MateFrameset: %v", frame.ID, size.Name, forkOption.ID, err)
				}
				if frameset, err = frameset.WithMaxSpacers(req.MaxSpacersMm); err != nil {
					t.Fatalf("WithMaxSpacers: %v", err)
				}
				rearCockpit, err := assembly.OpenRearCockpit(frameset, req.Seatpost, req.Saddle, req.SaddleTopPitchDeg)
				if err != nil {
					t.Fatalf("OpenRearCockpit: %v", err)
				}
				rear, err := fit.FitRear(rearCockpit, targetBRP)
				if err != nil {
					t.Fatalf("FitRear: %v", err)
				}
				for stack := 0; float64(stack)*req.SpacerStepMm <= req.MaxSpacersMm; stack++ {
					spacersMm := float64(stack) * req.SpacerStepMm
					for _, stem := range req.Stems {
						build, err := rear.AttachAndEvaluate(spacersMm, stem.Part, req.Handlebar, req.Target.Hands(), req.GripOval)
						if err != nil {
							t.Fatalf("AttachAndEvaluate: %v", err)
						}
						placement := build.Placement()
						settings := placement.Settings
						angleMiss, _ := build.BRPAngleMiss()
						heightMiss, _ := build.BRPHeightMiss()
						forkKind := forkKindRigid
						if forkOption.Travel.IsSuspension() {
							forkKind = forkKindSuspension
						}
						table = append(table, tableRow{
							FrameID:            frame.ID,
							SizeName:           size.Name,
							ForkID:             forkOption.ID,
							ForkEntryID:        forkOption.EntryID,
							ForkKind:           forkKind,
							StemID:             stem.ID,
							MaxPostInsertionMm: size.Frame.Dimensions().MaxPostInsertionMm,
							ForkTravelMm:       forkOption.Travel.Mm(),
							ForkOffsetMm:       placement.Frameset.ForkRakeMm,
							ForkStaticA2cMm:    settings.ForkA2cMm,
							ForkDynamicA2cMm:   placement.Frameset.EffectiveA2cMm,
							SagPercent:         settings.SagPct,
							SpacersMm:          settings.SpacersMm,
							StemLengthMm:       settings.StemLengthMm,
							StemAngleDeg:       settings.StemAngleDeg,
							Status:             build.Status(),
							BRPAngleMissDeg:    angleMiss,
							BRPHeightMissMm:    heightMiss,
							GripMissRatio:      build.GripMissRatio(),
							Build:              &build,
						})
					}
				}
			}
		}
	}
	return table
}

// tableOutcomes are the fit outcomes, best first, as the design lists them.
var tableOutcomes = []fit.Status{fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit, fit.StatusHeightOutOfRange}

func tableOutcomePosition(status fit.Status) int {
	position := slices.Index(tableOutcomes, status)
	if position < 0 {
		panic(fmt.Sprintf("unknown fit status %q", status))
	}
	return position
}

// tableReference answers queries on the table literally. Its fixed first key
// is the outcome order above.
var tableReference = clausetest.Reference[tableRow, compare.Setup]{
	First:    func(a, b tableRow) int { return tableOutcomePosition(a.Status) - tableOutcomePosition(b.Status) },
	Identify: tableRow.identity,
}

type (
	tableColumn   = clausetest.Column[tableRow, compare.Setup]
	tableQuery    = clausetest.Query[tableRow, compare.Setup]
	tableOrderKey = clausetest.OrderKey[tableRow, compare.Setup]
)

// maxPostInsertionColumn names a column the tests add to the comparison's own: a
// figure that some rows of one outcome have and others lack.
const maxPostInsertionColumn = "frame.max_post_insertion_mm"

// Each column of the table, read by the reference from a row's figures and by
// the engine from a setup.
var (
	tableFrameID = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Text(row.FrameID) },
		Engine: mustSetupColumn(frameIDColumn),
	}
	tableSizeName = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Text(row.SizeName) },
		Engine: mustSetupColumn(sizeNameColumn),
	}
	tableForkID = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Text(row.ForkEntryID) },
		Engine: mustSetupColumn(forkIDColumn),
	}
	tableForkKind = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Text(row.ForkKind) },
		Engine: mustSetupColumn(forkKindColumn),
	}
	tableForkTravel = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(row.ForkTravelMm) },
		Engine: mustSetupColumn(forkTravelColumn),
	}
	tableForkOffset = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(row.ForkOffsetMm) },
		Engine: mustSetupColumn(forkOffsetColumn),
	}
	tableForkStaticA2c = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(row.ForkStaticA2cMm) },
		Engine: mustSetupColumn(forkStaticA2cColumn),
	}
	tableForkDynamicA2c = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(row.ForkDynamicA2cMm) },
		Engine: mustSetupColumn(forkDynamicA2cColumn),
	}
	tableForkSagPercent = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(row.SagPercent) },
		Engine: mustSetupColumn(forkSagPercentColumn),
	}
	tableBRPAngleMissMagnitude = &tableColumn{
		// The design: the BRP angle miss is 0 when the BRP target is reached
		// or only the hands are out of range, the size of the miss at a rear
		// limit, and missing when the height is out of range.
		Read: func(row tableRow) clausetest.Value {
			switch row.Status {
			case fit.StatusReached, fit.StatusHandsOutOfRange:
				return clausetest.Number(0)
			case fit.StatusRearLimit:
				return clausetest.Number(math.Abs(float64(row.BRPAngleMissDeg)))
			case fit.StatusHeightOutOfRange:
				return clausetest.Missing()
			}
			panic(fmt.Sprintf("unknown fit status %q", row.Status))
		},
		Engine: mustSetupColumn(brpAngleMissMagnitudeColumn),
	}
	tableBRPHeightMissMagnitude = &tableColumn{
		// The design: the BRP height miss is 0 except when the height is out
		// of range, where it is the size of the miss.
		Read: func(row tableRow) clausetest.Value {
			if row.Status == fit.StatusHeightOutOfRange {
				return clausetest.Number(math.Abs(row.BRPHeightMissMm))
			}
			return clausetest.Number(0)
		},
		Engine: mustSetupColumn(brpHeightMissMagnitudeColumn),
	}
	tableGripMissRatio = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(row.GripMissRatio) },
		Engine: mustSetupColumn(gripMissRatioColumn),
	}
	tableSpacers = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(row.SpacersMm) },
		Engine: mustSetupColumn(spacersColumn),
	}
	tableStemID = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Text(row.StemID) },
		Engine: mustSetupColumn(stemIDColumn),
	}
	tableStemLength = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(row.StemLengthMm) },
		Engine: mustSetupColumn(stemLengthColumn),
	}
	tableStemAngleMagnitude = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(math.Abs(float64(row.StemAngleDeg))) },
		Engine: mustSetupColumn(stemAngleMagnitudeColumn),
	}
	tableStemAngle = &tableColumn{
		Read:   func(row tableRow) clausetest.Value { return clausetest.Number(float64(row.StemAngleDeg)) },
		Engine: mustSetupColumn(stemAngleColumn),
	}
	// The reference reads the frame's published limit from the frame; the
	// engine, whose setup doesn't hold it, looks it up by frame ID.
	tableMaxPostInsertion = &tableColumn{
		Read: func(row tableRow) clausetest.Value {
			if row.MaxPostInsertionMm == 0 {
				return clausetest.Missing()
			}
			return clausetest.Number(row.MaxPostInsertionMm)
		},
		Engine: clause.NewNumberColumn(maxPostInsertionColumn, func(s *compare.Setup) clause.Optional[float64] {
			if s.FrameID == steepFrameID {
				return clause.Present(steepMaxPostInsertionMm)
			}
			return clause.Missing[float64]()
		}),
	}
)

// allTableColumns are the columns a random query may name.
var allTableColumns = []*tableColumn{
	tableFrameID, tableSizeName, tableForkID, tableForkKind, tableForkTravel,
	tableForkOffset, tableForkStaticA2c, tableForkDynamicA2c, tableForkSagPercent,
	tableBRPAngleMissMagnitude, tableBRPHeightMissMagnitude, tableGripMissRatio, tableSpacers,
	tableStemID, tableStemLength, tableStemAngleMagnitude, tableStemAngle, tableMaxPostInsertion,
}
