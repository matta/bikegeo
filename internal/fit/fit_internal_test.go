package fit

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func TestNewBuildRejectsContradictoryStates(t *testing.T) {
	frame, err := parts.NewFrame(parts.FrameDimensions{
		ReachMm:             428,
		StackMm:             642,
		HeadTubeLengthMm:    125,
		HeadTubeAngleDeg:    68.25,
		SeatTubeAngleDeg:    75.25,
		SeatTubeLengthMm:    510,
		BbDropMm:            68,
		ChainstayMm:         450,
		LowerBore:           parts.Bore44Pressed,
		DefaultLowerCup:     parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.25},
		MinFrameInsertionMm: 100,
		MaxPostInsertionMm:  290,
	})
	if err != nil {
		t.Fatalf("NewFrame: %v", err)
	}
	fork, err := parts.NewRigidFork(495, 54, parts.PhysicalSteererTapered)
	if err != nil {
		t.Fatalf("NewRigidFork: %v", err)
	}
	fs, err := assembly.MateFrameset(
		frame,
		parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.25},
		11,
		fork,
		assembly.WheelSetup{RadiusMm: 372},
	)
	if err != nil {
		t.Fatalf("MateFrameset: %v", err)
	}
	post, err := parts.NewRigidPost(400, 100, 365, 0, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm:      20,
		RailCenterToSitBonesMm: -47,
		RailToBrpHeightMm:      37.25,
		SitBonesElevationMm:    12.75,
		RailLengthMm:           60,
		NoseXMm:                148,
		TailXMm:                -127,
	})
	if err != nil {
		t.Fatalf("NewSaddle: %v", err)
	}
	rearDoF, err := assembly.OpenRearCockpit(fs, post, saddle, 5)
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	seated, err := rearDoF.Clamp(180, 0)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	reachableBRP := seated.DynamicSaddle().BRP.Origin()
	unreachBRP := bounds.UnsafeDynamicPoint(reachableBRP.X()-60, reachableBRP.Y())

	reachedRear, err := FitRear(rearDoF, reachableBRP)
	if err != nil {
		t.Fatalf("FitRear reachable: %v", err)
	}
	limitedRear, err := FitRear(rearDoF, unreachBRP)
	if err != nil {
		t.Fatalf("FitRear limited: %v", err)
	}
	fixedRear := FixedRear(seated)

	validTarget := bounds.UnsafeDynamicPoint(460, 740)
	validMiss := bounds.UnsafeDynamicVector(0, 0)
	var placement assembly.Placement

	for _, tc := range []struct {
		name          string
		rear          RearSetup
		status        Status
		target        pose.Point
		miss          pose.Vector
		gripMissRatio float64
	}{
		{"StatusReached with GripMissRatio > 1", reachedRear, StatusReached, validTarget, validMiss, 1.5},
		{"StatusReached with rear limits", limitedRear, StatusReached, validTarget, validMiss, 0.2},
		{"StatusHandsOutOfRange with GripMissRatio <= 1", reachedRear, StatusHandsOutOfRange, validTarget, validMiss, 0.5},
		{"StatusHandsOutOfRange with rear limits", limitedRear, StatusHandsOutOfRange, validTarget, validMiss, 2.0},
		{"StatusRearLimit without rear limits", reachedRear, StatusRearLimit, validTarget, validMiss, 0.2},
		{"StatusRearLimit on FixedRear", fixedRear, StatusRearLimit, validTarget, validMiss, 0.2},
		{"StatusHeightOutOfRange on a rear limit", limitedRear, StatusHeightOutOfRange, validTarget, validMiss, 0.2},
		{"unknown Status", reachedRear, Status("bogus"), validTarget, validMiss, 0.2},
		{"negative GripMissRatio", reachedRear, StatusReached, validTarget, validMiss, -0.1},
		{"NaN GripMissRatio", reachedRear, StatusReached, validTarget, validMiss, math.NaN()},
		{"non-finite grip miss", reachedRear, StatusReached, validTarget, bounds.UnsafeDynamicVector(math.Inf(1), 0), 0.2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("newBuild(%s) did not panic", tc.name)
				}
			}()
			_ = newBuild(tc.rear, tc.status, placement, tc.target, tc.miss, tc.gripMissRatio)
		})
	}
}

func TestNewSubmittedFitRejectsContradictoryStates(t *testing.T) {
	validBRP := bounds.UnsafeDynamicPoint(-216, 714)
	validGrip := bounds.UnsafeDynamicPoint(460, 740)
	zeroVec := bounds.UnsafeDynamicVector(0, 0)
	nonZeroMiss := bounds.UnsafeDynamicVector(-12, 0)
	limits := []bounds.InputField{bounds.InputSaddleRailOffset}

	for _, tc := range []struct {
		name          string
		status        SubmittedStatus
		hasBRP        bool
		brpTarget     pose.Point
		brpReached    bool
		brpMiss       pose.Vector
		rearLimitedBy []bounds.InputField
		hasGrip       bool
		enteredGrip   pose.Point
		gripTarget    pose.Point
		gripReached   bool
		gripMissRatio float64
		gripMiss      pose.Vector
	}{
		{"no active targets", SubmittedReached, false, pose.Point{}, false, zeroVec, nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"non-finite BRP target", SubmittedReached, true, bounds.UnsafeDynamicPoint(math.NaN(), 714), true, zeroVec, nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"non-finite BRP miss", SubmittedSaddleOffTarget, true, validBRP, false, bounds.UnsafeDynamicVector(math.Inf(1), 0), nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"negative GripMissRatio", SubmittedReached, false, pose.Point{}, false, zeroVec, nil, true, validGrip, validGrip, true, -0.1, zeroVec},
		{"NaN GripMissRatio", SubmittedReached, false, pose.Point{}, false, zeroVec, nil, true, validGrip, validGrip, true, math.NaN(), zeroVec},
		{"non-finite grip miss", SubmittedReached, false, pose.Point{}, false, zeroVec, nil, true, validGrip, validGrip, true, 0.2, bounds.UnsafeDynamicVector(math.Inf(1), 0)},
		{"gripReached true with GripMissRatio > 1", SubmittedReached, false, pose.Point{}, false, zeroVec, nil, true, validGrip, validGrip, true, 1.5, zeroVec},
		{"gripReached false with GripMissRatio <= 1", SubmittedHandsOutOfRange, false, pose.Point{}, false, zeroVec, nil, true, validGrip, validGrip, false, 0.5, zeroVec},
		{"SubmittedReached with unmet BRP", SubmittedReached, true, validBRP, false, nonZeroMiss, nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"SubmittedReached with rear limits", SubmittedReached, true, validBRP, true, zeroVec, limits, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"SubmittedHandsOutOfRange without grip", SubmittedHandsOutOfRange, true, validBRP, true, zeroVec, nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"SubmittedHandsOutOfRange with reached grip", SubmittedHandsOutOfRange, true, validBRP, true, zeroVec, nil, true, validGrip, validGrip, true, 0.5, zeroVec},
		{"SubmittedHandsOutOfRange with unmet BRP", SubmittedHandsOutOfRange, true, validBRP, false, nonZeroMiss, nil, true, validGrip, validGrip, false, 1.5, zeroVec},
		{"SubmittedRearLimit without rear limits", SubmittedRearLimit, true, validBRP, false, nonZeroMiss, nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"SubmittedRearLimit with reached BRP", SubmittedRearLimit, true, validBRP, true, zeroVec, limits, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"SubmittedHeightOutOfRange without rear limits", SubmittedHeightOutOfRange, true, validBRP, false, zeroVec, nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"SubmittedSaddleOffTarget with rear limits", SubmittedSaddleOffTarget, true, validBRP, false, nonZeroMiss, limits, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"SubmittedSaddleOffTarget with reached BRP", SubmittedSaddleOffTarget, true, validBRP, true, zeroVec, nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
		{"unknown SubmittedStatus", SubmittedStatus("bogus"), true, validBRP, true, zeroVec, nil, false, pose.Point{}, pose.Point{}, false, 0, zeroVec},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("newSubmittedFit(%s) did not panic", tc.name)
				}
			}()
			// A rear status matching the submitted one, so only the listed
			// contradiction is under test.
			rear := rearMiss{rearStatus: StatusReached}
			if tc.status == SubmittedRearLimit || tc.status == SubmittedHeightOutOfRange {
				rear = rearMiss{rearStatus: Status(tc.status), angleMissDeg: 1, heightMissMm: 1}
			}
			_ = newSubmittedFit(
				tc.status,
				tc.hasBRP, tc.brpTarget, tc.brpReached, tc.brpMiss, rear, tc.rearLimitedBy,
				tc.hasGrip, tc.enteredGrip, tc.gripTarget, tc.gripReached, tc.gripMissRatio, tc.gripMiss,
			)
		})
	}

	// A submitted rear status that disagrees with the fitted rear's miss.
	for _, tc := range []struct {
		name   string
		status SubmittedStatus
		rear   rearMiss
	}{
		{"SubmittedRearLimit with a height miss", SubmittedRearLimit, rearMiss{rearStatus: StatusHeightOutOfRange, heightMissMm: 5}},
		{"SubmittedHeightOutOfRange with an angle miss", SubmittedHeightOutOfRange, rearMiss{rearStatus: StatusRearLimit, angleMissDeg: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("newSubmittedFit(%s) did not panic", tc.name)
				}
			}()
			_ = newSubmittedFit(
				tc.status,
				true, validBRP, false, zeroVec, tc.rear, limits,
				false, pose.Point{}, pose.Point{}, false, 0, zeroVec,
			)
		})
	}
}
