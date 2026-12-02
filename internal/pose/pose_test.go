package pose_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/pose"
)

var (
	testWorld   = pose.NewCoordinateSystem("test:world")
	staticWorld = pose.NewCoordinateSystem("test:static_world")
	postLocal   = pose.NewCoordinateSystem("test:post_local")
	cradleLocal = pose.NewCoordinateSystem("test:cradle_local")
	railClamp   = pose.NewCoordinateSystem("test:rail_clamp")
	saddleLocal = pose.NewCoordinateSystem("test:saddle_local")
)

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

func assertPanicsWith(t *testing.T, name, wantSubstr string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("%s: expected panic containing %q, did not panic", name, wantSubstr)
		}
		if wantSubstr != "" {
			msg, ok := r.(string)
			if !ok || !strings.Contains(msg, wantSubstr) {
				t.Fatalf("%s: panic = %v, want string containing %q", name, r, wantSubstr)
			}
		}
	}()
	fn()
}

func TestPoseImmutabilityAndBranching(t *testing.T) {
	root := pose.NewPose(pose.NewPoint(testWorld, 10, 20), 90)

	a := root.Advance(50)
	b := root.Turn(-90).Advance(30)

	// Root must be unchanged.
	assertNear(t, "root.X", root.Origin().X(), 10, 1e-9)
	assertNear(t, "root.Y", root.Origin().Y(), 20, 1e-9)
	assertNear(t, "root.Heading", float64(root.HeadingDeg()), 90, 1e-9)

	// Branch A: moved +50 along +Y.
	assertNear(t, "a.X", a.Origin().X(), 10, 1e-9)
	assertNear(t, "a.Y", a.Origin().Y(), 70, 1e-9)

	// Branch B: turned -90 to 0° (+X), moved +30 along +X.
	assertNear(t, "b.X", b.Origin().X(), 40, 1e-9)
	assertNear(t, "b.Y", b.Origin().Y(), 20, 1e-9)
	assertNear(t, "b.Heading", float64(b.HeadingDeg()), 0, 1e-9)
}

func TestAdvanceTurnChain(t *testing.T) {
	p := pose.OriginPose(testWorld).Turn(60).Advance(10).Turn(-30).Advance(20)
	// 10 along 60°, then 20 along 30°.
	wantX := 10*math.Cos(60*math.Pi/180) + 20*math.Cos(30*math.Pi/180)
	wantY := 10*math.Sin(60*math.Pi/180) + 20*math.Sin(30*math.Pi/180)
	assertNear(t, "X", p.Origin().X(), wantX, 1e-12)
	assertNear(t, "Y", p.Origin().Y(), wantY, 1e-12)
	assertNear(t, "Heading", float64(p.HeadingDeg()), 30, 1e-12)
}

func TestPointAngleToAndDistanceTo(t *testing.T) {
	// At 90° heading (+Y is local +X, -X is local +Y).
	p0 := pose.NewPose(pose.NewPoint(testWorld, 10, 20), 90)
	p1 := p0.Advance(30).Turn(90).Advance(40).Turn(-90)

	// World delta = (-40, +30) -> origin = (-30, 50).
	assertNear(t, "p1.X", p1.Origin().X(), -30, 1e-9)
	assertNear(t, "p1.Y", p1.Origin().Y(), 50, 1e-9)
	assertNear(t, "p1.Heading", float64(p1.HeadingDeg()), 90, 1e-9)
	start, end := p0.Origin(), p1.Origin()
	assertNear(t, "distance", start.DistanceTo(end), 50, 1e-9)
	assertNear(t, "vertical offset", start.VerticalOffsetTo(end), 30, 1e-9)
	assertNear(t, "reverse vertical offset", end.VerticalOffsetTo(start), -30, 1e-9)
	assertNear(t, "vertical offset to self", start.VerticalOffsetTo(start), 0, 1e-12)
	assertNear(t, "angle", float64(start.AngleTo(end).Deg()), 180.0-math.Atan2(30, 40)*180.0/math.Pi, 1e-9)
}

func TestPointDisplacements(t *testing.T) {
	start := pose.NewPoint(testWorld, 10, 20)
	end := pose.NewPoint(testWorld, 7, 24)
	move := start.OffsetTo(end)
	if want := pose.NewVector(testWorld, -3, 4); move != want {
		t.Fatalf("offset = %v, want %v", move, want)
	}
	if got := start.Add(move); got != end {
		t.Errorf("translated point = %v, want %v", got, end)
	}
	if got, want := start.Sub(end), pose.NewVector(testWorld, 3, -4); got != want {
		t.Errorf("reverse displacement = %v, want %v", got, want)
	}
	assertNear(t, "displacement norm", move.Norm(), 5, 1e-12)

	adjustment := pose.NewVector(testWorld, 2, -1)
	if got, want := move.Add(adjustment), pose.NewVector(testWorld, -1, 3); got != want {
		t.Errorf("vector sum = %v, want %v", got, want)
	}
	if got, want := move.Sub(adjustment), pose.NewVector(testWorld, -5, 5); got != want {
		t.Errorf("vector difference = %v, want %v", got, want)
	}
	if got, want := move.Scale(2), pose.NewVector(testWorld, -6, 8); got != want {
		t.Errorf("scaled vector = %v, want %v", got, want)
	}
	if got, want := move.Neg(), pose.NewVector(testWorld, 3, -4); got != want {
		t.Errorf("negated vector = %v, want %v", got, want)
	}
	assertNear(t, "dot product", move.Dot(adjustment), -10, 1e-12)
}

func TestVectorHeading(t *testing.T) {
	cases := []struct {
		name   string
		dx, dy float64
		want   float64
	}{
		{"+X", 3, 0, 0},
		{"+Y", 0, 3, 90},
		{"-X", -3, 0, 180},
		{"-Y", 0, -3, -90},
		{"quadrant I", 1, 1, 45},
		{"quadrant II", -1, 1, 135},
		{"quadrant III", -1, -1, -135},
		{"quadrant IV", 1, -1, -45},
	}
	for _, tc := range cases {
		h, ok := pose.NewVector(testWorld, tc.dx, tc.dy).Heading()
		if !ok {
			t.Fatalf("%s: Heading reported not ok", tc.name)
		}
		if h.CoordinateSystem() != testWorld {
			t.Fatalf("%s: coordinate system = %s, want %s", tc.name, h.CoordinateSystem(), testWorld)
		}
		assertNear(t, tc.name, float64(h.Deg()), tc.want, 1e-12)
	}

	h, ok := pose.NewVector(testWorld, 0, 0).Heading()
	if ok || h != (pose.Heading{}) {
		t.Fatalf("zero vector Heading = (%+v, %v), want (zero Heading, false)", h, ok)
	}
}

func TestFaceSetsAbsoluteHeading(t *testing.T) {
	start := pose.NewPose(pose.NewPoint(testWorld, 100, 72), 382.75)
	moved := start.Advance(10)
	faced := moved.Face(pose.NewHeading(testWorld, -90.0))

	assertNear(t, "faced.X", faced.Origin().X(), moved.Origin().X(), 1e-12)
	assertNear(t, "faced.Y", faced.Origin().Y(), moved.Origin().Y(), 1e-12)
	assertNear(t, "faced.Heading", float64(faced.HeadingDeg()), -90.0, 1e-12)
	assertNear(t, "faced.Advance(20).X", faced.Advance(20).Origin().X(), faced.Origin().X(), 1e-9)
	assertNear(t, "faced.Advance(20).Y", faced.Advance(20).Origin().Y(), faced.Origin().Y()-20.0, 1e-9)
	assertNear(t, "start.Heading", float64(start.HeadingDeg()), 382.75, 1e-12)
}

func TestTransformPointVectorAndPose(t *testing.T) {
	p := pose.NewPose(pose.NewPoint(testWorld, 63, -147), 104.75)
	localPoint := pose.NewPoint(postLocal, 30, -14)
	localVector := pose.NewVector(postLocal, 30, -14)
	localPose := pose.NewPose(localPoint, -15)
	transform := p.Anchor(postLocal)

	if transform.Src() != postLocal || transform.Dst() != testWorld {
		t.Fatalf("transform coordinate systems = %s → %s", transform.Src(), transform.Dst())
	}
	if transform.OriginInDst() != p.Origin() || transform.HeadingInDst() != p.Heading() || transform.PoseInDst() != p {
		t.Fatalf("PoseInDst mismatch: got %+v, want %+v", transform.PoseInDst(), p)
	}

	worldPoint := transform.ApplyPoint(localPoint)
	assertNear(t, "transformed point vs. translation", worldPoint.DistanceTo(p.Advance(30).Turn(90).Advance(-14).Origin()), 0, 1e-12)
	worldVector := transform.ApplyVector(localVector)
	assertNear(t, "transformed vector vs. origin displacement", worldVector.Sub(p.Origin().OffsetTo(worldPoint)).Norm(), 0, 1e-12)
	worldPose := transform.ApplyPose(localPose)
	assertNear(t, "transformed pose origin", worldPose.Origin().DistanceTo(worldPoint), 0, 1e-12)
	assertNear(t, "transformed pose heading", float64(worldPose.HeadingDeg()), 104.75-15, 1e-12)

	inv := transform.Inverse()
	assertNear(t, "round-trip point", inv.ApplyPoint(worldPoint).DistanceTo(localPoint), 0, 1e-12)
	assertNear(t, "round-trip vector", inv.ApplyVector(worldVector).Sub(localVector).Norm(), 0, 1e-12)
	roundPose := inv.ApplyPose(worldPose)
	assertNear(t, "round-trip pose origin", roundPose.Origin().DistanceTo(localPoint), 0, 1e-12)
	assertNear(t, "round-trip pose heading", float64(roundPose.HeadingDeg()), -15, 1e-12)
}

func TestComposeRailAndPostTransforms(t *testing.T) {
	seatTubeTop := pose.NewPose(pose.NewPoint(testWorld, -130, 450), 104.75)
	cradleInPost := pose.NewPoint(postLocal, 180, 12)
	railHeading := pose.NewHeading(testWorld, 5)
	railInPost := pose.NewTransform(saddleLocal, postLocal, cradleInPost, railHeading.Sub(seatTubeTop.Heading()))
	railToWorld := pose.Compose(railInPost, seatTubeTop.Anchor(postLocal))

	brpInRail := pose.NewPoint(saddleLocal, 35, 42)
	cradle := seatTubeTop.Advance(cradleInPost.X()).Turn(90).Advance(cradleInPost.Y())
	want := cradle.Face(railHeading).
		Advance(brpInRail.X()).Turn(90).Advance(brpInRail.Y()).Origin()
	assertNear(t, "composed BRP vs. turtle placement", railToWorld.ApplyPoint(brpInRail).DistanceTo(want), 0, 1e-12)
	brpOffset := pose.NewVector(saddleLocal, 35, 42)
	wantOffset := seatTubeTop.Anchor(postLocal).ApplyVector(railInPost.ApplyVector(brpOffset))
	assertNear(t, "composed vector vs. sequential rotation", railToWorld.ApplyVector(brpOffset).Sub(wantOffset).Norm(), 0, 1e-12)
}

func TestTransferClampedSaddle(t *testing.T) {
	dynamicCradle := pose.NewPose(pose.NewPoint(testWorld, -190, 675), 104.75)
	railHeading := pose.NewHeading(testWorld, 5)
	dynamicRail := dynamicCradle.Face(railHeading)
	clampedRailTurn := dynamicRail.Heading().Sub(dynamicCradle.Heading())
	assertNear(t, "measured rail turn", float64(clampedRailTurn), -99.75, 1e-12)
	assertNear(t, "replayed dynamic heading", float64(dynamicCradle.Turn(clampedRailTurn).HeadingDeg()), 5, 1e-12)

	staticCradle := pose.NewPose(pose.NewPoint(staticWorld, -183, 684), 106.25)
	staticRail := staticCradle.Turn(clampedRailTurn)
	assertNear(t, "replayed static heading", float64(staticRail.HeadingDeg()), 6.5, 1e-12)
	dynamicBrp := dynamicRail.Advance(35).Turn(90).Advance(42).Origin()
	want := staticRail.Advance(35).Turn(90).Advance(42).Origin()
	transfer := pose.Compose(dynamicCradle.Anchor(cradleLocal).Inverse(), staticCradle.Anchor(cradleLocal))
	assertNear(t, "transferred BRP vs. static turtle placement", transfer.ApplyPoint(dynamicBrp).DistanceTo(want), 0, 1e-12)
}

func TestCoordinateSystemNegativeSafeguards(t *testing.T) {
	// Zero-value CoordinateSystem and uninitialized geometric structs fail immediately on first use.
	var zeroSystem pose.CoordinateSystem
	if zeroSystem.Valid() {
		t.Fatal("zero CoordinateSystem reported Valid() == true")
	}
	if zeroSystem.String() != "<uninitialized>" {
		t.Fatalf("zero CoordinateSystem.String() = %q", zeroSystem.String())
	}

	var zeroPt pose.Point
	var zeroVector pose.Vector
	var zeroHeading pose.Heading
	var zeroPose pose.Pose
	var zeroTransform pose.Transform

	assertPanicsWith(t, "zero Point.X", "uninitialized zero-value CoordinateSystem", func() { _ = zeroPt.X() })
	assertPanicsWith(t, "zero Point.Sub", "uninitialized zero-value CoordinateSystem", func() { _ = zeroPt.Sub(pose.Origin(testWorld)) })
	assertPanicsWith(t, "zero Point.MarshalJSON", "uninitialized zero-value CoordinateSystem", func() { _, _ = json.Marshal(zeroPt) })
	assertPanicsWith(t, "zero Vector.Norm", "uninitialized zero-value CoordinateSystem", func() { _ = zeroVector.Norm() })
	assertPanicsWith(t, "zero Vector.Heading", "uninitialized zero-value CoordinateSystem", func() { _, _ = zeroVector.Heading() })
	assertPanicsWith(t, "zero Heading.Deg", "uninitialized zero-value CoordinateSystem", func() { _ = zeroHeading.Deg() })
	assertPanicsWith(t, "zero Pose.Advance", "uninitialized zero-value CoordinateSystem", func() { _ = zeroPose.Advance(10) })
	assertPanicsWith(t, "zero Pose.MarshalJSON", "uninitialized zero-value CoordinateSystem", func() { _, _ = json.Marshal(zeroPose) })
	assertPanicsWith(t, "zero Transform.ApplyPoint", "uninitialized zero-value CoordinateSystem", func() { _ = zeroTransform.ApplyPoint(pose.Origin(testWorld)) })
	assertPanicsWith(t, "zero Transform.Inverse", "uninitialized zero-value CoordinateSystem", func() { _ = zeroTransform.Inverse() })
	assertPanicsWith(t, "NewTransform zero src", "uninitialized zero-value CoordinateSystem", func() { _ = pose.NewTransform(zeroSystem, testWorld, pose.Origin(testWorld), 0) })

	// Cross-system Point/Vector arithmetic panics.
	ptWorld := pose.NewPoint(testWorld, 1, 2)
	ptStatic := pose.NewPoint(staticWorld, 1, 2)
	vecStatic := pose.NewVector(staticWorld, 3, 4)
	assertPanicsWith(t, "cross-system Point.Sub", "coordinate system mismatch", func() { _ = ptWorld.Sub(ptStatic) })
	assertPanicsWith(t, "cross-system Point.Add", "coordinate system mismatch", func() { _ = ptWorld.Add(vecStatic) })
	assertPanicsWith(t, "cross-system Vector.Dot", "coordinate system mismatch", func() { _ = pose.NewVector(testWorld, 1, 0).Dot(vecStatic) })
	assertPanicsWith(t, "cross-system Pose.Face", "coordinate system mismatch", func() { _ = pose.OriginPose(testWorld).Face(pose.NewHeading(staticWorld, 0)) })
	assertPanicsWith(t, "cross-system DecomposeAlong", "coordinate system mismatch", func() {
		_, _, _ = pose.DecomposeAlong(pose.NewVector(testWorld, 1, 1), pose.NewHeading(testWorld, 0), pose.NewHeading(staticWorld, 90))
	})

	// Transform Compose mismatch panics.
	tPostToWorld := pose.OriginPose(testWorld).Anchor(postLocal)
	tCradleToStatic := pose.OriginPose(staticWorld).Anchor(cradleLocal)
	assertPanicsWith(t, "mismatched Compose", "transform compose mismatch", func() {
		_ = pose.Compose(tPostToWorld, tCradleToStatic)
	})

	// Origin-distinct local coordinate systems (RailClamp vs. SaddleLocal) cannot be mixed.
	tClampToWorld := pose.OriginPose(testWorld).Anchor(railClamp)
	assertPanicsWith(t, "origin-distinct RailClamp vs SaddleLocal", "coordinate system mismatch", func() {
		_ = tClampToWorld.ApplyPoint(pose.NewPoint(saddleLocal, 32, 45))
	})
}

func TestPrimitivesDeflectionAndRightTriangleLeg(t *testing.T) {
	assertNear(t, "DeflectionOverSpan(0 deg)", pose.DeflectionOverSpan(250, 0), 0, 1e-12)
	assertNear(t, "DeflectionOverSpan(45 deg)", pose.DeflectionOverSpan(180, 45), 180, 1e-12)
	assertNear(t, "DeflectionOverSpan(-20 deg)", pose.DeflectionOverSpan(195, -20), -195*math.Tan(20*math.Pi/180), 1e-12)
	assertNear(t, "DeflectionOverSpan(0 span)", pose.DeflectionOverSpan(0, 20), 0, 1e-12)

	assertNear(t, "RightTriangleLeg(3-4-5)", pose.RightTriangleLeg(5, 3), 4, 1e-12)
	assertNear(t, "RightTriangleLeg(chainstay, bbDrop)", pose.RightTriangleLeg(450, 72), math.Sqrt(450*450-72*72), 1e-12)
}

func TestDecomposeAlong(t *testing.T) {
	h0 := pose.NewHeading(testWorld, 0)
	h90 := pose.NewHeading(testWorld, 90)
	a, b, ok := pose.DecomposeAlong(pose.NewVector(testWorld, 3, 4), h0, h90)
	if !ok {
		t.Fatal("axis-aligned decomposition reported not ok")
	}
	assertNear(t, "a", a, 3, 1e-12)
	assertNear(t, "b", b, 4, 1e-12)

	v := pose.NewVector(testWorld, -37.5, 81.25)
	a, b, ok = pose.DecomposeAlong(v, pose.NewHeading(testWorld, 105.29), pose.NewHeading(testWorld, 180))
	if !ok {
		t.Fatal("oblique decomposition reported not ok")
	}
	rad := func(d float64) float64 { return d * math.Pi / 180 }
	gotX := a*math.Cos(rad(105.29)) + b*math.Cos(rad(180))
	gotY := a*math.Sin(rad(105.29)) + b*math.Sin(rad(180))
	assertNear(t, "round trip X", gotX, v.X(), 1e-9)
	assertNear(t, "round trip Y", gotY, v.Y(), 1e-9)

	for _, h := range [][2]pose.Heading{
		{pose.NewHeading(testWorld, 30), pose.NewHeading(testWorld, 30)},
		{pose.NewHeading(testWorld, 30), pose.NewHeading(testWorld, 210)},
	} {
		if _, _, ok := pose.DecomposeAlong(v, h[0], h[1]); ok {
			t.Fatalf("headings %v and %v should be reported as parallel", h[0], h[1])
		}
	}
}

func TestAlongAndProjectOnto(t *testing.T) {
	p := pose.Along(pose.NewHeading(testWorld, 90), 2)
	assertNear(t, "Along.X", p.X(), 0, 1e-12)
	assertNear(t, "Along.Y", p.Y(), 2, 1e-12)
	assertNear(t, "ProjectOnto", pose.ProjectOnto(pose.NewVector(testWorld, 1, 1), pose.NewHeading(testWorld, 45)), math.Sqrt2, 1e-12)
}

func TestPoseMarshalJSON(t *testing.T) {
	cases := []struct {
		name string
		p    pose.Pose
		want string
	}{
		{"placed", pose.NewPose(pose.NewPoint(testWorld, -219, 713.1), 104.75), `{"Origin":{"X":-219,"Y":713.1},"HeadingDeg":104.75}`},
		{"origin", pose.OriginPose(testWorld), `{"Origin":{"X":0,"Y":0},"HeadingDeg":0}`},
	}
	for _, tc := range cases {
		got, err := json.Marshal(tc.p)
		if err != nil {
			t.Fatalf("%s: json.Marshal: %v", tc.name, err)
		}
		if string(got) != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}

	nonFinite := []struct {
		name string
		p    pose.Pose
	}{
		{"NaN X", pose.NewPose(pose.NewPoint(testWorld, math.NaN(), 0), 0)},
		{"Inf Y", pose.NewPose(pose.NewPoint(testWorld, 0, math.Inf(1)), 0)},
		{"NaN heading", pose.NewPose(pose.Origin(testWorld), pose.Deg(math.NaN()))},
		{"Inf heading", pose.NewPose(pose.Origin(testWorld), pose.Deg(math.Inf(-1)))},
	}
	for _, tc := range nonFinite {
		if _, err := json.Marshal(tc.p); err == nil {
			t.Errorf("%s: json.Marshal succeeded, want an error", tc.name)
		}
	}
}

func TestRotation(t *testing.T) {
	postToWorld := pose.UnsafeNewRotation(postLocal, testWorld, 104.75)
	worldToStatic := pose.UnsafeNewRotation(testWorld, staticWorld, -2.5)
	if postToWorld.Src() != postLocal || postToWorld.Dst() != testWorld {
		t.Fatalf("rotation coordinate systems = %s → %s", postToWorld.Src(), postToWorld.Dst())
	}

	sag := pose.NewVector(postLocal, -4.3, 5.5)
	inWorld := postToWorld.ApplyVector(sag)
	if inWorld.CoordinateSystem() != testWorld {
		t.Fatalf("ApplyVector system = %s, want %s", inWorld.CoordinateSystem(), testWorld)
	}
	assertNear(t, "norm preserved", inWorld.Norm(), sag.Norm(), 1e-12)
	sagHeading, _ := sag.Heading()
	worldHeading, _ := inWorld.Heading()
	turn := math.Mod(float64(worldHeading.Deg()-sagHeading.Deg())+360, 360)
	assertNear(t, "turned by the rotation angle", turn, 104.75, 1e-12)

	inv := postToWorld.Inverse()
	if inv.Src() != testWorld || inv.Dst() != postLocal {
		t.Fatalf("inverse coordinate systems = %s → %s", inv.Src(), inv.Dst())
	}
	assertNear(t, "round trip", inv.ApplyVector(inWorld).Sub(sag).Norm(), 0, 1e-12)

	composed := pose.ComposeRotation(postToWorld, worldToStatic)
	if composed.Src() != postLocal || composed.Dst() != staticWorld {
		t.Fatalf("composed coordinate systems = %s → %s", composed.Src(), composed.Dst())
	}
	sequential := worldToStatic.ApplyVector(postToWorld.ApplyVector(sag))
	assertNear(t, "composed vs. sequential", composed.ApplyVector(sag).Sub(sequential).Norm(), 0, 1e-12)
	direct := pose.UnsafeNewRotation(postLocal, staticWorld, 104.75-2.5)
	assertNear(t, "composed vs. summed angle", composed.ApplyVector(sag).Sub(direct.ApplyVector(sag)).Norm(), 0, 1e-12)

	// A Transform's Rotation turns vectors exactly as the Transform does and
	// ignores its translation.
	transform := pose.NewPose(pose.NewPoint(testWorld, 63, -147), 104.75).Anchor(postLocal)
	fromTransform := transform.Rotation()
	if fromTransform.Src() != postLocal || fromTransform.Dst() != testWorld {
		t.Fatalf("Transform.Rotation systems = %s → %s", fromTransform.Src(), fromTransform.Dst())
	}
	assertNear(t, "Transform.Rotation vs. ApplyVector", fromTransform.ApplyVector(sag).Sub(transform.ApplyVector(sag)).Norm(), 0, 1e-12)
	assertNear(t, "Transform.Rotation vs. UnsafeNewRotation", fromTransform.ApplyVector(sag).Sub(inWorld).Norm(), 0, 1e-12)
	assertNear(t, "Inverse Transform.Rotation", transform.Inverse().Rotation().ApplyVector(inWorld).Sub(inv.ApplyVector(inWorld)).Norm(), 0, 1e-12)
}

func TestRotationNegativeSafeguards(t *testing.T) {
	var zeroSystem pose.CoordinateSystem
	var zeroRotation pose.Rotation
	var zeroTransform pose.Transform
	postToWorld := pose.UnsafeNewRotation(postLocal, testWorld, 30)

	assertPanicsWith(t, "UnsafeNewRotation zero src", "uninitialized zero-value CoordinateSystem", func() { _ = pose.UnsafeNewRotation(zeroSystem, testWorld, 0) })
	assertPanicsWith(t, "UnsafeNewRotation zero dst", "uninitialized zero-value CoordinateSystem", func() { _ = pose.UnsafeNewRotation(testWorld, zeroSystem, 0) })
	assertPanicsWith(t, "UnsafeNewRotation same system", "distinct coordinate systems", func() { _ = pose.UnsafeNewRotation(testWorld, testWorld, 0) })
	assertPanicsWith(t, "UnsafeNewRotation NaN angle", "rotation angle must be finite", func() { _ = pose.UnsafeNewRotation(postLocal, testWorld, pose.Deg(math.NaN())) })
	assertPanicsWith(t, "UnsafeNewRotation infinite angle", "rotation angle must be finite", func() { _ = pose.UnsafeNewRotation(postLocal, testWorld, pose.Deg(math.Inf(1))) })
	assertPanicsWith(t, "Transform.Rotation NaN angle", "rotation angle must be finite", func() {
		_ = pose.NewTransform(postLocal, testWorld, pose.Origin(testWorld), pose.Deg(math.NaN())).Rotation()
	})
	assertPanicsWith(t, "Transform.Rotation infinite angle", "rotation angle must be finite", func() {
		_ = pose.NewTransform(postLocal, testWorld, pose.Origin(testWorld), pose.Deg(math.Inf(-1))).Rotation()
	})
	assertPanicsWith(t, "zero Rotation.ApplyVector", "uninitialized zero-value CoordinateSystem", func() { _ = zeroRotation.ApplyVector(pose.NewVector(testWorld, 1, 0)) })
	assertPanicsWith(t, "zero Rotation.Inverse", "uninitialized zero-value CoordinateSystem", func() { _ = zeroRotation.Inverse() })
	assertPanicsWith(t, "zero Transform.Rotation", "uninitialized zero-value CoordinateSystem", func() { _ = zeroTransform.Rotation() })
	assertPanicsWith(t, "ApplyVector zero vector", "uninitialized zero-value CoordinateSystem", func() { _ = postToWorld.ApplyVector(pose.Vector{}) })
	assertPanicsWith(t, "ApplyVector wrong system", "coordinate system mismatch", func() { _ = postToWorld.ApplyVector(pose.NewVector(testWorld, 1, 0)) })
	assertPanicsWith(t, "ComposeRotation zero", "uninitialized zero-value CoordinateSystem", func() { _ = pose.ComposeRotation(postToWorld, zeroRotation) })
	assertPanicsWith(t, "ComposeRotation mismatch", "rotation compose mismatch", func() {
		_ = pose.ComposeRotation(postToWorld, pose.UnsafeNewRotation(cradleLocal, staticWorld, 0))
	})
}

func TestDegWrapped(t *testing.T) {
	for _, tc := range []struct{ in, want pose.Deg }{
		{0, 0}, {360, 0}, {-360, 0}, {720, 0}, {-2, -2}, {358, -2}, {179, 179}, {180, -180}, {-180, -180}, {-190, 170}, {540, -180},
	} {
		if got := tc.in.Wrapped(); got != tc.want {
			t.Errorf("Deg(%v).Wrapped() = %v, want %v", tc.in, got, tc.want)
		}
	}
	if got := pose.Deg(math.NaN()).Wrapped(); !math.IsNaN(float64(got)) {
		t.Errorf("Deg(NaN).Wrapped() = %v, want NaN", got)
	}
}

func TestSystemMint(t *testing.T) {
	child, mint := pose.NewCoordinateSystemWithMint("test:minted_child")

	if p := mint.Point(1, 2); p != pose.NewPoint(child, 1, 2) {
		t.Errorf("Point = %+v", p)
	}
	if v := mint.Vector(3, 4); v != pose.NewVector(child, 3, 4) {
		t.Errorf("Vector = %+v", v)
	}
	if h := mint.Heading(30); h != pose.NewHeading(child, 30) {
		t.Errorf("Heading = %+v", h)
	}
	if mint.Origin() != pose.Origin(child) || mint.OriginPose() != pose.OriginPose(child) {
		t.Errorf("Origin/OriginPose = %+v, %+v", mint.Origin(), mint.OriginPose())
	}

	originInWorld := pose.NewPoint(testWorld, 10, 20)
	tf := mint.UnsafeTransform(testWorld, originInWorld, 90)
	if tf.Src() != child || tf.Dst() != testWorld || tf.OriginInDst() != originInWorld || tf.HeadingInDst().Deg() != 90 {
		t.Errorf("UnsafeTransform = %+v", tf)
	}
	if anchored := mint.UnsafeAnchor(pose.NewPose(originInWorld, 90)); anchored != tf {
		t.Errorf("UnsafeAnchor = %+v, want %+v", anchored, tf)
	}
	rotation := mint.UnsafeRotation(testWorld, 90)
	if rotation.Src() != child || rotation.Dst() != testWorld || rotation != tf.Rotation() {
		t.Errorf("UnsafeRotation = %+v, want %+v", rotation, tf.Rotation())
	}

	var zero pose.SystemMint
	assertPanicsWith(t, "zero Point", "", func() { _ = zero.Point(0, 0) })
	assertPanicsWith(t, "zero Vector", "", func() { _ = zero.Vector(0, 0) })
	assertPanicsWith(t, "zero Heading", "", func() { _ = zero.Heading(0) })
	assertPanicsWith(t, "zero Origin", "", func() { _ = zero.Origin() })
	assertPanicsWith(t, "zero OriginPose", "", func() { _ = zero.OriginPose() })
	assertPanicsWith(t, "zero UnsafeTransform", "", func() { _ = zero.UnsafeTransform(testWorld, originInWorld, 0) })
	assertPanicsWith(t, "zero UnsafeRotation", "", func() { _ = zero.UnsafeRotation(testWorld, 0) })
	assertPanicsWith(t, "zero UnsafeAnchor", "", func() { _ = zero.UnsafeAnchor(pose.NewPose(originInWorld, 0)) })
	assertPanicsWith(t, "UnsafeTransform into itself", "", func() { _ = mint.UnsafeTransform(child, mint.Origin(), 0) })
}
