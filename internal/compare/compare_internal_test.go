package compare

import (
	"math"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
)

func testFittedBuilds(t *testing.T) (better, shared fit.Build, distinct []fit.Build) {
	t.Helper()
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12}
	frame, err := parts.NewFrame(parts.FrameDimensions{
		ReachMm: 470, StackMm: 621, HeadTubeAngleDeg: 69, SeatTubeAngleDeg: 73,
		HeadTubeLengthMm: 120, BbDropMm: 65, ChainstayMm: 435, SeatTubeLengthMm: 521,
		LowerBore: parts.Bore44Pressed, DefaultLowerCup: cup,
	})
	if err != nil {
		t.Fatal(err)
	}
	fork, err := parts.NewRigidFork(495, 44, parts.PhysicalSteererTapered)
	if err != nil {
		t.Fatal(err)
	}
	fs, err := assembly.MateFrameset(frame, cup, 11, fork, assembly.WheelSetup{RadiusMm: 372})
	if err != nil {
		t.Fatal(err)
	}
	post, err := parts.NewRigidPost(350, 100, 250, 12, 30)
	if err != nil {
		t.Fatal(err)
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm: 32, RailCenterToSitBonesMm: -48, RailToBrpHeightMm: 45,
		SitBonesElevationMm: 10, RailLengthMm: 60, NoseXMm: 150, TailXMm: -130,
	})
	if err != nil {
		t.Fatal(err)
	}
	bar, err := parts.NewHandlebar(bounds.UnsafeDynamicVector(-195.0*math.Tan(20.0*math.Pi/180.0), 50.0))
	if err != nil {
		t.Fatal(err)
	}
	rearDoF, err := assembly.OpenRearCockpit(fs, post, saddle, 0)
	if err != nil {
		t.Fatal(err)
	}
	oval := standardOval()
	stem70, err := parts.NewStem(40, 70, 0)
	if err != nil {
		t.Fatal(err)
	}
	stem90, err := parts.NewStem(40, 90, -6)
	if err != nil {
		t.Fatal(err)
	}

	eval := func(brpX, brpY, gripX, gripY, spacers float64, stem parts.Stem) fit.Build {
		rear, err := fit.FitRear(rearDoF, bounds.UnsafeDynamicPoint(brpX, brpY))
		if err != nil {
			t.Fatal(err)
		}
		brp, grip := bounds.UnsafeDynamicPoint(brpX, brpY), bounds.UnsafeDynamicPoint(gripX, gripY)
		b, err := rear.AttachAndEvaluate(spacers, stem, bar, 0, assembly.CoupledToBRP(brp, grip), oval)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	// Place one reachable reference setup so we know its exact BRP and HandGrip.
	probeRear, err := fit.FitRear(rearDoF, bounds.UnsafeDynamicPoint(-200, 710))
	if err != nil {
		t.Fatal(err)
	}
	probe, err := probeRear.AttachAndEvaluate(10, stem70, bar, 0, assembly.FixedHands(bounds.UnsafeDynamicPoint(480, 725)), oval)
	if err != nil {
		t.Fatal(err)
	}
	exactGrip := probe.Placement().Handlebar.HandGrip.Origin()

	better = eval(-200, 710, exactGrip.X(), exactGrip.Y(), 10, stem70)
	shared = eval(-200, 710, exactGrip.X()+4, exactGrip.Y(), 10, stem70)
	outOfRange := eval(-200, 710, exactGrip.X()+40, exactGrip.Y(), 10, stem90)
	rearLim1 := eval(-240, 710, exactGrip.X(), exactGrip.Y(), 10, stem70)
	rearLim2 := eval(-250, 710, exactGrip.X(), exactGrip.Y(), 10, stem70)

	if better.Status() != fit.StatusReached || shared.Status() != fit.StatusReached ||
		outOfRange.Status() != fit.StatusHandsOutOfRange ||
		rearLim1.Status() != fit.StatusRearLimit || rearLim2.Status() != fit.StatusRearLimit {
		t.Fatalf("unexpected fixture statuses: %v, %v, %v, %v, %v",
			better.Status(), shared.Status(), outOfRange.Status(), rearLim1.Status(), rearLim2.Status())
	}
	return better, shared, []fit.Build{better, shared, outOfRange, rearLim1, rearLim2}
}

func TestCompareRowsTieBreaks(t *testing.T) {
	better, shared, _ := testFittedBuilds(t)

	// Build in expected sorted order, then reverse before sorting so every tie-break is exercised.
	expected := []Row{
		{FrameID: "z", sizeIndex: 9, forkIndex: 9, SagPct: 0, Build: better},
		{FrameID: "a", sizeIndex: 0, forkIndex: 0, SagPct: 20, Build: shared},
		{FrameID: "a", sizeIndex: 0, forkIndex: 1, SagPct: 20, Build: shared},
		{FrameID: "a", sizeIndex: 1, forkIndex: 0, SagPct: 20, Build: shared},
		{FrameID: "b", sizeIndex: 0, forkIndex: 0, SagPct: 20, Build: shared},
	}

	rows := slices.Clone(expected)
	slices.Reverse(rows)
	slices.SortFunc(rows, compareRows)

	for i := range expected {
		if rows[i].FrameID != expected[i].FrameID ||
			rows[i].sizeIndex != expected[i].sizeIndex ||
			rows[i].forkIndex != expected[i].forkIndex ||
			rows[i].SagPct != expected[i].SagPct ||
			rows[i].Build.GripR() != expected[i].Build.GripR() {
			t.Fatalf("row %d = %+v, want %+v", i, rows[i], expected[i])
		}
	}
}

// TestCompareRowsIsStrictWeakOrder checks that the row order is a strict
// weak ordering (each row equivalent to itself, swapped arguments flip the
// sign, ordering and equivalence transitive) and that no two rows with
// different frame, size or fork positions are equivalent, so sorting and
// pruning give one deterministic result.
func TestCompareRowsIsStrictWeakOrder(t *testing.T) {
	sign := func(order int) int { return min(max(order, -1), 1) }
	_, _, builds := testFittedBuilds(t)
	var rows []Row
	for _, build := range builds {
		for _, frameID := range []string{"a", "b"} {
			for _, size := range []int{0, 1} {
				for _, fork := range []int{0, 1} {
					rows = append(rows, Row{FrameID: frameID, sizeIndex: size, forkIndex: fork, Build: build})
				}
			}
		}
	}
	for i, a := range rows {
		if compareRows(a, a) != 0 {
			t.Fatalf("row %d: compareRows(x, x) != 0", i)
		}
		for j, b := range rows {
			ab := sign(compareRows(a, b))
			if ab != -sign(compareRows(b, a)) {
				t.Fatalf("rows %d, %d: swapped comparisons do not flip sign", i, j)
			}
			sameBuild := fit.CompareBuilds(a.Build, b.Build) == 0
			samePosition := a.FrameID == b.FrameID && a.sizeIndex == b.sizeIndex && a.forkIndex == b.forkIndex
			if (ab == 0) != (sameBuild && samePosition) {
				t.Fatalf("rows %d, %d: compareRows = %d with equal build rank %v and position %v", i, j, ab, sameBuild, samePosition)
			}
			for k, c := range rows {
				bc := sign(compareRows(b, c))
				if ab == bc && sign(compareRows(a, c)) != ab {
					t.Fatalf("rows %d, %d, %d: order is not transitive", i, j, k)
				}
			}
		}
	}
}
