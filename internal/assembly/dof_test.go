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
	va, vb, limited, ok := assembly.SolvePlanar2DoF(sheet, dynPt(7, 540))
	if !ok || limited != nil {
		t.Fatalf("interior: ok=%v limited=%v, want ok=true limited=nil", ok, limited)
	}
	assertNear(t, "interior valA", va, 160, 1e-12)
	assertNear(t, "interior valB", vb, 7, 1e-12)

	// 2. Single-axis edge limited: (30, 540) => valA = 160, valB = 15, limited = [RailOffset].
	va, vb, limited, ok = assembly.SolvePlanar2DoF(sheet, dynPt(30, 540))
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSaddleRailOffset}) {
		t.Fatalf("edge: ok=%v limited=%v, want [RailOffset]", ok, limited)
	}
	assertNear(t, "edge valA", va, 160, 1e-12)
	assertNear(t, "edge valB", vb, 15, 1e-12)

	// 3. Corner limited: (-30, 650) => valA = 100 (min insertion), valB = -15, limited = [Insertion, RailOffset].
	va, vb, limited, ok = assembly.SolvePlanar2DoF(sheet, dynPt(-30, 650))
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset}) {
		t.Fatalf("corner: ok=%v limited=%v, want [Insertion, RailOffset]", ok, limited)
	}
	assertNear(t, "corner valA", va, 100, 1e-12)
	assertNear(t, "corner valB", vb, -15, 1e-12)

	// 4. Unbounded upper axis (+Inf): AxisB in [0, +Inf) reaches arbitrarily far along +X.
	unbounded := sheet
	unbounded.AxisB.Range = mustRange(t, 0, math.Inf(1))
	va, vb, limited, ok = assembly.SolvePlanar2DoF(unbounded, dynPt(250, 550))
	if !ok || limited != nil {
		t.Fatalf("unbounded reachable: ok=%v limited=%v", ok, limited)
	}
	assertNear(t, "unbounded valA", va, 150, 1e-12)
	assertNear(t, "unbounded valB", vb, 250, 1e-12)

	// Unbounded axis still clamps at its finite lower bound (0) when target is negative X.
	_, vb, limited, ok = assembly.SolvePlanar2DoF(unbounded, dynPt(-10, 550))
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSaddleRailOffset}) {
		t.Fatalf("unbounded lower bound: ok=%v limited=%v", ok, limited)
	}
	assertNear(t, "unbounded clamped valB", vb, 0, 1e-12)

	// Unbounded horizontal axis along 180° (where sin(180°) has ~1e-16 round-off)
	// must break height ties by X rather than dividing by trig round-off when
	// AxisA clamps above or below its range.
	unboundedRear := sheet
	unboundedRear.AxisB.Heading = bounds.WorldHeading(bounds.DynamicWorld, 180)
	unboundedRear.AxisB.Range = mustRange(t, 0, math.Inf(1))
	for _, tc := range []struct {
		name    string
		target  pose.Point
		wantA   float64
		wantB   float64
		wantLim []bounds.InputField
	}{
		{
			name:    "above max height",
			target:  dynPt(-10, 650),
			wantA:   100,
			wantB:   10,
			wantLim: []bounds.InputField{bounds.InputSeatpostInsertion},
		},
		{
			name:    "below min height",
			target:  dynPt(-10, 450),
			wantA:   200,
			wantB:   10,
			wantLim: []bounds.InputField{bounds.InputSeatpostInsertion},
		},
		{
			name:    "below min height and ahead of lower bound",
			target:  dynPt(10, 450),
			wantA:   200,
			wantB:   0,
			wantLim: []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset},
		},
	} {
		va, vb, limited, ok = assembly.SolvePlanar2DoF(unboundedRear, tc.target)
		if !ok || !slices.Equal(limited, tc.wantLim) {
			t.Fatalf("unbounded 180° (%s): ok=%v limited=%v, want %v", tc.name, ok, limited, tc.wantLim)
		}
		assertNear(t, tc.name+" valA", va, tc.wantA, 1e-12)
		assertNear(t, tc.name+" valB", vb, tc.wantB, 1e-12)
	}

	// 5. Parallel axes return ok = false.
	parallel := sheet
	parallel.AxisB.Heading = bounds.WorldHeading(bounds.DynamicWorld, 90)
	if _, _, _, ok := assembly.SolvePlanar2DoF(parallel, dynPt(0, 550)); ok {
		t.Error("parallel axes: want ok=false")
	}
}

func TestSolvePlanar2DoFHeightFirstClamping(t *testing.T) {
	// Tilted seat axis (105° = 75° STA, so +1 mm insertion moves down along -75°)
	// + horizontal rail axis (180°, range [-15, 15]).
	// Origin at (0, 500), insertion [100, 200] (Probe 200).
	// At max rearward rail (+15 mm => -15 mm X), matching Y = 550 exactly requires
	// pulling the post out by 50 / sin(75°) = 51.763809 mm (ins = 148.236191 mm),
	// placing X at -15 - 50*cot(75°) = -28.397460 mm with zero vertical miss.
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
	ins, rail, limited, ok := assembly.SolvePlanar2DoF(sheet, target)
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSaddleRailOffset}) {
		t.Fatalf("height-first clamp: ok=%v limited=%v", ok, limited)
	}
	assertNear(t, "rail clamped at +15", rail, 15.0, 1e-12)
	placed := sheet.Origin.
		Add(pose.Along(sheet.AxisA.Heading, ins-200)).
		Add(pose.Along(sheet.AxisB.Heading, rail))
	miss := target.Sub(placed)
	assertNear(t, "height-first |ΔY|", math.Abs(miss.Y()), 0, 1e-12)
	assertNear(t, "height-first |ΔX|", math.Abs(miss.X()), 38.8-(15+50/math.Tan(75*math.Pi/180)), 1e-9)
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
		_, _, _, _ = assembly.SolvePlanar2DoF(sheet, statPt(0, 550))
	})
	badAxis := sheet
	_, otherMint := pose.NewCoordinateSystem("test:other")
	badAxis.AxisA.Heading = otherMint.Heading(-90)
	assertPanics(t, "AxisA outside the target world", func() {
		_, _, _, _ = assembly.SolvePlanar2DoF(badAxis, dynPt(0, 550))
	})
	badProbe := sheet
	badProbe.AxisA.Probe = math.NaN()
	assertPanics(t, "NaN Probe", func() {
		_, _, _, _ = assembly.SolvePlanar2DoF(badProbe, dynPt(0, 550))
	})
}

func TestSolvePlanar2DoFRejectsNonFiniteTargets(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 0),
		AxisA:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 0), Range: mustRange(t, 0, 20)},
		AxisB:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 90), Range: mustRange(t, 0, 20)},
	}
	for _, target := range []pose.Point{dynPt(math.NaN(), 0), dynPt(0, math.Inf(1)), dynPt(math.Inf(-1), 0)} {
		if _, _, _, ok := assembly.SolvePlanar2DoF(sheet, target); ok {
			t.Errorf("accepted non-finite target %v", target)
		}
	}
}

func TestSolvePlanar2DoFReportsBothCornerLimitsWithinTolerance(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 0),
		AxisA:  assembly.LinearDoF{Field: bounds.InputSeatpostInsertion, Heading: bounds.WorldHeading(bounds.DynamicWorld, 0), Range: mustRange(t, 0, 20)},
		AxisB:  assembly.LinearDoF{Field: bounds.InputSaddleRailOffset, Heading: bounds.WorldHeading(bounds.DynamicWorld, 90), Range: mustRange(t, 0, 20)},
	}
	// Height-first projection onto the right edge lands within bound tolerance
	// of the upper corner while the target is 5 mm outside.
	_, _, limited, ok := assembly.SolvePlanar2DoF(sheet, dynPt(25, 20-5e-10))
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
	_, travel, _, ok := assembly.SolvePlanar2DoF(sheet, target)
	if !ok || math.Abs(pose.Along(sheet.AxisB.Heading, travel).Y()-target.Y()) > 1e-9 {
		t.Fatalf("nearly horizontal edge: travel=%v, want target height at 50000 mm", travel)
	}
}

func TestProjectSlideJointRangeExcludingZeroMidpointProbe(t *testing.T) {
	collar, collarMint := pose.NewCoordinateSystem("test:collar_nonzero")
	_, postMint := pose.NewCoordinateSystem("test:post_nonzero")
	_, clampMint := pose.NewCoordinateSystem("test:clamp_nonzero")
	_, saddleMint := pose.NewCoordinateSystem("test:saddle_nonzero")

	insAllowed := mustRange(t, 100, 250)
	railAllowed := mustRange(t, 20, 60)
	insJoint := bounds.NewSlideJoint(
		bounds.InputSeatpostInsertion,
		insAllowed,
		collarMint.Origin(),
		collarMint.Vector(-1, 0),
		0,
		postMint,
	)
	railJoint := bounds.NewSlideJoint(
		bounds.InputSaddleRailOffset,
		railAllowed,
		clampMint.Origin(),
		clampMint.Vector(-1, 0),
		0,
		saddleMint,
	)
	_ = collar

	collarToWorld := collarMint.UnsafeTransform(bounds.DynamicWorld, bounds.UnsafeDynamicPoint(-100, 400), 105)
	clampToWorld := clampMint.UnsafeTransform(bounds.DynamicWorld, bounds.UnsafeDynamicPoint(-150, 700), 5)

	probeIns := insAllowed.Midpoint()
	probeRail := railAllowed.Midpoint()
	axisA := assembly.ProjectSlideJoint(insJoint, probeIns, collarToWorld)
	axisB := assembly.ProjectSlideJoint(railJoint, probeRail, clampToWorld)

	assertNear(t, "AxisA.Probe", axisA.Probe, 175, 0)
	assertNear(t, "AxisB.Probe", axisB.Probe, 40, 0)

	// Origin at (probeIns, probeRail): base origin plus each axis's displacement
	// from 0 to probeVal in DynamicWorld.
	landmarkAt := func(ins, rail float64) pose.Point {
		insPt := pose.Compose(insJoint.TransformAt(ins), collarToWorld).OriginInDst()
		railVec := pose.Compose(railJoint.TransformAt(rail), clampToWorld).OriginInDst().Sub(dynPt(0, 0))
		return insPt.Add(railVec)
	}

	sheet := assembly.Planar2DoF{
		Origin: landmarkAt(probeIns, probeRail),
		AxisA:  axisA,
		AxisB:  axisB,
	}

	// Interior target whose parameters (125, 52) both lie outside 0.
	target := landmarkAt(125, 52)
	gotA, gotB, limited, ok := assembly.SolvePlanar2DoF(sheet, target)
	if !ok || limited != nil {
		t.Fatalf("interior SolvePlanar2DoF: ok=%v limited=%v, want ok=true limited=nil", ok, limited)
	}
	assertNear(t, "interior valA", gotA, 125, 1e-9)
	assertNear(t, "interior valB", gotB, 52, 1e-9)

	// Target past the lower rail bound (20 mm) clamps to valB = 20 while preserving height.
	outside := landmarkAt(160, 5)
	_, clampedB, limited, ok := assembly.SolvePlanar2DoF(sheet, outside)
	if !ok || !slices.Equal(limited, []bounds.InputField{bounds.InputSaddleRailOffset}) {
		t.Fatalf("outside SolvePlanar2DoF: ok=%v limited=%v, want rail offset limit", ok, limited)
	}
	assertNear(t, "clamped valB", clampedB, 20, 1e-9)
}
