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
		name   string
		rear   RearSetup
		status Status
		target pose.Point
		miss   pose.Vector
		gripR  float64
	}{
		{"StatusReached with GripR > 1", reachedRear, StatusReached, validTarget, validMiss, 1.5},
		{"StatusReached with rear limits", limitedRear, StatusReached, validTarget, validMiss, 0.2},
		{"StatusHandsOutOfRange with GripR <= 1", reachedRear, StatusHandsOutOfRange, validTarget, validMiss, 0.5},
		{"StatusHandsOutOfRange with rear limits", limitedRear, StatusHandsOutOfRange, validTarget, validMiss, 2.0},
		{"StatusRearLimit without rear limits", reachedRear, StatusRearLimit, validTarget, validMiss, 0.2},
		{"StatusRearLimit on FixedRear", fixedRear, StatusRearLimit, validTarget, validMiss, 0.2},
		{"unknown Status", reachedRear, Status("bogus"), validTarget, validMiss, 0.2},
		{"negative GripR", reachedRear, StatusReached, validTarget, validMiss, -0.1},
		{"NaN GripR", reachedRear, StatusReached, validTarget, validMiss, math.NaN()},
		{"non-finite grip miss", reachedRear, StatusReached, validTarget, bounds.UnsafeDynamicVector(math.Inf(1), 0), 0.2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("newBuild(%s) did not panic", tc.name)
				}
			}()
			_ = newBuild(tc.rear, tc.status, placement, tc.target, tc.miss, tc.gripR)
		})
	}
}
