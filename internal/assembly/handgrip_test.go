package assembly_test

import (
	"errors"
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
)

// handGripLineToleranceMm bounds how far HandGripLine may sit from AttachFront's
// HandGrip. The two differ only by floating-point round-off: the line adds
// the stack at the end, while AttachFront composes it into the chain of
// transforms. That round-off is near 1e-13 mm on the catalog; a nanometer is
// far above it and far below any change of fit, so a wrong spacer direction
// or zero-spacer grip fails by millimeters.
const handGripLineToleranceMm = 1e-9

// lineParitySag is the seated sag given every suspension fork, so the line is
// checked on a sagged frameset rather than only a static one.
const lineParitySag = 20.0

// TestHandGripLineMatchesAttachFront holds HandGripLine to AttachFront's
// HandGrip for every catalog frame, size, fork option, and stem, at no
// spacers, an interior stack, and the steerer's limit.
func TestHandGripLineMatchesAttachFront(t *testing.T) {
	bar := catalog.DefaultHandlebar().Part
	saddle := catalog.DefaultSaddle().Part
	posts := catalog.Seatposts()
	stems := catalog.StemOptions()
	wheels := assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm()}
	cases, worst := 0, 0.0
	for _, f := range catalog.Frames() {
		for _, s := range f.Sizes {
			installed, err := f.InstalledFrame(s)
			if err != nil {
				t.Fatalf("%s/%s InstalledFrame: %v", f.ID, s.Name, err)
			}
			for _, opt := range f.ForkOptions() {
				sag := 0.0
				if opt.Fork.Travel.IsSuspension() {
					sag = lineParitySag
				}
				fork, err := opt.PhysicalFork(sag)
				if err != nil {
					t.Fatalf("%s/%s %s PhysicalFork: %v", f.ID, s.Name, opt.ID(), err)
				}
				fs, err := assembly.MateFrameset(installed, opt.LowerCup, catalog.UpperHeadsetStackMm(), fork, wheels)
				if err != nil {
					t.Fatalf("%s/%s %s MateFrameset: %v", f.ID, s.Name, opt.ID(), err)
				}
				seated := seatAnyPost(t, fs, posts, saddle)
				maxSpacers := fs.Steerer().AllowedSpacers().Max()
				stacks := []float64{0, maxSpacers / 3, maxSpacers}
				for _, stem := range stems {
					line, err := fs.HandGripLine(stem.Part, bar)
					if err != nil {
						t.Fatalf("%s/%s %s stem %s HandGripLine: %v", f.ID, s.Name, opt.ID(), stem.ID, err)
					}
					for _, spacers := range stacks {
						build, err := seated.AttachFront(spacers, stem.Part, bar)
						if err != nil {
							t.Fatalf("%s/%s %s stem %s on %v mm AttachFront: %v", f.ID, s.Name, opt.ID(), stem.ID, spacers, err)
						}
						got, err := line.HandGrip(spacers)
						if err != nil {
							t.Fatalf("%s/%s %s stem %s on %v mm HandGrip: %v", f.ID, s.Name, opt.ID(), stem.ID, spacers, err)
						}
						want := build.DynamicHandlebar().HandGrip.Origin()
						d := got.DistanceTo(want)
						worst = math.Max(worst, d)
						if d > handGripLineToleranceMm {
							t.Fatalf("%s/%s %s stem %s on %v mm: line HandGrip (%v, %v), AttachFront (%v, %v), %g mm apart",
								f.ID, s.Name, opt.ID(), stem.ID, spacers, got.X(), got.Y(), want.X(), want.Y(), d)
						}
						cases++
					}
				}
			}
		}
	}
	if cases == 0 {
		t.Fatal("the catalog yielded no cases")
	}
	t.Logf("%d cases, worst difference %g mm", cases, worst)
}

// seatAnyPost clamps the first catalog seatpost that fits fs, anywhere in its
// travel: HandGrip doesn't depend on the rear, so any legal seat serves.
func seatAnyPost(t *testing.T, fs *assembly.Frameset, posts []catalog.Seatpost, saddle parts.Saddle) *assembly.SeatedFrameset {
	t.Helper()
	var errs []error
	for _, post := range posts {
		rear, err := assembly.OpenRearCockpit(fs, post.Part, saddle, 0)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		sheet := rear.Planar2DoF()
		seated, err := rear.Clamp(sheet.AxisA.Probe, sheet.AxisB.Probe)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		return seated
	}
	t.Fatalf("no catalog seatpost fits: %v", errors.Join(errs...))
	return nil
}

// TestHandGripLineRejectsIllegalStacks checks that the line rejects a stack the
// steerer doesn't allow with the same spacer input error AttachFront gives.
func TestHandGripLineRejectsIllegalStacks(t *testing.T) {
	fs := mustFenrirFrameset(t)
	bar := catalog.DefaultHandlebar().Part
	stem, err := parts.NewStem(40, 60, -6)
	if err != nil {
		t.Fatal(err)
	}
	line, err := fs.HandGripLine(stem, bar)
	if err != nil {
		t.Fatal(err)
	}
	maxSpacers := fs.Steerer().AllowedSpacers().Max()
	if _, err := line.HandGrip(maxSpacers); err != nil {
		t.Fatalf("HandGrip at the %v mm limit: %v", maxSpacers, err)
	}
	seated := seatAnyPost(t, fs, catalog.Seatposts(), catalog.DefaultSaddle().Part)
	for _, spacers := range []float64{-1, maxSpacers + 1, math.NaN()} {
		_, err := line.HandGrip(spacers)
		inputErr, ok := errors.AsType[*bounds.InputError](err)
		if !ok || inputErr.Field != bounds.InputStemSpacers {
			t.Errorf("HandGrip(%v) error = %v, want an input error on %s", spacers, err, bounds.InputStemSpacers)
			continue
		}
		_, attachErr := seated.AttachFront(spacers, stem, bar)
		if attachErr == nil || attachErr.Error() != err.Error() {
			t.Errorf("HandGrip(%v) error %q, AttachFront error %v; want the same", spacers, err, attachErr)
		}
	}
}

// mustFenrirFrameset mates the Fenrir size L with a sagged suspension fork.
func mustFenrirFrameset(t *testing.T) *assembly.Frameset {
	t.Helper()
	frame, err := parts.NewFrame(fenrirSizeLDims())
	if err != nil {
		t.Fatal(err)
	}
	fork, err := parts.NewSuspensionFork(530, 44, parts.Travel120, parts.PhysicalSteererTapered, 20)
	if err != nil {
		t.Fatal(err)
	}
	fs, err := assembly.MateFrameset(frame, fenrirEc44Cup(), catalog.UpperHeadsetStackMm(), fork, fenrirWheels())
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func TestHandGripLinePanicsWhenUninitialized(t *testing.T) {
	assertPanics(t, "zero HandGripLine", func() { _, _ = assembly.HandGripLine{}.HandGrip(0) })
	fs := mustFenrirFrameset(t)
	stem, err := parts.NewStem(40, 60, -6)
	if err != nil {
		t.Fatal(err)
	}
	assertPanics(t, "invalid Handlebar", func() { _, _ = fs.HandGripLine(stem, parts.Handlebar{}) })
}
