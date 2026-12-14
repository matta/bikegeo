package assembly_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

func mustRange(t *testing.T, lo, hi float64) bounds.BoundedRange {
	t.Helper()
	r, err := bounds.NewBoundedRange(lo, hi)
	if err != nil {
		t.Fatalf("NewBoundedRange(%v, %v): %v", lo, hi, err)
	}
	return r
}

func TestSolvePlanar2DoFInteriorBoundaryAndUnbounded(t *testing.T) {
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

	// Interior target: (7, 540) => valA = 160, valB = 7.
	va, vb, ok := assembly.SolvePlanar2DoF(sheet, dynPt(7, 540))
	if !ok {
		t.Fatal("interior: ok=false, want true")
	}
	assertNear(t, "interior valA", va, 160, 1e-12)
	assertNear(t, "interior valB", vb, 7, 1e-12)

	// A corner is in the box: (-15, 600) => valA = 100, valB = -15.
	va, vb, ok = assembly.SolvePlanar2DoF(sheet, dynPt(-15, 600))
	if !ok {
		t.Fatal("corner: ok=false, want true")
	}
	assertNear(t, "corner valA", va, 100, 1e-12)
	assertNear(t, "corner valB", vb, -15, 1e-12)

	// Past an edge, past a corner, and past a bound by more than round-off:
	// none is solved.
	for _, target := range []pose.Point{dynPt(30, 540), dynPt(-30, 650), dynPt(15+1e-6, 540)} {
		if _, _, ok := assembly.SolvePlanar2DoF(sheet, target); ok {
			t.Errorf("target (%v, %v) outside the box: ok=true, want false", target.X(), target.Y())
		}
	}

	// Unbounded upper axis (+Inf): AxisB in [0, +Inf) reaches arbitrarily far along +X.
	unbounded := sheet
	unbounded.AxisB.Range = mustRange(t, 0, math.Inf(1))
	va, vb, ok = assembly.SolvePlanar2DoF(unbounded, dynPt(250, 550))
	if !ok {
		t.Fatal("unbounded reachable: ok=false")
	}
	assertNear(t, "unbounded valA", va, 150, 1e-12)
	assertNear(t, "unbounded valB", vb, 250, 1e-12)
	if _, _, ok := assembly.SolvePlanar2DoF(unbounded, dynPt(-10, 550)); ok {
		t.Error("unbounded axis below its finite bound: ok=true, want false")
	}

	// Parallel axes return ok = false.
	parallel := sheet
	parallel.AxisB.Heading = bounds.WorldHeading(bounds.DynamicWorld, 90)
	if _, _, ok := assembly.SolvePlanar2DoF(parallel, dynPt(0, 550)); ok {
		t.Error("parallel axes: want ok=false")
	}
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
		_, _, _ = assembly.SolvePlanar2DoF(sheet, statPt(0, 550))
	})
	badAxis := sheet
	_, otherMint := pose.NewCoordinateSystem("test:other")
	badAxis.AxisA.Heading = otherMint.Heading(-90)
	assertPanics(t, "AxisA outside the target world", func() {
		_, _, _ = assembly.SolvePlanar2DoF(badAxis, dynPt(0, 550))
	})
	badProbe := sheet
	badProbe.AxisA.Probe = math.NaN()
	assertPanics(t, "NaN Probe", func() {
		_, _, _ = assembly.SolvePlanar2DoF(badProbe, dynPt(0, 550))
	})
}

func TestSolvePlanar2DoFRejectsNonFiniteTargets(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 0),
		AxisA:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 0), Range: mustRange(t, 0, 20)},
		AxisB:  assembly.LinearDoF{Heading: bounds.WorldHeading(bounds.DynamicWorld, 90), Range: mustRange(t, 0, 20)},
	}
	for _, target := range []pose.Point{dynPt(math.NaN(), 0), dynPt(0, math.Inf(1)), dynPt(math.Inf(-1), 0)} {
		if _, _, ok := assembly.SolvePlanar2DoF(sheet, target); ok {
			t.Errorf("accepted non-finite target %v", target)
		}
	}
}

func TestSolvePlanar2DoFAcceptsRoundOffPastABound(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: dynPt(0, 0),
		AxisA:  assembly.LinearDoF{Field: bounds.InputSeatpostInsertion, Heading: bounds.WorldHeading(bounds.DynamicWorld, 0), Range: mustRange(t, 0, 20)},
		AxisB:  assembly.LinearDoF{Field: bounds.InputSaddleRailOffset, Heading: bounds.WorldHeading(bounds.DynamicWorld, 90), Range: mustRange(t, 0, 20)},
	}
	// Half a nanometer past the corner is round-off, so the corner is reached.
	valA, valB, ok := assembly.SolvePlanar2DoF(sheet, dynPt(20+5e-10, 20+5e-10))
	if !ok {
		t.Fatal("round-off past the corner: ok=false, want true")
	}
	assertNear(t, "valA at its bound", valA, 20, 0)
	assertNear(t, "valB at its bound", valB, 20, 0)
}

func TestProjectSlideJointRangeExcludingZeroMidpointProbe(t *testing.T) {
	_, collarMint := pose.NewCoordinateSystem("test:collar_nonzero")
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
	gotA, gotB, ok := assembly.SolvePlanar2DoF(sheet, target)
	if !ok {
		t.Fatal("interior SolvePlanar2DoF: ok=false, want true")
	}
	assertNear(t, "interior valA", gotA, 125, 1e-9)
	assertNear(t, "interior valB", gotB, 52, 1e-9)

	// A target past the lower rail bound (20 mm) is not solved.
	if _, _, ok := assembly.SolvePlanar2DoF(sheet, landmarkAt(160, 5)); ok {
		t.Error("outside SolvePlanar2DoF: ok=true, want false")
	}
}
