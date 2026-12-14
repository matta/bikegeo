package assembly_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// AttachFront turns the clamped bar so its DynamicWorld heading is the one
// requested, which swings HandGrip about the bar clamp without changing the
// distance between them.
func TestAttachFrontTurnsBarToRequestedHeading(t *testing.T) {
	frame, err := parts.NewFrame(fenrirSizeLDims())
	if err != nil {
		t.Fatalf("NewFrame: %v", err)
	}
	fork, err := parts.NewSuspensionFork(530.0, 44.0, parts.Travel120, parts.PhysicalSteererTapered, 20.0)
	if err != nil {
		t.Fatalf("NewSuspensionFork: %v", err)
	}
	fs, err := assembly.MateFrameset(frame, fenrirEc44Cup(), catalog.UpperHeadsetStackMm(), fork, fenrirWheels())
	if err != nil {
		t.Fatalf("MateFrameset: %v", err)
	}
	post, err := parts.NewLinkagePost(350.0, 100.0, 250.0, 7.0, 30.0, -4.3, 5.5)
	if err != nil {
		t.Fatalf("NewLinkagePost: %v", err)
	}
	rear, err := assembly.OpenRearCockpit(fs, post, catalog.DefaultSaddle().Part, 0)
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	seated, err := rear.Clamp(150.0, 8.0)
	if err != nil {
		t.Fatalf("rear.Clamp: %v", err)
	}
	stem, err := parts.NewStem(40.0, 60.0, -6.0)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}
	bar := catalog.DefaultHandlebar().Part

	level, err := seated.AttachFront(20.0, stem, bar, 0)
	if err != nil {
		t.Fatalf("AttachFront level: %v", err)
	}
	levelBar := level.Place(bounds.Dynamic).Handlebar
	levelReach := levelBar.BarCenter.Origin().DistanceTo(levelBar.HandGrip.Origin())

	for _, heading := range []pose.Deg{15, -20} {
		build, err := seated.AttachFront(20.0, stem, bar, heading)
		if err != nil {
			t.Fatalf("AttachFront %v°: %v", heading, err)
		}
		if got := build.HandlebarHeadingDeg(); got != heading {
			t.Errorf("HandlebarHeadingDeg = %v, want %v", got, heading)
		}
		placed := build.Place(bounds.Dynamic).Handlebar
		assertNear(t, "dynamic BarCenter heading", float64(placed.BarCenter.HeadingDeg()), float64(heading), 1e-9)
		assertNear(t, "dynamic HandGrip heading", float64(placed.HandGrip.HeadingDeg()), float64(heading), 1e-9)
		assertNear(t, "BarCenter to HandGrip distance", placed.BarCenter.Origin().DistanceTo(placed.HandGrip.Origin()), levelReach, 1e-9)
		if moved := placed.HandGrip.Origin().DistanceTo(levelBar.HandGrip.Origin()); moved < 1 {
			t.Errorf("HandGrip moved %v mm from level at %v°, want a swing about the clamp", moved, heading)
		}
	}
}
