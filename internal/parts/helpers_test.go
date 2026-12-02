package parts_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func dist(a, b pose.Point) float64 {
	return a.DistanceTo(b)
}

// near reports whether got is within tol of want. It is false when either
// value is NaN, so a NaN result fails the check instead of slipping through.
func near(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol
}

func assertNear(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if !near(got, want, tol) {
		t.Fatalf("%s = %.6f, want %.6f (tol %.6f)", name, got, want, tol)
	}
}

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("%s: expected panic, got none", name)
		}
	}()
	fn()
}

func isFiniteVal(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func validateTestPoints(component string, pts ...pose.Point) error {
	for _, p := range pts {
		if !isFiniteVal(p.X()) || !isFiniteVal(p.Y()) {
			return fmt.Errorf("%s placement overflow", component)
		}
	}
	return nil
}

func validateTestPose(name string, p pose.Pose) error {
	if !isFiniteVal(p.Origin().X()) || !isFiniteVal(p.Origin().Y()) || !isFiniteVal(float64(p.HeadingDeg())) {
		return fmt.Errorf("%s pose must be finite", name)
	}
	return nil
}

func fenrirSizeLDims() parts.FrameDimensions {
	return parts.FrameDimensions{
		ReachMm:            428.0,
		StackMm:            642.0,
		HeadTubeAngleDeg:   68.25,
		SeatTubeAngleDeg:   75.25,
		HeadTubeLengthMm:   140.0,
		BbDropMm:           72.0,
		ChainstayMm:        450.0,
		SeatTubeLengthMm:   490.0,
		MaxPostInsertionMm: 290.0,
		LowerBore:          parts.Bore44Pressed,
		DefaultLowerCup:    parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.0},
	}
}

func fenrirBasisCup() parts.LowerCupSetup {
	return parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 0.0}
}

func fenrirEc44Cup() parts.LowerCupSetup {
	return parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.0}
}

func sqlab610Dims() parts.SaddleDimensions {
	return parts.SaddleDimensions{
		RailCenterToBrpMm:      32.0,
		RailCenterToSitBonesMm: -48.0,
		RailToBrpHeightMm:      45.0,
		SitBonesElevationMm:    10.0,
		RailLengthMm:           60.0,
		NoseXMm:                150,
		TailXMm:                -130,
	}
}

func testHandlebar() parts.Handlebar {
	bar, err := parts.NewHandlebar(bounds.UnsafeDynamicVector(-57.24, 36.73))
	if err != nil {
		panic(err)
	}
	return bar
}

type testPostSpec struct {
	TotalLengthMm, MaxInsertionMm, MinInsertionMm float64
	SetbackMm, RailClampLengthMm                  float64
}

func genericPostSpec(setbackMm float64) testPostSpec {
	return testPostSpec{
		TotalLengthMm: 400.0, MaxInsertionMm: 365.0, MinInsertionMm: 100.0,
		SetbackMm: setbackMm, RailClampLengthMm: 30.0,
	}
}

// frameAtBB places FrameLocal in world with BB at world's datum and the frame's
// chart +X axis at pitchDeg, as Frame.PlaceAtBB does for a real frame.
func frameAtBB(world pose.CoordinateSystem, pitchDeg pose.Deg) pose.Transform {
	return parts.FrameMint.UnsafeAnchor(bounds.WorldOriginPose(world, pitchDeg))
}

// seatTubeSocketFromDims returns a seat tube socket with dims' insertion limits
// and its collar at collarInFrame, a FrameLocal pose.
func seatTubeSocketFromDims(dims parts.FrameDimensions, collarInFrame pose.Pose) (parts.SeatTubeSocket, error) {
	if !isFiniteVal(dims.SeatTubeLengthMm) || dims.SeatTubeLengthMm <= 0 {
		return parts.SeatTubeSocket{}, fmt.Errorf("seat tube length must be finite and positive, got %v mm", dims.SeatTubeLengthMm)
	}
	if !isFiniteVal(dims.MaxPostInsertionMm) || dims.MaxPostInsertionMm < 0 ||
		!isFiniteVal(dims.MinFrameInsertionMm) || dims.MinFrameInsertionMm < 0 {
		return parts.SeatTubeSocket{}, fmt.Errorf("frame insertion limits must be finite and non-negative")
	}
	frameCap := dims.MaxPostInsertionMm
	maxSource := "frame max insertion"
	if frameCap == 0 {
		frameCap = dims.SeatTubeLengthMm - 20.0
		maxSource = "frame seat tube clearance"
	}
	allowed, err := bounds.NewBoundedRange(dims.MinFrameInsertionMm, frameCap, "frame min insertion", maxSource)
	if err != nil {
		return parts.SeatTubeSocket{}, fmt.Errorf("frame allows no seatpost insertion: %w", err)
	}
	return parts.SeatTubeSocket{
		CollarInFrame:    parts.SeatTubeCollarMint.UnsafeAnchor(collarInFrame),
		AllowedInsertion: allowed,
	}, nil
}

// placeSeatpost places a rigid post in a frame whose collar sits at
// seatTubeTop, a pose in an ambient world, with the frame's BB at the world's
// datum.
func placeSeatpost(seatTubeTop pose.Pose, dims parts.FrameDimensions, spec testPostSpec, insertionMm float64) (parts.SeatpostPlacement, error) {
	if err := validateTestPose("seatTubeTop", seatTubeTop); err != nil {
		return parts.SeatpostPlacement{}, err
	}
	frameToWorld := frameAtBB(seatTubeTop.CoordinateSystem(), 0)
	socket, err := seatTubeSocketFromDims(dims, frameToWorld.Inverse().ApplyPose(seatTubeTop))
	if err != nil {
		return parts.SeatpostPlacement{}, err
	}
	rigid, err := parts.NewRigidPost(spec.TotalLengthMm, spec.MinInsertionMm, spec.MaxInsertionMm, spec.SetbackMm, spec.RailClampLengthMm)
	if err != nil {
		return parts.SeatpostPlacement{}, err
	}
	dof, err := parts.MateSeatpost(socket, rigid)
	if err != nil {
		return parts.SeatpostPlacement{}, err
	}
	clamped, err := dof.Clamp(insertionMm)
	if err != nil {
		return parts.SeatpostPlacement{}, err
	}
	placed := clamped.PlaceInWorld(frameToWorld)
	if err := validateTestPoints("seatpost", seatTubeTop.Origin(), placed.ShaftTop.Origin(), placed.RailPivot.Origin()); err != nil {
		return parts.SeatpostPlacement{}, err
	}
	return placed, nil
}

func placeSaddle(railPivot pose.Pose, clampLengthMm float64, dims parts.SaddleDimensions, railOffsetMm float64, railPitchDeg pose.Deg) (parts.SaddlePlacement, error) {
	railTurn := parts.RailTurnForWorldPitch(railPivot.Heading(), railPitchDeg)
	if err := validateTestPose("RailPivot", railPivot); err != nil {
		return parts.SaddlePlacement{}, err
	}
	saddle, err := parts.NewSaddle(dims)
	if err != nil {
		return parts.SaddlePlacement{}, err
	}
	cradleInWorld := parts.SeatpostCradleMint.UnsafeAnchor(railPivot)
	dof, err := parts.OpenRailClamp(parts.RailClampPort{
		CradleInParent: cradleInWorld,
		ClampLengthMm:  clampLengthMm,
	}, saddle)
	if err != nil {
		return parts.SaddlePlacement{}, err
	}
	clamped, err := dof.Clamp(railOffsetMm, railTurn)
	if err != nil {
		return parts.SaddlePlacement{}, err
	}
	placed := clamped.Place(cradleInWorld)
	if err := validateTestPoints("saddle", railPivot.Origin(), placed.RailCenter.Origin(), placed.BRP.Origin(), placed.SitBones.Origin()); err != nil {
		return parts.SaddlePlacement{}, err
	}
	return placed, nil
}

type testStemSetup struct {
	UpperStackMm  float64
	SpacersMm     float64
	MaxSpacersMm  float64
	ClampHeightMm float64
	LengthMm      float64
	AngleDeg      pose.Deg
}

// placeStem mounts a stem on a frame whose steerer is placed by
// steererInWorld, with the frame's BB at the world's datum.
func placeStem(steererInWorld pose.Transform, setup testStemSetup) (parts.StemPlacement, error) {
	headTubeTop := steererInWorld.ApplyPose(parts.SteererMint.OriginPose())
	if err := validateTestPose("steererUp", headTubeTop); err != nil {
		return parts.StemPlacement{}, err
	}
	frameToWorld := frameAtBB(steererInWorld.Dst(), 0)
	port, err := parts.NewSteererPort(
		pose.Compose(steererInWorld, frameToWorld.Inverse()),
		setup.UpperStackMm,
		setup.MaxSpacersMm,
	)
	if err != nil {
		return parts.StemPlacement{}, err
	}
	stem, err := parts.NewStem(setup.ClampHeightMm, setup.LengthMm, setup.AngleDeg)
	if err != nil {
		return parts.StemPlacement{}, err
	}
	clamped, err := parts.MountStem(port, setup.SpacersMm, stem)
	if err != nil {
		return parts.StemPlacement{}, err
	}
	placed := clamped.Place(frameToWorld)
	if err := validateTestPoints("stem", headTubeTop.Origin(), placed.SteererClamp.Origin(), placed.BarClamp.Origin()); err != nil {
		return parts.StemPlacement{}, err
	}
	return placed, nil
}

// placeHandlebar clamps a handlebar level in the world onto a stem bar clamp at
// barClamp, a pose in an ambient world, on a frame with BB at the world's datum.
func placeHandlebar(barClamp pose.Pose, gripX, gripY float64) (parts.HandlebarPlacement, error) {
	clampTurn := parts.BarTurnForWorldHorizontal(barClamp.Heading())
	if err := validateTestPose("barClamp", barClamp); err != nil {
		return parts.HandlebarPlacement{}, err
	}
	bar, err := parts.NewHandlebar(bounds.UnsafeDynamicVector(gripX, gripY))
	if err != nil {
		return parts.HandlebarPlacement{}, err
	}
	frameToWorld := frameAtBB(barClamp.CoordinateSystem(), 0)
	barClampInFrame := parts.StemMint.UnsafeAnchor(frameToWorld.Inverse().ApplyPose(barClamp))
	clamped, err := parts.MountHandlebar(parts.BarClampPort{ClampInParent: barClampInFrame}, bar, clampTurn)
	if err != nil {
		return parts.HandlebarPlacement{}, err
	}
	placed := clamped.Place(pose.Compose(barClampInFrame, frameToWorld))
	if err := validateTestPoints("handlebar", barClamp.Origin(), placed.BarCenter.Origin(), placed.HandGrip.Origin()); err != nil {
		return parts.HandlebarPlacement{}, err
	}
	return placed, nil
}

// dynPt returns the dynamic world point (x, y) mm from BB.
func dynPt(x, y float64) pose.Point {
	return bounds.UnsafeDynamicPoint(x, y)
}
