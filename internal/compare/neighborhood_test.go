package compare_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/pose"
)

func mustNeighborhood(t *testing.T, spec compare.NeighborhoodSpec) compare.FitNeighborhood {
	t.Helper()
	n, err := compare.NewFitNeighborhood(spec)
	if err != nil {
		t.Fatalf("NewFitNeighborhood(%+v): %v", spec, err)
	}
	return n
}

func degs(values ...float64) []pose.Deg {
	out := make([]pose.Deg, len(values))
	for i, v := range values {
		out[i] = pose.Deg(v)
	}
	return out
}

// TestFitNeighborhoodSamples checks each axis by hand: exact ends, exact 0,
// and even spacing, for symmetric, asymmetric, and single-sample ranges.
func TestFitNeighborhoodSamples(t *testing.T) {
	n := mustNeighborhood(t, compare.NeighborhoodSpec{
		SaddleAngleMinDeg: -1, SaddleAngleMaxDeg: 1, SaddleAngleStepDeg: 0.5,
		SaddleDistanceMinMm: -10, SaddleDistanceMaxMm: 10, SaddleDistanceStepMm: 5,
		HandDistanceMinMm: 0, HandDistanceMaxMm: 0, HandDistanceStepMm: 0,
		HandAngleMinDeg: -1, HandAngleMaxDeg: 2, HandAngleStepDeg: 1,
	})
	if got, want := n.SaddleAngles(), degs(-1, -0.5, 0, 0.5, 1); !slices.Equal(got, want) {
		t.Errorf("SaddleAngles = %v, want %v", got, want)
	}
	if got, want := n.SaddleDistances(), []float64{-10, -5, 0, 5, 10}; !slices.Equal(got, want) {
		t.Errorf("SaddleDistances = %v, want %v", got, want)
	}
	if got, want := n.HandDistances(), []float64{0}; !slices.Equal(got, want) {
		t.Errorf("HandDistances = %v, want %v", got, want)
	}
	if got, want := n.HandAngles(), degs(-1, 0, 1, 2); !slices.Equal(got, want) {
		t.Errorf("HandAngles = %v, want %v", got, want)
	}
	if got, want := n.SaddleCount(), 5*5; got != want {
		t.Errorf("SaddleCount = %d, want %d", got, want)
	}
	if got, want := n.HandCount(), 1*4; got != want {
		t.Errorf("HandCount = %d, want %d", got, want)
	}
	if got, want := n.FitCount(), 25*4; got != want {
		t.Errorf("FitCount = %d, want %d", got, want)
	}
}

// TestFitNeighborhoodInexactSteps checks steps that are not exact binary
// fractions (0.1° and 10/3 mm): the ends and 0 stay exact, and the spacing is
// even to well under a micrometer.
func TestFitNeighborhoodInexactSteps(t *testing.T) {
	n := mustNeighborhood(t, compare.DefaultNeighborhoodSpec(0.1, 10.0/3))
	angles := n.HandAngles()
	if len(angles) != 31 || angles[0] != -1 || angles[30] != 2 || angles[10] != 0 {
		t.Fatalf("HandAngles = %v, want 31 values from −1 to 2 with 0 at index 10", angles)
	}
	for i := 1; i < len(angles); i++ {
		if step := float64(angles[i] - angles[i-1]); math.Abs(step-0.1) > 1e-9 {
			t.Errorf("HandAngles step %d = %v, want 0.1", i, step)
		}
	}
	distances := n.SaddleDistances()
	if got, want := distances, []float64{-10, -20.0 / 3, -10.0 / 3, 0, 10.0 / 3, 20.0 / 3, 10}; len(got) != len(want) {
		t.Fatalf("SaddleDistances = %v, want %v", got, want)
	} else {
		for i := range want {
			if math.Abs(got[i]-want[i]) > 1e-9 {
				t.Errorf("SaddleDistances[%d] = %v, want %v", i, got[i], want[i])
			}
		}
		if got[0] != -10 || got[3] != 0 || got[6] != 10 {
			t.Errorf("SaddleDistances ends and center = %v, %v, %v, want exactly −10, 0, 10", got[0], got[3], got[6])
		}
	}
}

func TestNewFitNeighborhoodRejects(t *testing.T) {
	valid := compare.DefaultNeighborhoodSpec(0.5, 5)
	for _, tc := range []struct {
		name   string
		change func(*compare.NeighborhoodSpec)
		want   string
	}{
		{"NaN bound", func(s *compare.NeighborhoodSpec) { s.SaddleDistanceMinMm = math.NaN() }, "saddle distance range must be finite"},
		{"infinite bound", func(s *compare.NeighborhoodSpec) { s.HandAngleMaxDeg = pose.Deg(math.Inf(1)) }, "hand angle range must be finite"},
		{"min above max", func(s *compare.NeighborhoodSpec) { s.HandDistanceMinMm, s.HandDistanceMaxMm = 5, -5 }, "must contain 0"},
		{"range above 0", func(s *compare.NeighborhoodSpec) { s.SaddleAngleMinDeg = 0.5 }, "must contain 0"},
		{"range below 0", func(s *compare.NeighborhoodSpec) { s.SaddleAngleMinDeg, s.SaddleAngleMaxDeg = -1, -0.5 }, "must contain 0"},
		{"zero step", func(s *compare.NeighborhoodSpec) { s.HandDistanceStepMm = 0 }, "hand distance step must be positive"},
		{"negative step", func(s *compare.NeighborhoodSpec) { s.SaddleAngleStepDeg = -0.5 }, "saddle angle step must be positive"},
		{"NaN step", func(s *compare.NeighborhoodSpec) { s.HandAngleStepDeg = pose.Deg(math.NaN()) }, "hand angle step must be positive"},
		{"step misses min", func(s *compare.NeighborhoodSpec) { s.SaddleDistanceMinMm = -7 }, "does not divide the range minimum"},
		{"step misses max", func(s *compare.NeighborhoodSpec) { s.HandAngleMaxDeg = 1.75 }, "does not divide the range maximum"},
		{"nonzero end rounds to no steps", func(s *compare.NeighborhoodSpec) {
			s.SaddleDistanceMinMm, s.SaddleDistanceMaxMm, s.SaddleDistanceStepMm = -1e-10, 1, 1
		}, "does not divide the range minimum"},
		{"fit count overflows", func(s *compare.NeighborhoodSpec) {
			// 65,536 samples on each axis is cheap to hold, but 65,536⁴ = 2⁶⁴ fits.
			s.SaddleAngleMinDeg, s.SaddleAngleMaxDeg, s.SaddleAngleStepDeg = -32768, 32767, 1
			s.SaddleDistanceMinMm, s.SaddleDistanceMaxMm, s.SaddleDistanceStepMm = -32768, 32767, 1
			s.HandDistanceMinMm, s.HandDistanceMaxMm, s.HandDistanceStepMm = -32768, 32767, 1
			s.HandAngleMinDeg, s.HandAngleMaxDeg, s.HandAngleStepDeg = -32768, 32767, 1
		}, "too many fits"},
		{"single sample with negative step", func(s *compare.NeighborhoodSpec) {
			s.HandDistanceMinMm, s.HandDistanceMaxMm, s.HandDistanceStepMm = 0, 0, -1
		}, "hand distance step must be finite and not negative"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := valid
			tc.change(&spec)
			_, err := compare.NewFitNeighborhood(spec)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("NewFitNeighborhood error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

func dynTarget(brpX, brpY, gripX, gripY float64) assembly.FitTarget {
	brp, grip := dynPt(brpX, brpY), dynPt(gripX, gripY)
	return mustFitTarget(&brp, &grip, assembly.HandsCoupled)
}

// TestTargetBoxScenarios checks the 49 scenarios against shifts worked by
// hand from distinct σ per coordinate: nominal first, then at each multiple
// the 8 single-coordinate shifts and the 16 corners.
func TestTargetBoxScenarios(t *testing.T) {
	nominal := dynTarget(-200, 700, 450, 750)
	sigma := compare.TargetUncertainty{BrpXMm: 3, BrpYMm: 1, GripXMm: 2, GripYMm: 0.5}
	scenarios, err := compare.TargetBoxScenarios(nominal, sigma)
	if err != nil {
		t.Fatal(err)
	}
	if len(scenarios) != 49 {
		t.Fatalf("got %d scenarios, want 49", len(scenarios))
	}
	type shift [4]float64
	shiftOf := func(s assembly.FitTarget) shift {
		brp, _ := s.BRP()
		grip, _ := s.HandGrip()
		return shift{brp.X() + 200, brp.Y() - 700, grip.X() - 450, grip.Y() - 750}
	}
	want := []shift{{}}
	for _, m := range []float64{1, 2} {
		want = append(want,
			shift{3 * m, 0, 0, 0}, shift{-3 * m, 0, 0, 0},
			shift{0, 1 * m, 0, 0}, shift{0, -1 * m, 0, 0},
			shift{0, 0, 2 * m, 0}, shift{0, 0, -2 * m, 0},
			shift{0, 0, 0, 0.5 * m}, shift{0, 0, 0, -0.5 * m},
		)
		for _, bx := range []float64{1, -1} {
			for _, by := range []float64{1, -1} {
				for _, gx := range []float64{1, -1} {
					for _, gy := range []float64{1, -1} {
						want = append(want, shift{3 * m * bx, 1 * m * by, 2 * m * gx, 0.5 * m * gy})
					}
				}
			}
		}
	}
	seen := map[shift]bool{}
	for i, s := range scenarios {
		brp, _ := s.BRP()
		grip, _ := s.HandGrip()
		if brp.CoordinateSystem() != bounds.DynamicWorld || grip.CoordinateSystem() != bounds.DynamicWorld {
			t.Fatalf("scenario %d is not in DynamicWorld", i)
		}
		got := shiftOf(s)
		for c := range got {
			if math.Abs(got[c]-want[i][c]) > 1e-9 {
				t.Fatalf("scenario %d shift = %v, want %v", i, got, want[i])
			}
		}
		rounded := shift{}
		for c := range got {
			rounded[c] = math.Round(got[c] * 1e6)
		}
		if seen[rounded] {
			t.Errorf("scenario %d repeats an earlier shift %v", i, got)
		}
		seen[rounded] = true
	}
}

func TestTargetBoxScenariosRejects(t *testing.T) {
	sigma := compare.TargetUncertainty{BrpXMm: 1, BrpYMm: 1, GripXMm: 1, GripYMm: 1}
	brp := dynPt(-200, 700)
	staticGrip := bounds.UnsafeStaticPoint(450, 750)
	for _, tc := range []struct {
		name    string
		nominal assembly.FitTarget
		sigma   compare.TargetUncertainty
		want    string
	}{
		{"no BRP", mustFitTarget(nil, &brp, assembly.HandsFixed), sigma, "needs a BRP"},
		{"no HandGrip", mustFitTarget(&brp, nil, assembly.HandsNone), sigma, "needs a HandGrip"},
		{"NaN target", dynTarget(math.NaN(), 700, 450, 750), sigma, "BRP fit target must be finite"},
		{"static target", mustFitTarget(&brp, &staticGrip, assembly.HandsFixed), sigma, "HandGrip fit target must be in"},
		{"negative sigma", dynTarget(-200, 700, 450, 750), compare.TargetUncertainty{BrpXMm: -1}, "not negative"},
		{"infinite sigma", dynTarget(-200, 700, 450, 750), compare.TargetUncertainty{GripYMm: math.Inf(1)}, "must be finite"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := compare.TargetBoxScenarios(tc.nominal, tc.sigma)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("TargetBoxScenarios error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

// mustFitTarget builds a FitTarget through NewFitTarget, panicking when the
// combination is rejected, since tests pass only valid combinations.
func mustFitTarget(brp, grip *pose.Point, mode assembly.HandsMode) assembly.FitTarget {
	target, err := assembly.NewFitTarget(brp, grip, mode)
	if err != nil {
		panic(err)
	}
	return target
}
