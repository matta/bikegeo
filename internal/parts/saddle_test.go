package parts_test

import (
	"errors"
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

var workedFrame = parts.FrameDimensions{SeatTubeLengthMm: 60, MaxPostInsertionMm: 110}

func workedPostSpec(setbackMm float64) testPostSpec {
	return testPostSpec{
		TotalLengthMm: 150, MaxInsertionMm: 110, MinInsertionMm: 20,
		SetbackMm: setbackMm, RailClampLengthMm: 30,
	}
}

func TestPlaceSeatpostAndSaddleWorkedExample60DegSTA(t *testing.T) {
	sqrt3 := math.Sqrt(3)
	seatAxis := pose.NewPose(pose.Origin(bounds.DynamicWorld), 120.0)
	seatTubeTop := seatAxis.Advance(60.0)

	post, err := placeSeatpost(seatTubeTop, workedFrame, workedPostSpec(0.0), 110.0)
	if err != nil {
		t.Fatalf("PlaceSeatpost: %v", err)
	}

	saddle, err := placeSaddle(post.RailPivot, 30.0, sqlab610Dims(), 12.0, 0.0)
	if err != nil {
		t.Fatalf("PlaceSaddle: %v", err)
	}

	assertNear(t, "ShaftTop.X", post.ShaftTop.Origin().X(), -50.0, 1e-9)
	assertNear(t, "ShaftTop.Y", post.ShaftTop.Origin().Y(), 50.0*sqrt3, 1e-9)
	assertNear(t, "RailPivot.X", post.RailPivot.Origin().X(), -50.0, 1e-9)
	assertNear(t, "RailPivot.Y", post.RailPivot.Origin().Y(), 50.0*sqrt3, 1e-9)
	assertNear(t, "RailPivot.Heading", float64(post.RailPivot.HeadingDeg()), 120.0, 1e-9)

	assertNear(t, "RailCenter.X", saddle.RailCenter.Origin().X(), -62.0, 1e-9)
	assertNear(t, "RailCenter.Y", saddle.RailCenter.Origin().Y(), 50.0*sqrt3, 1e-9)
	assertNear(t, "BRP.X", saddle.BRP.Origin().X(), -30.0, 1e-9)
	assertNear(t, "BRP.Y", saddle.BRP.Origin().Y(), 50.0*sqrt3+45.0, 1e-9)
	assertNear(t, "SitBones.X", saddle.SitBones.Origin().X(), -110.0, 1e-9)
	assertNear(t, "SitBones.Y", saddle.SitBones.Origin().Y(), 50.0*sqrt3+55.0, 1e-9)

	for _, lm := range []struct {
		name string
		p    pose.Pose
	}{
		{"RailClamp", saddle.RailClamp},
		{"RailCenter", saddle.RailCenter},
		{"BRP", saddle.BRP},
		{"SitBones", saddle.SitBones},
	} {
		assertNear(t, lm.name+".Heading", float64(lm.p.HeadingDeg()), 0.0, 1e-12)
	}
}

func TestPlaceSeatpostSetbackAndSaddleRailOffsetSigns(t *testing.T) {
	seatTubeTop := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, -30, 30*math.Sqrt(3)), 120.0)
	basePost, err := placeSeatpost(seatTubeTop, workedFrame, workedPostSpec(0.0), 110.0)
	if err != nil {
		t.Fatalf("PlaceSeatpost base: %v", err)
	}
	setbackPost, err := placeSeatpost(seatTubeTop, workedFrame, workedPostSpec(20.0), 110.0)
	if err != nil {
		t.Fatalf("PlaceSeatpost setback: %v", err)
	}

	baseSaddle, err := placeSaddle(basePost.RailPivot, 30.0, sqlab610Dims(), 5.0, 0.0)
	if err != nil {
		t.Fatalf("PlaceSaddle base: %v", err)
	}
	setbackSaddle, err := placeSaddle(setbackPost.RailPivot, 30.0, sqlab610Dims(), 5.0, 0.0)
	if err != nil {
		t.Fatalf("PlaceSaddle setback: %v", err)
	}

	assertNear(t, "ShaftTop unchanged X", setbackPost.ShaftTop.Origin().X(), basePost.ShaftTop.Origin().X(), 1e-12)
	assertNear(t, "ShaftTop unchanged Y", setbackPost.ShaftTop.Origin().Y(), basePost.ShaftTop.Origin().Y(), 1e-12)

	wantDX := -10.0 * math.Sqrt(3)
	wantDY := -10.0
	for _, pair := range []struct {
		name string
		a, b pose.Point
	}{
		{"RailPivot", basePost.RailPivot.Origin(), setbackPost.RailPivot.Origin()},
		{"RailCenter", baseSaddle.RailCenter.Origin(), setbackSaddle.RailCenter.Origin()},
		{"BRP", baseSaddle.BRP.Origin(), setbackSaddle.BRP.Origin()},
		{"SitBones", baseSaddle.SitBones.Origin(), setbackSaddle.SitBones.Origin()},
	} {
		assertNear(t, pair.name+" setback dX", pair.b.X()-pair.a.X(), wantDX, 1e-9)
		assertNear(t, pair.name+" setback dY", pair.b.Y()-pair.a.Y(), wantDY, 1e-9)
	}

	moreOffsetSaddle, err := placeSaddle(basePost.RailPivot, 30.0, sqlab610Dims(), 15.0, 0.0)
	if err != nil {
		t.Fatalf("PlaceSaddle +15 offset: %v", err)
	}
	assertNear(t, "RailPivot fixed X", moreOffsetSaddle.RailPivot.Origin().X(), baseSaddle.RailPivot.Origin().X(), 1e-12)
	assertNear(t, "RailCenter shifted -10", moreOffsetSaddle.RailCenter.Origin().X()-baseSaddle.RailCenter.Origin().X(), -10.0, 1e-12)
	assertNear(t, "BRP shifted -10", moreOffsetSaddle.BRP.Origin().X()-baseSaddle.BRP.Origin().X(), -10.0, 1e-12)
	assertNear(t, "SitBones shifted -10", moreOffsetSaddle.SitBones.Origin().X()-baseSaddle.SitBones.Origin().X(), -10.0, 1e-12)

	negOffsetSaddle, err := placeSaddle(basePost.RailPivot, 30.0, sqlab610Dims(), -15.0, 0.0)
	if err != nil {
		t.Fatalf("PlaceSaddle -15 offset: %v", err)
	}
	assertNear(t, "RailCenter shifted +20", negOffsetSaddle.RailCenter.Origin().X()-baseSaddle.RailCenter.Origin().X(), 20.0, 1e-12)
	assertNear(t, "BRP shifted +20", negOffsetSaddle.BRP.Origin().X()-baseSaddle.BRP.Origin().X(), 20.0, 1e-12)
}

func TestPlaceSaddleWorldRelativePitch(t *testing.T) {
	clamp60 := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, -180, 720), 180.0-60.0)
	clamp75 := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, -180, 720), 180.0-75.25)

	s60, err := placeSaddle(clamp60, 30.0, sqlab610Dims(), 5.0, 10.0)
	if err != nil {
		t.Fatalf("PlaceSaddle 60°: %v", err)
	}
	s75, err := placeSaddle(clamp75, 30.0, sqlab610Dims(), 5.0, 10.0)
	if err != nil {
		t.Fatalf("PlaceSaddle 75.25°: %v", err)
	}

	if s60.BRP.Origin().Y() <= s60.RailCenter.Origin().Y() {
		t.Fatalf("positive rail pitch must raise BRP above RailCenter: BRP.Y=%.4f, RailCenter.Y=%.4f",
			s60.BRP.Origin().Y(), s60.RailCenter.Origin().Y())
	}

	assertNear(t, "BRP.X STA-independent", s60.BRP.Origin().X(), s75.BRP.Origin().X(), 1e-12)
	assertNear(t, "BRP.Y STA-independent", s60.BRP.Origin().Y(), s75.BRP.Origin().Y(), 1e-12)
	assertNear(t, "SitBones.X STA-independent", s60.SitBones.Origin().X(), s75.SitBones.Origin().X(), 1e-12)
	assertNear(t, "SitBones.Y STA-independent", s60.SitBones.Origin().Y(), s75.SitBones.Origin().Y(), 1e-12)
	assertNear(t, "BRP.Heading", float64(s60.BRP.HeadingDeg()), 10.0, 1e-12)
	assertNear(t, "SitBones.Heading", float64(s60.SitBones.HeadingDeg()), 10.0, 1e-12)
}

func TestPlaceSeatpostAndSaddleValidation(t *testing.T) {
	validPose := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, -120, 470), 104.75)
	validFrame := fenrirSizeLDims()

	postCases := []struct {
		name string
		pose pose.Pose
		spec testPostSpec
		ins  float64
	}{
		{"NaN origin X", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, math.NaN(), 0), 104.75), genericPostSpec(0), 136.5},
		{"Inf heading", pose.NewPose(pose.Origin(bounds.DynamicWorld), pose.Deg(math.Inf(1))), genericPostSpec(0), 136.5},
		{"negative insertion", validPose, genericPostSpec(0), -1},
		{"NaN insertion", validPose, genericPostSpec(0), math.NaN()},
		{"insertion below minimum", validPose, genericPostSpec(0), 99.999},
		{"insertion above maximum", validPose, genericPostSpec(0), 290.001},
		{"negative setback", validPose, genericPostSpec(-1), 136.5},
		{"NaN setback", validPose, genericPostSpec(math.NaN()), 136.5},
		{"zero clamp length", validPose, testPostSpec{TotalLengthMm: 400, MaxInsertionMm: 365, MinInsertionMm: 100, RailClampLengthMm: 0}, 136.5},
		{"exposure overflow", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, -math.MaxFloat64, 0), 120), testPostSpec{TotalLengthMm: math.MaxFloat64, MaxInsertionMm: 365, MinInsertionMm: 100, RailClampLengthMm: 30}, 136.5},
	}
	for _, tc := range postCases {
		t.Run("seatpost/"+tc.name, func(t *testing.T) {
			if _, err := placeSeatpost(tc.pose, validFrame, tc.spec, tc.ins); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	saddleCases := []struct {
		name   string
		pose   pose.Pose
		dims   parts.SaddleDimensions
		offset float64
		pitch  pose.Deg
	}{
		{"NaN origin Y", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 0, math.NaN()), 104.75), sqlab610Dims(), 0, 0},
		{"Inf heading", pose.NewPose(pose.Origin(bounds.DynamicWorld), pose.Deg(math.Inf(-1))), sqlab610Dims(), 0, 0},
		{"NaN RailCenterToBrpMm", validPose, parts.SaddleDimensions{RailCenterToBrpMm: math.NaN(), RailLengthMm: 60}, 0, 0},
		{"Inf RailCenterToSitBonesMm", validPose, parts.SaddleDimensions{RailCenterToSitBonesMm: math.Inf(1), RailLengthMm: 60}, 0, 0},
		{"NaN SitBonesElevationMm", validPose, parts.SaddleDimensions{SitBonesElevationMm: math.NaN(), RailLengthMm: 60}, 0, 0},
		{"zero RailLengthMm", validPose, parts.SaddleDimensions{RailCenterToBrpMm: 32, RailLengthMm: 0}, 0, 0},
		{"negative RailLengthMm", validPose, parts.SaddleDimensions{RailCenterToBrpMm: 32, RailLengthMm: -60}, 0, 0},
		{"NaN RailPitchDeg", validPose, sqlab610Dims(), 0, pose.Deg(math.NaN())},
		{"Inf RailOffsetMm", validPose, sqlab610Dims(), math.Inf(1), 0},
	}
	for _, tc := range saddleCases {
		t.Run("saddle/"+tc.name, func(t *testing.T) {
			if _, err := placeSaddle(tc.pose, 30.0, tc.dims, tc.offset, tc.pitch); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSaddleBodyDimensions(t *testing.T) {
	dims := sqlab610Dims()
	dims.LevelRailPitchDeg = -3
	saddle, err := parts.NewSaddle(dims)
	if err != nil {
		t.Fatal(err)
	}
	if got := saddle.LevelRailPitchDeg(); got != -3 {
		t.Errorf("level rail pitch = %v°, want -3°", got)
	}
	for _, tc := range []struct {
		name       string
		nose, tail float64
		pitch      pose.Deg
	}{
		{"reversed endpoints", -150, 130, 5},
		{"coincident endpoints", 0, 0, 5},
		{"nonfinite nose", math.Inf(1), -130, 5},
		{"nonfinite tail", 150, math.NaN(), 5},
		{"length overflow", math.MaxFloat64, -math.MaxFloat64, 5},
		{"nonfinite pitch", 150, -130, pose.Deg(math.Inf(1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := dims
			invalid.NoseXMm, invalid.TailXMm, invalid.LevelRailPitchDeg = tc.nose, tc.tail, tc.pitch
			if _, err := parts.NewSaddle(invalid); err == nil {
				t.Error("expected invalid saddle dimensions")
			}
		})
	}
}

func TestPlaceSaddleRailOffsetRange(t *testing.T) {
	clamp := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, -100, 700), 105.0)
	for _, offset := range []float64{0, 14.999, 15, -15} {
		if _, err := placeSaddle(clamp, 30.0, sqlab610Dims(), offset, 0); err != nil {
			t.Errorf("offset %v: %v", offset, err)
		}
	}
	for _, offset := range []float64{15.001, -15.001, 20} {
		_, err := placeSaddle(clamp, 30.0, sqlab610Dims(), offset, 0)
		var inputErr *bounds.InputError
		if !errors.As(err, &inputErr) || inputErr.Field != bounds.InputSaddleRailOffset {
			t.Errorf("offset %v: err = %v, want InputSaddleRailOffset", offset, err)
		}
	}
	if _, err := placeSaddle(clamp, 70.0, sqlab610Dims(), 0, 0); err == nil {
		t.Error("clamp longer than the rails: want error")
	}
}

func TestPlaceSaddleRailToBrpHeightRotatesWithRailPitch(t *testing.T) {
	seatTubeTop := pose.NewPose(pose.Origin(bounds.DynamicWorld), 120).Advance(60)
	post, err := placeSeatpost(seatTubeTop, workedFrame, workedPostSpec(0), 110)
	if err != nil {
		t.Fatal(err)
	}
	place := func(heightMm float64, pitch pose.Deg) parts.SaddlePlacement {
		dims := sqlab610Dims()
		dims.RailToBrpHeightMm = heightMm
		saddle, err := placeSaddle(post.RailPivot, 30, dims, 12, pitch)
		if err != nil {
			t.Fatal(err)
		}
		return saddle
	}
	raised, flat := place(45, 10), place(0, 10)
	wantShift := pose.NewVector(bounds.DynamicWorld, -7.814168, 44.316349)
	for _, lm := range []struct {
		name         string
		raised, flat pose.Pose
	}{{"BRP", raised.BRP, flat.BRP}, {"SitBones", raised.SitBones, flat.SitBones}} {
		shift := lm.raised.Origin().Sub(lm.flat.Origin())
		assertNear(t, lm.name+" shift X", shift.X(), wantShift.X(), 1e-6)
		assertNear(t, lm.name+" shift Y", shift.Y(), wantShift.Y(), 1e-6)
	}
	assertNear(t, "RailCenter X", raised.RailCenter.Origin().X(), flat.RailCenter.Origin().X(), 1e-12)
	assertNear(t, "RailCenter Y", raised.RailCenter.Origin().Y(), flat.RailCenter.Origin().Y(), 1e-12)

	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		dims := sqlab610Dims()
		dims.RailToBrpHeightMm = bad
		if _, err := placeSaddle(post.RailPivot, 30, dims, 0, 0); err == nil {
			t.Errorf("RailToBrpHeightMm %v: want error", bad)
		}
	}
}

func TestPlaceSaddleRejectsLocalPose(t *testing.T) {
	assertPanics(t, "PlaceSaddle SteererLocal pose", func() {
		_, _ = placeSaddle(pose.OriginPose(parts.SteererLocal), 30, sqlab610Dims(), 0, 0)
	})
}

func TestSaddleIsolatedAndSketch(t *testing.T) {
	dims := sqlab610Dims()
	saddle, err := parts.NewSaddle(dims)
	if err != nil {
		t.Fatalf("NewSaddle: %v", err)
	}
	if !saddle.Valid() || saddle.RailLengthMm() != 60.0 || saddle.Dimensions() != dims {
		t.Errorf("unexpected saddle metadata: railLen=%v dims=%+v", saddle.RailLengthMm(), saddle.Dimensions())
	}
	brp := saddle.BRP()
	sitBones := saddle.SitBones()
	if brp.CoordinateSystem() != parts.SaddleLocal || sitBones.CoordinateSystem() != parts.SaddleLocal {
		t.Errorf("landmark systems = %s, %s; want %s", brp.CoordinateSystem(), sitBones.CoordinateSystem(), parts.SaddleLocal)
	}
	assertNear(t, "BRP.X", brp.X(), 32.0, 1e-12)
	assertNear(t, "BRP.Y", brp.Y(), 45.0, 1e-12)
	assertNear(t, "SitBones.X", sitBones.X(), -48.0, 1e-12)
	assertNear(t, "SitBones.Y", sitBones.Y(), 55.0, 1e-12)

	sketch := saddle.LocalSketch()
	if len(sketch.Spans) != 1 || len(sketch.Segments) != 1 {
		t.Fatalf("Saddle LocalSketch = %d spans, %d segments; want 1, 1", len(sketch.Spans), len(sketch.Segments))
	}
	span := sketch.Spans[0]
	if span.Kind != parts.SpanSaddleRail || span.Axis.CoordinateSystem() != parts.SaddleLocal || span.StartMm != -30.0 || span.LengthMm != 60.0 {
		t.Errorf("unexpected SpanSaddleRail: %+v", span)
	}
	seg := sketch.Segments[0]
	if seg.Kind != parts.SegSaddleProfile || seg.From != sitBones || seg.To != brp {
		t.Errorf("unexpected SegSaddleProfile: %+v", seg)
	}

	var zero parts.Saddle
	if zero.Valid() {
		t.Error("zero Saddle should not be Valid")
	}
	assertPanics(t, "zero Saddle BRP", func() { _ = zero.BRP() })
	assertPanics(t, "zero Saddle LocalSketch", func() { _ = zero.LocalSketch() })
}

func TestOpenRailClampJointSketchesAndStaticVsDynamic(t *testing.T) {
	saddle, err := parts.NewSaddle(sqlab610Dims())
	if err != nil {
		t.Fatalf("NewSaddle: %v", err)
	}

	sag := pose.NewVector(parts.SeatpostLocal, -6, 5)
	post, err := parts.NewLinkagePost(350, 100, 250, 7, 30, sag)
	if err != nil {
		t.Fatalf("NewLinkagePost: %v", err)
	}
	dof, err := parts.OpenRailClamp(post.RailClamp(bounds.Dynamic), saddle)
	if err != nil {
		t.Fatalf("OpenRailClamp: %v", err)
	}
	allowed := dof.AllowedRailOffset()
	assertNear(t, "allowed min", allowed.Min(), -15.0, 1e-12)
	assertNear(t, "allowed max", allowed.Max(), 15.0, 1e-12)

	joint := dof.RailSlideJoint(-100)
	if joint.Field() != bounds.InputSaddleRailOffset ||
		joint.ParentSystem() != parts.RailClampLocal ||
		joint.ChildSystem() != parts.SaddleLocal ||
		joint.StepPerMm().X() != -1 || joint.StepPerMm().Y() != 0 {
		t.Errorf("unexpected RailSlideJoint: %+v", joint)
	}
	assertPanics(t, "RailSlideJoint NaN turn", func() {
		_ = dof.RailSlideJoint(pose.Deg(math.NaN()))
	})

	wideClamp := post.RailClamp(bounds.Static)
	wideClamp.ClampLengthMm = 65
	if _, err := parts.OpenRailClamp(wideClamp, saddle); err == nil {
		t.Error("clamp wider than rails: want error")
	}

	var inputErr *bounds.InputError
	if _, err := dof.Clamp(15.1, -100); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputSaddleRailOffset {
		t.Errorf("rail offset > max = %v, want InputSaddleRailOffset", err)
	}
	if _, err := dof.Clamp(0, pose.Deg(math.NaN())); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputSaddleRailPitch {
		t.Errorf("NaN rail turn = %v, want InputSaddleRailPitch", err)
	}

	collarInFrame := pose.NewPose(pose.NewPoint(parts.FrameLocal, -120, 470), 105).Anchor(parts.SeatTubeCollar)
	frameRange, _ := bounds.NewBoundedRange(100, 290, "frame min", "frame max")
	postDoF, err := parts.MateSeatpost(parts.SeatTubeSocket{CollarInFrame: collarInFrame, AllowedInsertion: frameRange}, post)
	if err != nil {
		t.Fatalf("MateSeatpost: %v", err)
	}
	clampedPost, err := postDoF.Clamp(150)
	if err != nil {
		t.Fatalf("postDoF.Clamp: %v", err)
	}

	frameToDynamic := pose.NewTransform(parts.FrameLocal, bounds.DynamicWorld, pose.Origin(bounds.DynamicWorld), -2.0)
	frameToStatic := pose.NewTransform(parts.FrameLocal, bounds.StaticWorld, pose.Origin(bounds.StaticWorld), -0.5)
	dynPost := clampedPost.PlaceInWorld(frameToDynamic)
	statPost := clampedPost.PlaceInWorld(frameToStatic)

	railTurn := parts.RailTurnForWorldPitch(dynPost.CradleInWorld.HeadingInDst(), 5.0)
	clampedHead, err := dof.Clamp(10.0, railTurn)
	if err != nil {
		t.Fatalf("dof.Clamp: %v", err)
	}

	// Head-clamp sketch lives in RailClampLocal; passive saddle sketch lives in SaddleLocal.
	clampSketch := clampedHead.ClampSketch()
	if len(clampSketch.Spans) != 1 || len(clampSketch.Segments) != 0 {
		t.Fatalf("ClampSketch = %+v", clampSketch)
	}
	if clampSketch.Spans[0].Kind != parts.SpanRailClamp ||
		clampSketch.Spans[0].Axis.CoordinateSystem() != parts.RailClampLocal ||
		clampSketch.Spans[0].StartMm != -15.0 || clampSketch.Spans[0].LengthMm != 30.0 {
		t.Errorf("unexpected SpanRailClamp: %+v", clampSketch.Spans[0])
	}

	dynSaddle := clampedHead.Place(dynPost.CradleInWorld)
	statSaddle := clampedHead.Place(statPost.CradleInWorld)

	if dynSaddle.RailClampInTarget.Src() != parts.RailClampLocal || dynSaddle.SaddleInTarget.Src() != parts.SaddleLocal {
		t.Errorf("unexpected placement transforms: %s, %s", dynSaddle.RailClampInTarget.Src(), dynSaddle.SaddleInTarget.Src())
	}
	assertNear(t, "dynamic RailClamp heading", float64(dynSaddle.RailClamp.HeadingDeg()), 5.0, 1e-12)
	assertNear(t, "dynamic BRP heading", float64(dynSaddle.BRP.HeadingDeg()), 5.0, 1e-12)
	assertNear(t, "static RailClamp heading", float64(statSaddle.RailClamp.HeadingDeg()), 6.5, 1e-12)
	assertNear(t, "static BRP heading", float64(statSaddle.BRP.HeadingDeg()), 6.5, 1e-12)

	// Projecting ClampSketch through RailClampInTarget stays centered on RailPivot,
	// while projecting Saddle.LocalSketch through SaddleInTarget slides rearward by 10 mm along +5° rails.
	clampPoseInWorld := dynSaddle.RailClampInTarget.ApplyPose(clampSketch.Spans[0].Axis)
	railPoseInWorld := dynSaddle.SaddleInTarget.ApplyPose(saddle.LocalSketch().Spans[0].Axis)
	assertNear(t, "clamp jaw center == RailPivot", clampPoseInWorld.Origin().DistanceTo(dynSaddle.RailPivot.Origin()), 0, 1e-12)
	assertNear(t, "rail center == RailCenter", railPoseInWorld.Origin().DistanceTo(dynSaddle.RailCenter.Origin()), 0, 1e-12)
	assertNear(t, "clamp jaw to rail center slide", clampPoseInWorld.Origin().DistanceTo(railPoseInWorld.Origin()), 10.0, 1e-12)

	assertPanics(t, "OpenRailClamp zero Saddle", func() {
		_, _ = parts.OpenRailClamp(post.RailClamp(bounds.Static), parts.Saddle{})
	})
	assertPanics(t, "OpenRailClamp wrong Src", func() {
		bad := pose.NewTransform(parts.SteererLocal, parts.FrameLocal, pose.Origin(parts.FrameLocal), 0)
		_, _ = parts.OpenRailClamp(parts.RailClampPort{CradleInParent: bad, ClampLengthMm: 30}, saddle)
	})
	assertPanics(t, "RailTurnForWorldPitch FrameLocal", func() {
		_ = parts.RailTurnForWorldPitch(pose.NewHeading(parts.FrameLocal, 105), 0)
	})
	assertPanics(t, "ClampedRailHead.Place wrong Src", func() {
		wrong := pose.NewTransform(parts.SteererLocal, bounds.DynamicWorld, pose.Origin(bounds.DynamicWorld), 0)
		_ = clampedHead.Place(wrong)
	})
}
