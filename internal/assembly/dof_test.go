package assembly_test

import (
	"math"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

func mustRange(t *testing.T, lo, hi float64) bounds.BoundedRange {
	t.Helper()
	r, err := bounds.NewBoundedRange(lo, hi, "min", "max")
	if err != nil {
		t.Fatalf("NewBoundedRange(%v, %v): %v", lo, hi, err)
	}
	return r
}

func TestSolvePlanar2DoFInteriorEdgeCornerAndUnbounded(t *testing.T) {
	// Orthogonal axes in DynamicWorld: AxisA along -Y (-90°, range [100, 200], Probe 200),
	// AxisB along +X (0°, range [-15, 15], Probe 0), Origin = (0, 500).
	// Parameter (valA, valB) maps to (valB, 500 + (200 - valA)).
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 500),
		AxisA: assembly.LinearDoF{
			Field:   bounds.InputSeatpostInsertion,
			Heading: bounds.WorldHeading(bounds.DynamicWorld, -90),
			Range:   mustRange(t, 100, 200),
			Probe:   200,
		},
		AxisB: assembly.LinearDoF{
			Field:   bounds.InputSaddleRailOffset,
			Heading: bounds.WorldHeading(bounds.DynamicWorld, 0),
			Range:   mustRange(t, -15, 15),
			Probe:   0,
		},
	}

	// 1. Interior reachable target: (7, 540) => valA = 160, valB = 7, limited = nil.
	va, vb, limited, ok := assembly.SolvePlanar2DoF(sheet, dynPt(7, 540), assembly.PriorityNearest)
	if !ok || limited != nil {
		t.Fatalf("interior: ok=%v limited=%v, want ok=true limited=nil", ok, limited)
	}
	assertNear(t, "interior valA", va, 160, 1e-12)
	assertNear(t, "interior valB", vb, 7, 1e-12)

	// 2. Single-axis edge limited: (30, 540) => valA = 160, valB = 15, limited = [RailOffset].
	va, vb, limited, ok = assembly.SolvePlanar2DoF(sheet, dynPt(30, 540), assembly.PriorityNearest)
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSaddleRailOffset}) {
		t.Fatalf("edge: ok=%v limited=%v, want [RailOffset]", ok, limited)
	}
	assertNear(t, "edge valA", va, 160, 1e-12)
	assertNear(t, "edge valB", vb, 15, 1e-12)

	// 3. Corner limited: (-30, 650) => valA = 100 (min insertion), valB = -15, limited = [Insertion, RailOffset].
	va, vb, limited, ok = assembly.SolvePlanar2DoF(sheet, dynPt(-30, 650), assembly.PriorityNearest)
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset}) {
		t.Fatalf("corner: ok=%v limited=%v, want [Insertion, RailOffset]", ok, limited)
	}
	assertNear(t, "corner valA", va, 100, 1e-12)
	assertNear(t, "corner valB", vb, -15, 1e-12)

	// 4. Unbounded upper axis (+Inf): AxisB in [0, +Inf) reaches arbitrarily far along +X.
	unbounded := sheet
	unbounded.AxisB.Range = mustRange(t, 0, math.Inf(1))
	va, vb, limited, ok = assembly.SolvePlanar2DoF(unbounded, dynPt(250, 550), assembly.PriorityNearest)
	if !ok || limited != nil {
		t.Fatalf("unbounded reachable: ok=%v limited=%v", ok, limited)
	}
	assertNear(t, "unbounded valA", va, 150, 1e-12)
	assertNear(t, "unbounded valB", vb, 250, 1e-12)

	// Unbounded axis still clamps at its finite lower bound (0) when target is negative X.
	_, vb, limited, ok = assembly.SolvePlanar2DoF(unbounded, dynPt(-10, 550), assembly.PriorityNearest)
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSaddleRailOffset}) {
		t.Fatalf("unbounded lower bound: ok=%v limited=%v", ok, limited)
	}
	assertNear(t, "unbounded clamped valB", vb, 0, 1e-12)

	// 5. Parallel axes return ok = false.
	parallel := sheet
	parallel.AxisB.Heading = bounds.WorldHeading(bounds.DynamicWorld, 90)
	if _, _, _, ok := assembly.SolvePlanar2DoF(parallel, dynPt(0, 550), assembly.PriorityNearest); ok {
		t.Error("parallel axes: want ok=false")
	}
}

func TestSolvePlanar2DoFBRPGateClipping(t *testing.T) {
	// Tilted seat axis (105° = 75° STA, so +1 mm insertion moves down along -75°)
	// + horizontal rail axis (180°, range [-15, 15]).
	// Origin at (0, 500), insertion [100, 200] (Probe 200).
	// At max rearward rail (+15 mm => -15 mm X), pulling the post out along 105°
	// moves rearward (-cos 75° = -0.2588 per mm) and upward (+sin 75° = +0.9659 per mm).
	// Pick a target just past the rearward rail bound at Y = 550:
	//   Exact Y = 550 on the +15 rail edge lies at X = -15 - 50*cot(75°) = -28.397 mm.
	//   Set target at (-39.0, 550.0): exact Y misses X by 10.6 mm (outside ±10 mm BRP X gate!),
	//   while raising Y by +2 mm (inside ±2 mm BRP Y gate) moves X further rearward by -0.536 mm
	//   to -28.933 mm -> |ΔX| = 10.067 (still outside); pick target (-38.8, 550.0):
	//   - At exact Y=550: |ΔY| = 0, |ΔX| = 10.403 mm (fails X gate!)
	//   - Raising Y to 551.8: |ΔY| = 1.8 <= 2.0, X = -28.880 -> |ΔX| = 9.920 <= 10.0 (PASSES BRP gate!)
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 500),
		AxisA: assembly.LinearDoF{
			Field:   bounds.InputSeatpostInsertion,
			Heading: bounds.WorldHeading(bounds.DynamicWorld, -75),
			Range:   mustRange(t, 100, 200),
			Probe:   200,
		},
		AxisB: assembly.LinearDoF{
			Field:   bounds.InputSaddleRailOffset,
			Heading: bounds.WorldHeading(bounds.DynamicWorld, 180),
			Range:   mustRange(t, -15, 15),
			Probe:   0,
		},
	}

	target := dynPt(-38.8, 550.0)
	ins, rail, limited, ok := assembly.SolvePlanar2DoF(sheet, target, assembly.PriorityBRPGate)
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSaddleRailOffset}) {
		t.Fatalf("BRP gate clip: ok=%v limited=%v", ok, limited)
	}
	assertNear(t, "rail clamped at +15", rail, 15.0, 1e-12)
	// Evaluate placed point from solved (ins, rail).
	placed := sheet.Origin.
		Add(pose.Along(sheet.AxisA.Heading, ins-200)).
		Add(pose.Along(sheet.AxisB.Heading, rail))
	miss := target.Sub(placed)
	if !near(miss.Y(), 0, assembly.FitGateBrpYMm+1e-9) || !near(miss.X(), 0, assembly.FitGateBrpXMm+1e-9) {
		t.Fatalf("expected PriorityBRPGate to clip into gate, got miss = (%.4f, %.4f)", miss.X(), miss.Y())
	}
	// Verify it traded the minimum Y needed to bring |ΔX| just to 10.0 mm.
	assertNear(t, "clipped |ΔX|", math.Abs(miss.X()), assembly.FitGateBrpXMm, 1e-6)
}

func TestProjectSlideJoint(t *testing.T) {
	// An insertion-style joint steps along (-1, 0) in a collar system; a collar
	// oriented at 105° in DynamicWorld rotates (-1, 0) to -75° (down the seat
	// tube).
	collar, collarMint := pose.NewCoordinateSystem("test:collar")
	post, postMint := pose.NewCoordinateSystem("test:post")
	_, cradleMint := pose.NewCoordinateSystem("test:cradle")
	insJoint := bounds.NewSlideJoint(
		bounds.InputSeatpostInsertion,
		mustRange(t, 100, 250),
		collarMint.Origin(),
		collarMint.Vector(-1, 0),
		0,
		postMint,
	)
	if insJoint.ParentSystem() != collar || insJoint.ChildSystem() != post {
		t.Fatalf("joint systems = (%s, %s)", insJoint.ParentSystem(), insJoint.ChildSystem())
	}
	collarToWorld := collarMint.UnsafeTransform(bounds.DynamicWorld, bounds.UnsafeDynamicPoint(-100, 400), 105)
	dof := assembly.ProjectSlideJoint(insJoint, 250, collarToWorld)
	if dof.Field != bounds.InputSeatpostInsertion {
		t.Errorf("Field = %q, want %q", dof.Field, bounds.InputSeatpostInsertion)
	}
	if dof.Heading.CoordinateSystem() != bounds.DynamicWorld {
		t.Errorf("Heading system = %s, want %s", dof.Heading.CoordinateSystem(), bounds.DynamicWorld)
	}
	assertNear(t, "projected (-1, 0) heading", float64(dof.Heading.Deg()), -75, 1e-12)
	assertNear(t, "Probe", dof.Probe, 250, 0)
	assertNear(t, "Range.Min", dof.Range.Min(), 100, 0)
	assertNear(t, "Range.Max", dof.Range.Max(), 250, 0)

	// A setback-style joint steps along (0, +1) in the post system; rotating by
	// 105° yields -165° (= 195°).
	setbackJoint := bounds.NewSlideJoint(
		bounds.InputSeatpostSetback,
		mustRange(t, 0, 40),
		postMint.Point(350, 0),
		postMint.Vector(0, 1),
		0,
		cradleMint,
	)
	postToWorld := postMint.UnsafeTransform(bounds.DynamicWorld, bounds.UnsafeDynamicPoint(-100, 400), 105)
	setbackDoF := assembly.ProjectSlideJoint(setbackJoint, 0, postToWorld)
	assertNear(t, "projected (0, 1) heading", float64(setbackDoF.Heading.Deg()), -165, 1e-12)

	// Deterministic panics on zero SlideJoint, non-finite probeVal, and wrong CoordinateSystem.
	assertPanics(t, "zero SlideJoint", func() {
		_ = assembly.ProjectSlideJoint(bounds.SlideJoint{}, 0, collarToWorld)
	})
	assertPanics(t, "NaN probeVal", func() {
		_ = assembly.ProjectSlideJoint(insJoint, math.NaN(), collarToWorld)
	})
	assertPanics(t, "mismatched parent CoordinateSystem", func() {
		_ = assembly.ProjectSlideJoint(insJoint, 200, postToWorld)
	})
}

func TestSolvePlanar2DoFCoordinateSystemPanics(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 500),
		AxisA: assembly.LinearDoF{
			Field:   bounds.InputSeatpostInsertion,
			Heading: bounds.WorldHeading(bounds.DynamicWorld, -90),
			Range:   mustRange(t, 100, 200),
			Probe:   200,
		},
		AxisB: assembly.LinearDoF{
			Field:   bounds.InputSaddleRailOffset,
			Heading: bounds.WorldHeading(bounds.DynamicWorld, 0),
			Range:   mustRange(t, -15, 15),
			Probe:   0,
		},
	}
	assertPanics(t, "target in StaticWorld vs DynamicWorld sheet", func() {
		_, _, _, _ = assembly.SolvePlanar2DoF(sheet, statPt(0, 550), assembly.PriorityNearest)
	})
	badAxis := sheet
	_, otherMint := pose.NewCoordinateSystem("test:other")
	badAxis.AxisA.Heading = otherMint.Heading(-90)
	assertPanics(t, "AxisA outside the target world", func() {
		_, _, _, _ = assembly.SolvePlanar2DoF(badAxis, dynPt(0, 550), assembly.PriorityNearest)
	})
	badProbe := sheet
	badProbe.AxisA.Probe = math.NaN()
	assertPanics(t, "NaN Probe", func() {
		_, _, _, _ = assembly.SolvePlanar2DoF(badProbe, dynPt(0, 550), assembly.PriorityNearest)
	})
}

func TestSolvePlanar2DoFRejectsNonFiniteTargets(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 0),
		AxisA:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 0), Range: mustRange(t, 0, 20)},
		AxisB:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 90), Range: mustRange(t, 0, 20)},
	}
	for _, target := range []pose.Point{dynPt(math.NaN(), 0), dynPt(0, math.Inf(1)), dynPt(math.Inf(-1), 0)} {
		for _, priority := range []assembly.FitPriority{assembly.PriorityNearest, assembly.PriorityBRPGate} {
			if _, _, _, ok := assembly.SolvePlanar2DoF(sheet, target, priority); ok {
				t.Errorf("accepted target %v with priority %v", target, priority)
			}
		}
	}
}

func TestSolvePlanar2DoFNearestReportsBothCornerLimits(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 0),
		AxisA:  assembly.LinearDoF{Field: bounds.InputStemSpacers, Heading: bounds.WorldHeading(bounds.DynamicWorld, 0), Range: mustRange(t, 0, 20)},
		AxisB:  assembly.LinearDoF{Field: bounds.InputStemLength, Heading: bounds.WorldHeading(bounds.DynamicWorld, 90), Range: mustRange(t, 0, 20)},
	}
	// Orthogonal projection onto the right edge lands within the bound
	// tolerance of the upper corner while the target is 5 mm outside.
	_, _, limited, ok := assembly.SolvePlanar2DoF(sheet, dynPt(25, 20-5e-10), assembly.PriorityNearest)
	if !ok || !slices.Equal(limited, []bounds.InputField{sheet.AxisA.Field, sheet.AxisB.Field}) {
		t.Fatalf("near corner: ok=%v limited=%v", ok, limited)
	}
}

func TestSolvePlanar2DoFLongNearlyHorizontalEdge(t *testing.T) {
	// At half travel the landmark exactly matches the target height. The
	// near-horizontal edge gains several bound tolerances over its length.
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 0),
		AxisA:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 90), Range: mustRange(t, 0, 0)},
		AxisB:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 4e-11), Range: mustRange(t, 0, 100000)},
	}
	middle := pose.Along(sheet.AxisB.Heading, 50000)
	target := dynPt(-20, middle.Y())
	_, travel, _, ok := assembly.SolvePlanar2DoF(sheet, target, assembly.PriorityBRPGate)
	if !ok || math.Abs(pose.Along(sheet.AxisB.Heading, travel).Y()-target.Y()) > 1e-9 {
		t.Fatalf("disjoint gate: travel=%v, want target height at 50000 mm", travel)
	}
}

func TestSolvePlanar2DoFGateCornerWithinRoundoff(t *testing.T) {
	// The diagonal passes through (10, 10). The two nominal gate strips
	// miss each other along the edge by more than 1e-9 mm of travel, but
	// (10-0.6e-9, 10-0.6e-9) passes both scoring thresholds.
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 0),
		AxisA:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 90), Range: mustRange(t, 0, 0)},
		AxisB:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 45), Range: mustRange(t, 0, 30)},
	}
	target := dynPt(20, 8-1.2e-9)
	_, travel, _, ok := assembly.SolvePlanar2DoF(sheet, target, assembly.PriorityBRPGate)
	miss := target.Sub(sheet.Origin.Add(pose.Along(sheet.AxisB.Heading, travel)))
	if !ok || math.Abs(miss.X()) > assembly.FitGateBrpXMm+1e-9 || math.Abs(miss.Y()) > assembly.FitGateBrpYMm+1e-9 {
		t.Fatalf("gate corner: miss (%g, %g)", miss.X(), miss.Y())
	}
}
