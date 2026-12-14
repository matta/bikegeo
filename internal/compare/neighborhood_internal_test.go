package compare

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
)

// TestPolarCenterOffsets places offsets about a center chosen so the answers
// are easy to work with sin and cos by hand: BRP straight above BB at 700 mm,
// HandGrip 500 mm straight ahead of BRP.
func TestPolarCenterOffsets(t *testing.T) {
	brp, grip := bounds.UnsafeDynamicPoint(0, 700), bounds.UnsafeDynamicPoint(500, 700)
	n, err := NewFitNeighborhood(DefaultNeighborhoodSpec(1, 10))
	if err != nil {
		t.Fatal(err)
	}
	center, err := newPolarCenter(mustFitTargetInternal(&brp, &grip, assembly.HandsCoupled), n)
	if err != nil {
		t.Fatal(err)
	}
	rad := math.Pi / 180
	near := func(label string, gotX, gotY, wantX, wantY float64) {
		t.Helper()
		if math.Abs(gotX-wantX) > 1e-9 || math.Abs(gotY-wantY) > 1e-9 {
			t.Errorf("%s = (%.9f, %.9f), want (%.9f, %.9f)", label, gotX, gotY, wantX, wantY)
		}
	}
	// A positive saddle angle turns the vertical BB → BRP line toward −X: rearward.
	p := center.brp(1, 0)
	near("BRP at +1°", p.X(), p.Y(), -700*math.Sin(rad), 700*math.Cos(rad))
	p = center.brp(0, 10)
	near("BRP at +10 mm", p.X(), p.Y(), 0, 710)
	p = center.brp(-1, -10)
	near("BRP at −1°, −10 mm", p.X(), p.Y(), 690*math.Sin(rad), 690*math.Cos(rad))
	// A positive hand angle turns the horizontal BRP → HandGrip line upward.
	v := center.handOffset(0, 2)
	near("hand offset at +2°", v.X(), v.Y(), 500*math.Cos(2*rad), 500*math.Sin(2*rad))
	v = center.handOffset(-10, -1)
	near("hand offset at −10 mm, −1°", v.X(), v.Y(), 490*math.Cos(rad), -490*math.Sin(rad))
}

func TestPolarCenterZeroOffsetPreservesExactNominalTarget(t *testing.T) {
	// Non-axis-aligned coordinates where polar round-trip would introduce
	// trigonometric drift.
	brp := bounds.UnsafeDynamicPoint(-216.3, 722.4)
	grip := bounds.UnsafeDynamicPoint(453.8, 743.0)
	n, err := NewFitNeighborhood(DefaultNeighborhoodSpec(1, 10))
	if err != nil {
		t.Fatal(err)
	}
	center, err := newPolarCenter(mustFitTargetInternal(&brp, &grip, assembly.HandsCoupled), n)
	if err != nil {
		t.Fatal(err)
	}
	if got := center.brp(0, 0); got != brp {
		t.Errorf("brp(0, 0) = %v, want exact %v", got, brp)
	}
	wantHand := grip.Sub(brp)
	if got := center.handOffset(0, 0); got != wantHand {
		t.Errorf("handOffset(0, 0) = %v, want exact %v", got, wantHand)
	}
}

func TestPolarCenterRejectsCollapsedDistance(t *testing.T) {
	brp, grip := bounds.UnsafeDynamicPoint(0, 700), bounds.UnsafeDynamicPoint(5, 700)
	n, err := NewFitNeighborhood(DefaultNeighborhoodSpec(1, 10))
	if err != nil {
		t.Fatal(err)
	}
	_, err = newPolarCenter(mustFitTargetInternal(&brp, &grip, assembly.HandsCoupled), n)
	if err == nil || !strings.Contains(err.Error(), "BRP to HandGrip distance") {
		t.Fatalf("newPolarCenter error = %v, want a collapsed hand distance", err)
	}
	// Callers report a rejected fit target as bad input by this field.
	if input, ok := errors.AsType[*bounds.InputError](err); !ok || input.Field != bounds.InputFitTargetGrip {
		t.Errorf("newPolarCenter error = %v, want a bounds.InputError for the HandGrip target", err)
	}
	near := bounds.UnsafeDynamicPoint(0, 8)
	_, err = newPolarCenter(mustFitTargetInternal(&near, &grip, assembly.HandsCoupled), n)
	if err == nil || !strings.Contains(err.Error(), "BB to BRP distance") {
		t.Fatalf("newPolarCenter error = %v, want a collapsed saddle distance", err)
	}
}
