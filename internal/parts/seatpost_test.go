package parts_test

import (
	"errors"
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func redshiftPostSpec() testPostSpec {
	return testPostSpec{TotalLengthMm: 350, MaxInsertionMm: 250, MinInsertionMm: 100, SetbackMm: 12, RailClampLengthMm: 30}
}

func seatpostInsertionBounds(frame parts.FrameDimensions, post testPostSpec) (minIns, maxIns float64, err error) {
	socket, err := seatTubeSocketFromDims(frame)
	if err != nil {
		return 0, 0, err
	}
	rigid, err := parts.NewRigidPost(post.TotalLengthMm, post.MinInsertionMm, post.MaxInsertionMm, post.SetbackMm, post.RailClampLengthMm)
	if err != nil {
		return 0, 0, err
	}
	dof, err := parts.MateSeatpost(socket, rigid)
	if err != nil {
		return 0, 0, err
	}
	allowed := dof.AllowedInsertion()
	return allowed.Min(), allowed.Max(), nil
}

func TestSeatpostInsertionBounds(t *testing.T) {
	frame := fenrirSizeLDims()
	uncapped := fenrirSizeLDims()
	uncapped.MaxPostInsertionMm = 0
	uncapped.SeatTubeLengthMm = 260
	uncapped.MinFrameInsertionMm = 125

	for _, tc := range []struct {
		name     string
		frame    parts.FrameDimensions
		post     testPostSpec
		min, max float64
	}{
		{"Fenrir with the generic post", frame, genericPostSpec(0), 100, 290},
		{"Fenrir with the Redshift", frame, redshiftPostSpec(), 100, 250},
		{"260 mm C-T, no frame cap, frame minimum 125", uncapped, genericPostSpec(0), 125, 240},
	} {
		lo, hi, err := seatpostInsertionBounds(tc.frame, tc.post)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if lo != tc.min || hi != tc.max {
			t.Errorf("%s: bounds = [%v, %v], want [%v, %v]", tc.name, lo, hi, tc.min, tc.max)
		}
	}

	pinned := frame
	pinned.MinFrameInsertionMm = 290
	lo, hi, err := seatpostInsertionBounds(pinned, genericPostSpec(0))
	if err != nil || lo != 290 || hi != 290 {
		t.Errorf("pinned bounds = [%v, %v], %v; want [290, 290]", lo, hi, err)
	}

	for _, tc := range []struct {
		name  string
		frame func(*parts.FrameDimensions)
		post  func(*testPostSpec)
	}{
		{"frame minimum above the cap", func(f *parts.FrameDimensions) { f.MinFrameInsertionMm = 291 }, nil},
		{"negative frame minimum", func(f *parts.FrameDimensions) { f.MinFrameInsertionMm = -1 }, nil},
		{"negative frame cap", func(f *parts.FrameDimensions) { f.MaxPostInsertionMm = -1 }, nil},
		{"NaN frame cap", func(f *parts.FrameDimensions) { f.MaxPostInsertionMm = math.NaN() }, nil},
		{"zero C-T length", func(f *parts.FrameDimensions) { f.SeatTubeLengthMm = 0 }, nil},
		{"C-T length too short for the fallback cap", func(f *parts.FrameDimensions) { f.MaxPostInsertionMm, f.SeatTubeLengthMm = 0, 110 }, nil},
		{"NaN total length", nil, func(p *testPostSpec) { p.TotalLengthMm = math.NaN() }},
		{"infinite maximum insertion", nil, func(p *testPostSpec) { p.MaxInsertionMm = math.Inf(1) }},
		{"maximum insertion equals total length", nil, func(p *testPostSpec) { p.MaxInsertionMm = p.TotalLengthMm }},
		{"zero minimum insertion", nil, func(p *testPostSpec) { p.MinInsertionMm = 0 }},
		{"minimum above maximum", nil, func(p *testPostSpec) { p.MinInsertionMm = p.MaxInsertionMm + 1 }},
		{"negative setback", nil, func(p *testPostSpec) { p.SetbackMm = -1 }},
		{"zero clamp length", nil, func(p *testPostSpec) { p.RailClampLengthMm = 0 }},
	} {
		f, p := frame, genericPostSpec(0)
		if tc.frame != nil {
			tc.frame(&f)
		}
		if tc.post != nil {
			tc.post(&p)
		}
		if _, _, err := seatpostInsertionBounds(f, p); err == nil {
			t.Errorf("%s: want error", tc.name)
		}
	}

	var inputErr *bounds.InputError
	badSetback := genericPostSpec(-1)
	if _, _, err := seatpostInsertionBounds(frame, badSetback); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputSeatpostSetback {
		t.Errorf("negative setback error = %v, want InputSeatpostSetback", err)
	}
}

func TestPlaceSeatpostInsertionEndpoints(t *testing.T) {
	top := pose.NewPose(pose.Origin(bounds.DynamicWorld), 105)
	frame := fenrirSizeLDims()
	spec := genericPostSpec(0)
	for _, tc := range []struct {
		insertion, exposed float64
		ok                 bool
	}{
		{100, 300, true},
		{290, 110, true},
		{99.999, 0, false},
		{290.001, 0, false},
		{math.NaN(), 0, false},
		{math.Inf(1), 0, false},
	} {
		placed, err := placeSeatpost(top, frame, spec, tc.insertion)
		if tc.ok {
			if err != nil {
				t.Errorf("insertion %v: %v", tc.insertion, err)
				continue
			}
			assertNear(t, "exposed length", top.Origin().DistanceTo(placed.ShaftTop.Origin()), tc.exposed, 1e-9)
			continue
		}
		var inputErr *bounds.InputError
		if !errors.As(err, &inputErr) || inputErr.Field != bounds.InputSeatpostInsertion {
			t.Errorf("insertion %v: error = %v, want InputSeatpostInsertion", tc.insertion, err)
		}
	}
}

func TestPlaceSeatpostUsesFrameInsertionLimits(t *testing.T) {
	top := pose.NewPose(pose.Origin(bounds.DynamicWorld), 105)
	uncapped := fenrirSizeLDims()
	uncapped.MaxPostInsertionMm = 0
	withMinimum := fenrirSizeLDims()
	withMinimum.MinFrameInsertionMm = 125
	noSeatTube := fenrirSizeLDims()
	noSeatTube.SeatTubeLengthMm = 0
	for _, tc := range []struct {
		name      string
		frame     parts.FrameDimensions
		insertion float64
		ok        bool
		field     bounds.InputField
	}{
		{"300 mm within the post's 365 mm on an uncapped frame", uncapped, 300, true, ""},
		{"365 mm at the post maximum on an uncapped frame", uncapped, 365, true, ""},
		{"365.001 mm past the post maximum", uncapped, 365.001, false, bounds.InputSeatpostInsertion},
		{"300 mm past the Fenrir's 290 mm cap", fenrirSizeLDims(), 300, false, bounds.InputSeatpostInsertion},
		{"110 mm below a 125 mm frame minimum", withMinimum, 110, false, bounds.InputSeatpostInsertion},
		{"125 mm at the frame minimum", withMinimum, 125, true, ""},
		{"invalid frame seat tube", noSeatTube, 200, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := placeSeatpost(top, tc.frame, genericPostSpec(0), tc.insertion)
			if tc.ok {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("want error")
			}
			var inputErr *bounds.InputError
			if tc.field != "" && (!errors.As(err, &inputErr) || inputErr.Field != tc.field) {
				t.Errorf("error = %v, want %s", err, tc.field)
			}
		})
	}
}

func TestRigidPostIsolatedAndSetbackJoint(t *testing.T) {
	post, err := parts.NewRigidPost(400, 100, 365, 15, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	if post.TotalLengthMm() != 400 || post.SetbackMm() != 15 || post.RailClampLengthMm() != 30 {
		t.Errorf("unexpected rigid post dimensions: total=%v setback=%v clamp=%v",
			post.TotalLengthMm(), post.SetbackMm(), post.RailClampLengthMm())
	}
	limits := post.InsertionLimits()
	if limits.Min() != 100 || limits.Max() != 365 ||
		limits.MinSource() != "seatpost min insertion" || limits.MaxSource() != "seatpost max insertion" {
		t.Errorf("unexpected limits: %+v", limits)
	}

	// RigidSetbackJoint matches RigidPost.RailClamp cradle transform exactly.
	setbackJoint, err := parts.RigidSetbackJoint(400)
	if err != nil {
		t.Fatalf("RigidSetbackJoint: %v", err)
	}
	if setbackJoint.Field() != bounds.InputSeatpostSetback ||
		setbackJoint.ParentSystem() != parts.SeatpostLocal ||
		setbackJoint.ChildSystem() != parts.SeatpostCradle {
		t.Errorf("unexpected RigidSetbackJoint metadata: %+v", setbackJoint)
	}
	setbackTf, status, err := setbackJoint.Bind(15)
	if err != nil || status.Value != 15 {
		t.Fatalf("setbackJoint.Bind(15) = %+v, %v", status, err)
	}

	for _, state := range []bounds.LoadState{bounds.Static, bounds.Dynamic} {
		clamp := post.RailClamp(state)
		if clamp.ClampLengthMm != 30 {
			t.Errorf("%s clamp length = %v, want 30", state, clamp.ClampLengthMm)
		}
		if clamp.CradleInParent != setbackTf {
			t.Errorf("%s CradleInParent = %+v, want %+v", state, clamp.CradleInParent, setbackTf)
		}
	}

	if _, err := parts.RigidSetbackJoint(0); err == nil {
		t.Error("RigidSetbackJoint(0): want error")
	}

	var inputErr *bounds.InputError
	if _, err := parts.NewRigidPost(400, 100, 365, -1, 30); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputSeatpostSetback {
		t.Errorf("negative setback error = %v, want InputSeatpostSetback", err)
	}
	for _, tc := range []struct {
		name                           string
		total, minI, maxI, setb, clamp float64
	}{
		{"NaN total", math.NaN(), 100, 365, 0, 30},
		{"Inf max", 400, 100, math.Inf(1), 0, 30},
		{"zero min", 400, 0, 365, 0, 30},
		{"min > max", 400, 366, 365, 0, 30},
		{"max == total", 400, 100, 400, 0, 30},
		{"NaN setback", 400, 100, 365, math.NaN(), 30},
		{"zero clamp", 400, 100, 365, 0, 0},
	} {
		if _, err := parts.NewRigidPost(tc.total, tc.minI, tc.maxI, tc.setb, tc.clamp); err == nil {
			t.Errorf("%s: want error", tc.name)
		}
	}

	var zero parts.RigidPost
	assertPanics(t, "zero RigidPost RailClamp", func() { _ = zero.RailClamp(bounds.Static) })
	assertPanics(t, "RigidPost invalid LoadState", func() { _ = post.RailClamp(bounds.LoadState("")) })
}

func TestLinkagePostStaticVsDynamic(t *testing.T) {
	sag := pose.NewVector(parts.SeatpostLocal, -6, 5)
	post, err := parts.NewLinkagePost(350, 100, 250, 7, 30, sag)
	if err != nil {
		t.Fatalf("NewLinkagePost: %v", err)
	}
	if post.TotalLengthMm() != 350 || post.StaticSetbackMm() != 7 || post.RailClampLengthMm() != 30 {
		t.Errorf("unexpected linkage post dimensions")
	}
	if post.SagStep().X() != -6 || post.SagStep().Y() != 5 {
		t.Errorf("SagStep = (%v, %v), want (-6, 5)", post.SagStep().X(), post.SagStep().Y())
	}

	staticClamp := post.RailClamp(bounds.Static)
	dynamicClamp := post.RailClamp(bounds.Dynamic)

	staticOrigin := staticClamp.CradleInParent.OriginInDst()
	dynamicOrigin := dynamicClamp.CradleInParent.OriginInDst()
	assertNear(t, "static X", staticOrigin.X(), 350, 1e-12)
	assertNear(t, "static Y", staticOrigin.Y(), 7, 1e-12)
	assertNear(t, "dynamic X", dynamicOrigin.X(), 344, 1e-12)
	assertNear(t, "dynamic Y", dynamicOrigin.Y(), 12, 1e-12)

	if _, err := parts.NewLinkagePost(350, 100, 250, 7, 30, pose.NewVector(parts.SeatpostLocal, math.NaN(), 5)); err == nil {
		t.Error("NaN sagStep: want error")
	}
	if _, err := parts.NewLinkagePost(350, 100, 250, 7, 30, pose.NewVector(parts.SeatpostLocal, -350, 5)); err == nil {
		t.Error("sagStep reaching shaft bottom: want error")
	}

	assertPanics(t, "wrong CoordinateSystem sagStep", func() {
		_, _ = parts.NewLinkagePost(350, 100, 250, 7, 30, pose.NewVector(parts.FrameLocal, -6, 5))
	})
	assertPanics(t, "zero sagStep", func() {
		_, _ = parts.NewLinkagePost(350, 100, 250, 7, 30, pose.Vector{})
	})
	assertPanics(t, "LinkagePost invalid LoadState", func() {
		_ = post.RailClamp(bounds.LoadState("bad"))
	})
}

func TestMateSeatpostJointsSketchesAndPlacement(t *testing.T) {
	collarInFrame := pose.NewPose(pose.NewPoint(parts.FrameLocal, -120, 470), 105).Anchor(parts.SeatTubeCollar)
	frameRange, err := bounds.NewBoundedRange(125, 290, "frame min insertion", "frame max insertion")
	if err != nil {
		t.Fatalf("frameRange: %v", err)
	}
	socket := parts.SeatTubeSocket{
		CollarInFrame:    collarInFrame,
		AllowedInsertion: frameRange,
	}

	sag := pose.NewVector(parts.SeatpostLocal, -6, 5)
	linkage, err := parts.NewLinkagePost(350, 100, 250, 7, 30, sag)
	if err != nil {
		t.Fatalf("NewLinkagePost: %v", err)
	}
	dof, err := parts.MateSeatpost(socket, linkage)
	if err != nil {
		t.Fatalf("MateSeatpost: %v", err)
	}
	if dof.Seatpost() != parts.Seatpost(linkage) {
		t.Errorf("SeatpostDoF.Seatpost() did not preserve value collaborator")
	}
	joint := dof.InsertionJoint()
	if joint.Field() != bounds.InputSeatpostInsertion ||
		joint.ParentSystem() != parts.SeatTubeCollar ||
		joint.ChildSystem() != parts.SeatpostLocal ||
		joint.StepPerMm().X() != -1 || joint.StepPerMm().Y() != 0 {
		t.Errorf("unexpected InsertionJoint: %+v", joint)
	}
	allowed := dof.AllowedInsertion()
	if allowed.Min() != 125 || allowed.Max() != 250 ||
		allowed.MinSource() != "frame min insertion" || allowed.MaxSource() != "seatpost max insertion" {
		t.Errorf("allowed = %+v", allowed)
	}

	shortRange, _ := bounds.NewBoundedRange(0, 90, "frame min insertion", "frame seat tube clearance")
	shortSocket := parts.SeatTubeSocket{CollarInFrame: collarInFrame, AllowedInsertion: shortRange}
	if _, err := parts.MateSeatpost(shortSocket, linkage); err == nil {
		t.Error("incompatible socket/post should fail at MateSeatpost time")
	}
	if _, err := parts.MateSeatpost(socket, nil); err == nil {
		t.Error("nil post: want error")
	}
	if _, err := parts.MateSeatpost(parts.SeatTubeSocket{CollarInFrame: collarInFrame}, linkage); err == nil {
		t.Error("uninitialized AllowedInsertion: want error")
	}
	assertPanics(t, "wrong CollarInFrame Src", func() {
		bad := pose.NewPose(pose.NewPoint(parts.FrameLocal, 0, 0), 105).Anchor(parts.SteererLocal)
		_, _ = parts.MateSeatpost(parts.SeatTubeSocket{CollarInFrame: bad, AllowedInsertion: frameRange}, linkage)
	})

	clamped, err := dof.Clamp(150)
	if err != nil {
		t.Fatalf("Clamp(150): %v", err)
	}
	if clamped.Seatpost() != parts.Seatpost(linkage) {
		t.Errorf("ClampedSeatpost.Seatpost() did not preserve value collaborator")
	}
	assertNear(t, "ExposedMm", clamped.ExposedMm(), 200, 1e-12)

	// CollarSketch emits SegSeatpostShaft [0, 200] and SegSeatpostSetback to state's cradle origin.
	statSketch := clamped.CollarSketch(bounds.Static)
	dynSketch := clamped.CollarSketch(bounds.Dynamic)
	if len(statSketch.Segments) != 2 || statSketch.Segments[0].Kind != parts.SegSeatpostShaft || statSketch.Segments[1].Kind != parts.SegSeatpostSetback {
		t.Fatalf("unexpected CollarSketch: %+v", statSketch)
	}
	assertNear(t, "shaft To.X", statSketch.Segments[0].To.X(), 200, 1e-12)
	assertNear(t, "static setback To.X", statSketch.Segments[1].To.X(), 200, 1e-12)
	assertNear(t, "static setback To.Y", statSketch.Segments[1].To.Y(), 7, 1e-12)
	assertNear(t, "dynamic setback To.X", dynSketch.Segments[1].To.X(), 194, 1e-12)
	assertNear(t, "dynamic setback To.Y", dynSketch.Segments[1].To.Y(), 12, 1e-12)

	frameToStatic := pose.NewTransform(parts.FrameLocal, bounds.StaticWorld, pose.Origin(bounds.StaticWorld), -2.5)
	frameToDynamic := pose.NewTransform(parts.FrameLocal, bounds.DynamicWorld, pose.Origin(bounds.DynamicWorld), -2.5)
	staticPlaced := clamped.PlaceInWorld(frameToStatic)
	dynamicPlaced := clamped.PlaceInWorld(frameToDynamic)

	assertNear(t, "exposed distance", staticPlaced.SeatTubeTop.Origin().DistanceTo(staticPlaced.ShaftTop.Origin()), 200, 1e-12)
	assertNear(t, "shaft top X invariant across states", dynamicPlaced.ShaftTop.Origin().X(), staticPlaced.ShaftTop.Origin().X(), 1e-12)
	assertNear(t, "shaft top Y invariant across states", dynamicPlaced.ShaftTop.Origin().Y(), staticPlaced.ShaftTop.Origin().Y(), 1e-12)
	if staticPlaced.CradleInWorld.Src() != parts.SeatpostCradle || staticPlaced.CradleInWorld.Dst() != bounds.StaticWorld {
		t.Errorf("static CradleInWorld systems = %s -> %s", staticPlaced.CradleInWorld.Src(), staticPlaced.CradleInWorld.Dst())
	}

	assertPanics(t, "PlaceInWorld UnpitchedChart Dst", func() {
		chart := pose.NewTransform(parts.FrameLocal, bounds.UnpitchedChart, pose.Origin(bounds.UnpitchedChart), 0)
		_ = clamped.PlaceInWorld(chart)
	})
}

type fakePost struct {
	totalLengthMm float64
	limits        bounds.BoundedRange
	staticClamp   parts.RailClampPort
	dynamicClamp  parts.RailClampPort
}

func (f fakePost) TotalLengthMm() float64               { return f.totalLengthMm }
func (f fakePost) InsertionLimits() bounds.BoundedRange { return f.limits }
func (f fakePost) RailClamp(s bounds.LoadState) parts.RailClampPort {
	if s == bounds.Static {
		return f.staticClamp
	}
	return f.dynamicClamp
}

func TestMateSeatpostValidatesCustomImplementations(t *testing.T) {
	collarInFrame := pose.NewPose(pose.NewPoint(parts.FrameLocal, -120, 470), 105).Anchor(parts.SeatTubeCollar)
	frameRange, _ := bounds.NewBoundedRange(100, 290, "frame min insertion", "frame max insertion")
	socket := parts.SeatTubeSocket{CollarInFrame: collarInFrame, AllowedInsertion: frameRange}

	goodClamp := parts.RailClampPort{
		CradleInParent: pose.NewTransform(parts.SeatpostCradle, parts.SeatpostLocal, pose.NewPoint(parts.SeatpostLocal, 350, 0), 0),
		ClampLengthMm:  30,
	}
	goodLimits, _ := bounds.NewBoundedRange(100, 250, "post min", "post max")

	for _, tc := range []struct {
		name string
		post fakePost
	}{
		{"uninitialized limits", fakePost{totalLengthMm: 350, staticClamp: goodClamp, dynamicClamp: goodClamp}},
		{"non-finite total length", fakePost{totalLengthMm: math.Inf(1), limits: goodLimits, staticClamp: goodClamp, dynamicClamp: goodClamp}},
		{"max insertion >= total length", fakePost{totalLengthMm: 250, limits: goodLimits, staticClamp: goodClamp, dynamicClamp: goodClamp}},
		{"zero clamp length", fakePost{totalLengthMm: 350, limits: goodLimits, staticClamp: parts.RailClampPort{CradleInParent: goodClamp.CradleInParent, ClampLengthMm: 0}, dynamicClamp: goodClamp}},
		{"non-finite cradle origin", fakePost{totalLengthMm: 350, limits: goodLimits, staticClamp: goodClamp, dynamicClamp: parts.RailClampPort{CradleInParent: pose.NewTransform(parts.SeatpostCradle, parts.SeatpostLocal, pose.NewPoint(parts.SeatpostLocal, math.NaN(), 0), 0), ClampLengthMm: 30}}},
	} {
		if _, err := parts.MateSeatpost(socket, tc.post); err == nil {
			t.Errorf("%s: want error", tc.name)
		}
	}

	assertPanics(t, "wrong clamp CoordinateSystem", func() {
		badClamp := parts.RailClampPort{
			CradleInParent: pose.NewTransform(parts.SteererLocal, parts.FrameLocal, pose.Origin(parts.FrameLocal), 0),
			ClampLengthMm:  30,
		}
		_, _ = parts.MateSeatpost(socket, fakePost{totalLengthMm: 350, limits: goodLimits, staticClamp: badClamp, dynamicClamp: goodClamp})
	})
}

func TestPostRotationInFrame(t *testing.T) {
	collarInFrame := pose.NewPose(pose.NewPoint(parts.FrameLocal, -120, 470), 105).Anchor(parts.SeatTubeCollar)
	frameRange, _ := bounds.NewBoundedRange(100, 290, "frame min insertion", "frame max insertion")
	socket := parts.SeatTubeSocket{CollarInFrame: collarInFrame, AllowedInsertion: frameRange}

	rotation := socket.PostRotationInFrame()
	if rotation.Src() != parts.SeatpostLocal || rotation.Dst() != parts.FrameLocal {
		t.Fatalf("PostRotationInFrame systems = %s → %s", rotation.Src(), rotation.Dst())
	}

	// The rotation matches the clamped post's full transform at any insertion.
	post, err := parts.NewRigidPost(350, 100, 250, 12, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	dof, err := parts.MateSeatpost(socket, post)
	if err != nil {
		t.Fatalf("MateSeatpost: %v", err)
	}
	step := pose.NewVector(parts.SeatpostLocal, -4.3, 5.5)
	for _, insertionMm := range []float64{100, 175, 250} {
		clamped, err := dof.Clamp(insertionMm)
		if err != nil {
			t.Fatalf("Clamp(%v): %v", insertionMm, err)
		}
		postInFrame := pose.Compose(clamped.PostInCollar(), socket.CollarInFrame)
		assertNear(t, "rotation vs. clamped transform", rotation.ApplyVector(step).Sub(postInFrame.ApplyVector(step)).Norm(), 0, 1e-12)
	}

	assertPanics(t, "zero socket", func() { _ = parts.SeatTubeSocket{}.PostRotationInFrame() })
	assertPanics(t, "wrong CollarInFrame Src", func() {
		bad := pose.NewPose(pose.NewPoint(parts.FrameLocal, 0, 0), 105).Anchor(parts.SteererLocal)
		_ = parts.SeatTubeSocket{CollarInFrame: bad, AllowedInsertion: frameRange}.PostRotationInFrame()
	})
}

func TestPostSagStep(t *testing.T) {
	rigid, err := parts.NewRigidPost(350, 100, 250, 12, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	linkage, err := parts.NewLinkagePost(350, 100, 250, 7, 30, pose.NewVector(parts.SeatpostLocal, -4.3, 5.5))
	if err != nil {
		t.Fatalf("NewLinkagePost: %v", err)
	}
	for _, tc := range []struct {
		name         string
		post         parts.Seatpost
		wantX, wantY float64
	}{
		{"rigid", rigid, 0, 0},
		{"linkage", linkage, -4.3, 5.5},
	} {
		step, err := parts.PostSagStep(tc.post)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if step.CoordinateSystem() != parts.SeatpostLocal {
			t.Errorf("%s: step system = %s, want %s", tc.name, step.CoordinateSystem(), parts.SeatpostLocal)
		}
		assertNear(t, tc.name+" step X", step.X(), tc.wantX, 1e-12)
		assertNear(t, tc.name+" step Y", step.Y(), tc.wantY, 1e-12)
	}

	limits, _ := bounds.NewBoundedRange(100, 250, "post min", "post max")
	cradle := func(x, y float64, turn pose.Deg) parts.RailClampPort {
		return parts.RailClampPort{
			CradleInParent: pose.NewTransform(parts.SeatpostCradle, parts.SeatpostLocal, pose.NewPoint(parts.SeatpostLocal, x, y), turn),
			ClampLengthMm:  30,
		}
	}
	tilting := fakePost{totalLengthMm: 350, limits: limits, staticClamp: cradle(350, 7, 0), dynamicClamp: cradle(346, 12, -2)}
	if _, err := parts.PostSagStep(tilting); err == nil {
		t.Error("tilting post: want error")
	}
	fullTurn := fakePost{totalLengthMm: 350, limits: limits, staticClamp: cradle(350, 7, 0), dynamicClamp: cradle(346, 12, 360)}
	step, err := parts.PostSagStep(fullTurn)
	if err != nil {
		t.Errorf("full-turn cradle heading: %v", err)
	} else {
		assertNear(t, "full-turn step X", step.X(), -4, 1e-12)
		assertNear(t, "full-turn step Y", step.Y(), 5, 1e-12)
	}
	nonFinite := fakePost{totalLengthMm: 350, limits: limits, staticClamp: cradle(350, 7, 0), dynamicClamp: cradle(math.NaN(), 12, 0)}
	if _, err := parts.PostSagStep(nonFinite); err == nil {
		t.Error("non-finite dynamic cradle: want error")
	}
	if _, err := parts.PostSagStep(nil); err == nil {
		t.Error("nil post: want error")
	}
	assertPanics(t, "wrong clamp CoordinateSystem", func() {
		bad := parts.RailClampPort{
			CradleInParent: pose.NewTransform(parts.SteererLocal, parts.FrameLocal, pose.Origin(parts.FrameLocal), 0),
			ClampLengthMm:  30,
		}
		_, _ = parts.PostSagStep(fakePost{totalLengthMm: 350, limits: limits, staticClamp: bad, dynamicClamp: cradle(350, 7, 0)})
	})
}
