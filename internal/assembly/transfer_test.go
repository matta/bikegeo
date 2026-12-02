package assembly_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// suspensionBuild clamps post and a default saddle, stem, and handlebar onto a
// size L Fenrir with a 120 mm suspension fork at 20% sag.
func suspensionBuild(t *testing.T, post parts.Seatpost) (*assembly.Frameset, *assembly.Build) {
	t.Helper()
	frame, err := parts.NewFrame(fenrirSizeLDims())
	if err != nil {
		t.Fatalf("NewFrame: %v", err)
	}
	fork, err := parts.NewSuspensionFork(530.0, 44.0, parts.Travel120, parts.PhysicalSteererTapered, 20.0)
	if err != nil {
		t.Fatalf("NewSuspensionFork: %v", err)
	}
	fs, err := assembly.MateFrameset(frame, fenrirEc44Cup(), parts.DefaultUpperStackMm, fork, fenrirWheels())
	if err != nil {
		t.Fatalf("MateFrameset: %v", err)
	}
	stem, err := parts.NewStem(40.0, 60.0, -6.0)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}
	rear, err := assembly.OpenRearCockpit(fs, post, catalog.DefaultSaddle().Part, 5.0)
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	seated, err := rear.Clamp(150.0, 8.0)
	if err != nil {
		t.Fatalf("rear.Clamp: %v", err)
	}
	build, err := seated.AttachFront(20.0, stem, catalog.DefaultHandlebar().Part)
	if err != nil {
		t.Fatalf("AttachFront: %v", err)
	}
	return fs, build
}

func assertSamePoint(t *testing.T, name string, got, want pose.Point) {
	t.Helper()
	if got.CoordinateSystem() != want.CoordinateSystem() {
		t.Fatalf("%s: system = %s, want %s", name, got.CoordinateSystem(), want.CoordinateSystem())
	}
	assertNear(t, name, got.DistanceTo(want), 0, 1e-9)
}

func TestStaticTransferMatchesBuildPlacement(t *testing.T) {
	linkage, err := parts.NewLinkagePost(350.0, 100.0, 250.0, 7.0, 30.0, pose.NewVector(parts.SeatpostLocal, -4.3, 5.5))
	if err != nil {
		t.Fatalf("NewLinkagePost: %v", err)
	}
	rigid, err := parts.NewRigidPost(350.0, 100.0, 250.0, 12.0, 30.0)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}

	for _, tc := range []struct {
		name string
		post parts.Seatpost
	}{
		{"linkage post", linkage},
		{"rigid post", rigid},
	} {
		fs, build := suspensionBuild(t, tc.post)
		stat := build.Place(bounds.Static)
		dyn := build.Place(bounds.Dynamic)

		transfer, err := assembly.NewStaticTransfer(fs, tc.post)
		if err != nil {
			t.Fatalf("%s: NewStaticTransfer: %v", tc.name, err)
		}

		pitchDelta := float64(transfer.FramePitchDeltaDeg())
		assertNear(t, tc.name+" pitch delta", pitchDelta, float64(dyn.Frameset.PitchDeltaDeg(stat.Frameset)), 1e-12)
		if pitchDelta >= 0 {
			t.Errorf("%s: fork sag should pitch the front down, got %v°", tc.name, pitchDelta)
		}

		for _, saddle := range []struct {
			name      string
			stat, dyn pose.Point
		}{
			{"BRP", stat.Saddle.BRP.Origin(), dyn.Saddle.BRP.Origin()},
			{"SitBones", stat.Saddle.SitBones.Origin(), dyn.Saddle.SitBones.Origin()},
			{"RailCenter", stat.Saddle.RailCenter.Origin(), dyn.Saddle.RailCenter.Origin()},
			{"RailPivot", stat.Saddle.RailPivot.Origin(), dyn.Saddle.RailPivot.Origin()},
		} {
			assertSamePoint(t, tc.name+" SaddlePoint "+saddle.name, transfer.SaddlePoint(saddle.stat), saddle.dyn)
		}
		for _, frame := range []struct {
			name      string
			stat, dyn pose.Point
		}{
			{"HandGrip", stat.Handlebar.HandGrip.Origin(), dyn.Handlebar.HandGrip.Origin()},
			{"BarCenter", stat.Handlebar.BarCenter.Origin(), dyn.Handlebar.BarCenter.Origin()},
			{"HeadTubeTop", stat.Frameset.HeadTubeTop.Origin(), dyn.Frameset.HeadTubeTop.Origin()},
			{"SeatTubeTop", stat.Seatpost.SeatTubeTop.Origin(), dyn.Seatpost.SeatTubeTop.Origin()},
		} {
			assertSamePoint(t, tc.name+" FramePoint "+frame.name, transfer.FramePoint(frame.stat), frame.dyn)
		}

		statClampToGrip := stat.Handlebar.BarCenter.Origin().OffsetTo(stat.Handlebar.HandGrip.Origin())
		dynClampToGrip := dyn.Handlebar.BarCenter.Origin().OffsetTo(dyn.Handlebar.HandGrip.Origin())
		got := transfer.FrameVector(statClampToGrip)
		if got.CoordinateSystem() != bounds.DynamicWorld {
			t.Fatalf("%s: FrameVector system = %s", tc.name, got.CoordinateSystem())
		}
		assertNear(t, tc.name+" FrameVector clamp-to-grip", got.Sub(dynClampToGrip).Norm(), 0, 1e-9)
	}

	// The linkage post's sag step separates saddle-fixed from frame-fixed
	// motion; frame motion alone misses the dynamic BRP by the step's length.
	fs, build := suspensionBuild(t, linkage)
	transfer, err := assembly.NewStaticTransfer(fs, linkage)
	if err != nil {
		t.Fatalf("NewStaticTransfer: %v", err)
	}
	statBrp := build.Place(bounds.Static).Saddle.BRP.Origin()
	dynBrp := build.Place(bounds.Dynamic).Saddle.BRP.Origin()
	assertNear(t, "frame-only BRP miss", transfer.FramePoint(statBrp).DistanceTo(dynBrp), linkage.SagStep().Norm(), 1e-9)
}

func TestStaticTransferRejectsInvalidInputs(t *testing.T) {
	rigid, err := parts.NewRigidPost(350.0, 100.0, 250.0, 12.0, 30.0)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	fs, _ := suspensionBuild(t, rigid)
	if _, err := assembly.NewStaticTransfer(fs, nil); err == nil {
		t.Error("nil post: want error")
	}
	assertPanics(t, "nil frameset", func() { _, _ = assembly.NewStaticTransfer(nil, rigid) })

	transfer, err := assembly.NewStaticTransfer(fs, rigid)
	if err != nil {
		t.Fatalf("NewStaticTransfer: %v", err)
	}
	dynPt := pose.NewPoint(bounds.DynamicWorld, 400, 700)
	assertPanics(t, "FramePoint DynamicWorld input", func() { _ = transfer.FramePoint(dynPt) })
	assertPanics(t, "SaddlePoint DynamicWorld input", func() { _ = transfer.SaddlePoint(dynPt) })
	assertPanics(t, "FrameVector DynamicWorld input", func() { _ = transfer.FrameVector(pose.NewVector(bounds.DynamicWorld, 1, 0)) })
	assertPanics(t, "FramePoint FrameLocal input", func() { _ = transfer.FramePoint(pose.NewPoint(parts.FrameLocal, 0, 0)) })
	assertPanics(t, "FramePoint zero point", func() { _ = transfer.FramePoint(pose.Point{}) })

	var zero assembly.StaticTransfer
	assertPanics(t, "zero StaticTransfer", func() { _ = zero.FramePitchDeltaDeg() })
	assertPanics(t, "zero StaticTransfer SaddlePoint", func() { _ = zero.SaddlePoint(pose.NewPoint(bounds.StaticWorld, 0, 0)) })
}
