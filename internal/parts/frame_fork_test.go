package parts_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
)

func TestFrameIsolatedAndSketch(t *testing.T) {
	dims := fenrirSizeLDims()
	frame, err := parts.NewFrame(dims)
	if err != nil {
		t.Fatalf("NewFrame: %v", err)
	}
	if !frame.Valid() || frame.LowerBore() != parts.Bore44Pressed || frame.DefaultLowerCup() != dims.DefaultLowerCup || frame.Dimensions() != dims {
		t.Errorf("unexpected frame metadata")
	}

	rear := frame.RearAxle()
	if rear.CoordinateSystem() != parts.FrameLocal {
		t.Errorf("RearAxle system = %s, want %s", rear.CoordinateSystem(), parts.FrameLocal)
	}
	assertNear(t, "RearAxle.X", rear.X(), -math.Sqrt(450*450-72*72), 1e-9)
	assertNear(t, "RearAxle.Y", rear.Y(), 72.0, 1e-12)

	ht := frame.HeadTube()
	if ht.SteererInFrame().Src() != parts.SteererLocal || ht.SteererInFrame().Dst() != parts.FrameLocal {
		t.Errorf("SteererInFrame = %s -> %s", ht.SteererInFrame().Src(), ht.SteererInFrame().Dst())
	}
	if ht.LowerHeadsetInFrame().Src() != parts.LowerHeadsetLocal || ht.LowerHeadsetInFrame().Dst() != parts.FrameLocal {
		t.Errorf("LowerHeadsetInFrame = %s -> %s", ht.LowerHeadsetInFrame().Src(), ht.LowerHeadsetInFrame().Dst())
	}
	assertNear(t, "HeadTubeTop.X", ht.SteererInFrame().OriginInDst().X(), 428.0, 1e-12)
	assertNear(t, "HeadTubeTop.Y", ht.SteererInFrame().OriginInDst().Y(), 642.0, 1e-12)
	assertNear(t, "head tube length", ht.SteererInFrame().OriginInDst().DistanceTo(ht.LowerHeadsetInFrame().OriginInDst()), 140.0, 1e-9)

	st := frame.SeatTube()
	if st.CollarInFrame.Src() != parts.SeatTubeCollar || st.CollarInFrame.Dst() != parts.FrameLocal {
		t.Errorf("SeatTube CollarInFrame = %s -> %s", st.CollarInFrame.Src(), st.CollarInFrame.Dst())
	}
	assertNear(t, "SeatTubeTop distance from BB", parts.FrameBB().DistanceTo(st.CollarInFrame.OriginInDst()), 490.0, 1e-9)
	if st.AllowedInsertion.Min() != 0 || st.AllowedInsertion.Max() != 290 || st.AllowedInsertion.MaxSource() != "frame max insertion" {
		t.Errorf("declared AllowedInsertion = %+v", st.AllowedInsertion)
	}

	sketch := frame.LocalSketch()
	if len(sketch.Spans) != 0 || len(sketch.Segments) != 4 {
		t.Fatalf("Frame LocalSketch = %d spans, %d segments; want 0, 4", len(sketch.Spans), len(sketch.Segments))
	}
	wantKinds := []parts.SegmentKind{parts.SegChainstay, parts.SegSeatTube, parts.SegSeatstay, parts.SegHeadTube}
	for i, seg := range sketch.Segments {
		if seg.Kind != wantKinds[i] {
			t.Errorf("segment %d kind = %q, want %q", i, seg.Kind, wantKinds[i])
		}
		if seg.From.CoordinateSystem() != parts.FrameLocal || seg.To.CoordinateSystem() != parts.FrameLocal {
			t.Errorf("segment %d systems = %s, %s", i, seg.From.CoordinateSystem(), seg.To.CoordinateSystem())
		}
	}
	assertNear(t, "SegChainstay length", sketch.Segments[0].From.DistanceTo(sketch.Segments[0].To), 450.0, 1e-9)
	assertNear(t, "SegSeatTube length", sketch.Segments[1].From.DistanceTo(sketch.Segments[1].To), 490.0, 1e-9)
	assertNear(t, "SegHeadTube length", sketch.Segments[3].From.DistanceTo(sketch.Segments[3].To), 140.0, 1e-9)

	// Undeclared MaxPostInsertionMm falls back to SeatTubeLengthMm - 20 mm.
	uncapped := dims
	uncapped.MaxPostInsertionMm = 0
	uncapped.MinFrameInsertionMm = 125
	fUncapped, err := parts.NewFrame(uncapped)
	if err != nil {
		t.Fatalf("NewFrame uncapped: %v", err)
	}
	if fUncapped.SeatTube().AllowedInsertion.Min() != 125 || fUncapped.SeatTube().AllowedInsertion.Max() != 470 ||
		fUncapped.SeatTube().AllowedInsertion.MaxSource() != "frame seat tube clearance" {
		t.Errorf("fallback AllowedInsertion = %+v", fUncapped.SeatTube().AllowedInsertion)
	}

	// An obtuse seat tube angle whose derived ETT remains positive is still valid.
	obtusePositive := dims
	obtusePositive.ReachMm = 700
	obtusePositive.StackMm = 600
	obtusePositive.SeatTubeAngleDeg = 135
	if _, err := parts.NewFrame(obtusePositive); err != nil {
		t.Errorf("obtuse STA with positive derived ETT: unexpected error %v", err)
	}

	for _, tc := range []struct {
		name    string
		mut     func(*parts.FrameDimensions)
		wantErr string
	}{
		{"zero reach", func(d *parts.FrameDimensions) { d.ReachMm = 0 }, ""},
		{"zero stack", func(d *parts.FrameDimensions) { d.StackMm = 0 }, ""},
		{"HTA 180", func(d *parts.FrameDimensions) { d.HeadTubeAngleDeg = 180 }, ""},
		{"STA 0", func(d *parts.FrameDimensions) { d.SeatTubeAngleDeg = 0 }, ""},
		{"near-horizontal low HTA", func(d *parts.FrameDimensions) { d.HeadTubeAngleDeg = 1e-11 }, "horizontal"},
		{"near-horizontal high HTA", func(d *parts.FrameDimensions) { d.HeadTubeAngleDeg = 180 - 1e-11 }, "horizontal"},
		{"HTA 180 rounding boundary", func(d *parts.FrameDimensions) { d.HeadTubeAngleDeg = 179.9999999999427 }, "horizontal"},
		{"near-horizontal low STA", func(d *parts.FrameDimensions) { d.SeatTubeAngleDeg = 1e-11 }, "horizontal"},
		{"near-horizontal high STA", func(d *parts.FrameDimensions) { d.ReachMm = 1e16; d.SeatTubeAngleDeg = 180 - 1e-11 }, "horizontal"},
		{"head tube decomposition overflow", func(d *parts.FrameDimensions) {
			d.ReachMm = 1e308
			d.StackMm = 1e308
			d.HeadTubeAngleDeg = 0.001
			d.SeatTubeAngleDeg = 90
		}, "overflow"},
		{"seat tube decomposition overflow", func(d *parts.FrameDimensions) {
			d.ReachMm = 1e308
			d.StackMm = 1e308
			d.HeadTubeAngleDeg = 90
			d.SeatTubeAngleDeg = 0.001
		}, "seat tube projection must be finite"},
		{"rear axle overflow", func(d *parts.FrameDimensions) {
			d.ChainstayMm = 1e200
			d.BbDropMm = 0
		}, "overflow"},
		{"obtuse STA negative ETT", func(d *parts.FrameDimensions) { d.ReachMm = 350; d.StackMm = 600; d.SeatTubeAngleDeg = 135 }, "effective top tube"},
		{"obtuse STA zero ETT", func(d *parts.FrameDimensions) { d.ReachMm = 600; d.StackMm = 600; d.SeatTubeAngleDeg = 135 }, "effective top tube"},
		{"chainstay <= |BbDrop|", func(d *parts.FrameDimensions) { d.ChainstayMm = 72 }, "exceed"},
		{"bare default cup", func(d *parts.FrameDimensions) { d.DefaultLowerCup = fenrirBasisCup() }, ""},
		{"min insertion > max insertion", func(d *parts.FrameDimensions) { d.MinFrameInsertionMm = 300 }, ""},
		{"too short uncapped seat tube", func(d *parts.FrameDimensions) { d.MaxPostInsertionMm = 0; d.SeatTubeLengthMm = 15 }, ""},
	} {
		d := dims
		tc.mut(&d)
		_, err := parts.NewFrame(d)
		if err == nil {
			t.Errorf("%s: want error", tc.name)
			continue
		}
		if tc.wantErr != "" && !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: err = %q, want substring %q", tc.name, err.Error(), tc.wantErr)
		}
	}

	var zeroFrame parts.Frame
	if zeroFrame.Valid() {
		t.Error("zero Frame should not be Valid")
	}
	assertPanics(t, "zero Frame RearAxle", func() { _ = zeroFrame.RearAxle() })
	assertPanics(t, "zero Frame LocalSketch", func() { _ = zeroFrame.LocalSketch() })
	var zeroHT parts.HeadTubePort
	assertPanics(t, "zero HeadTubePort SteererInFrame", func() { _ = zeroHT.SteererInFrame() })
}

func TestCheckSHISMatrixAndLowerCupSketch(t *testing.T) {
	type pairing struct {
		std      parts.LowerCupStandard
		bore     parts.LowerBore
		straight bool
		tapered  bool
	}
	matrix := []pairing{
		{parts.LowerCupEC34, parts.Bore34Pressed, true, false},
		{parts.LowerCupEC44, parts.Bore44Pressed, true, true},
		{parts.LowerCupZS44, parts.Bore44Pressed, true, false},
		{parts.LowerCupZS56, parts.Bore56Pressed, true, true},
		{parts.LowerCupIS42, parts.Bore42Integrated, true, false},
		{parts.LowerCupIS52, parts.Bore52Integrated, true, true},
	}
	bores := []parts.LowerBore{
		parts.Bore34Pressed, parts.Bore44Pressed, parts.Bore56Pressed,
		parts.Bore42Integrated, parts.Bore52Integrated,
	}
	for _, p := range matrix {
		cup := parts.LowerCupSetup{Standard: p.std, StackMm: 12}
		for _, bore := range bores {
			for _, steerer := range []parts.Steerer{parts.SteererStraight118, parts.SteererTapered, parts.SteererBasis} {
				want := bore == p.bore
				switch steerer {
				case parts.SteererStraight118:
					want = want && p.straight
				case parts.SteererTapered:
					want = want && p.tapered
				case parts.SteererBasis:
				}
				err := parts.CheckSHIS(bore, cup, steerer)
				if want && err != nil {
					t.Errorf("%s on %s with %s steerer: %v", p.std, bore, steerer, err)
				}
				if !want {
					var inputErr *bounds.InputError
					if !errors.As(err, &inputErr) || inputErr.Field != bounds.InputLowerCup {
						t.Errorf("%s on %s with %s steerer: error = %v, want InputLowerCup", p.std, bore, steerer, err)
					}
				}
			}
		}
	}

	bare := fenrirBasisCup()
	for _, bore := range bores {
		if err := parts.CheckSHIS(bore, bare, parts.SteererBasis); err != nil {
			t.Errorf("bare head tube on %s with basis steerer: %v", bore, err)
		}
		for _, steerer := range []parts.Steerer{parts.SteererStraight118, parts.SteererTapered} {
			if err := parts.CheckSHIS(bore, bare, steerer); err == nil {
				t.Errorf("bare head tube on %s with physical %s steerer: want error", bore, steerer)
			}
		}
	}

	cupSketch := fenrirEc44Cup().LocalSketch()
	if len(cupSketch.Segments) != 1 || cupSketch.Segments[0].Kind != parts.SegLowerCup {
		t.Fatalf("LowerCup LocalSketch = %+v", cupSketch)
	}
	assertNear(t, "SegLowerCup To.X", cupSketch.Segments[0].To.X(), 12.0, 1e-12)
	assertNear(t, "SegLowerCup To.Y", cupSketch.Segments[0].To.Y(), 0.0, 1e-12)
}

func TestConcreteForksSagStatusAndSketch(t *testing.T) {
	// 1. RigidFork implements Fork and PhysicalFork, with SagStatus = (TravelRigid, 0, false).
	rigid, err := parts.NewRigidFork(495, 54, parts.PhysicalSteererTapered)
	if err != nil {
		t.Fatalf("NewRigidFork: %v", err)
	}
	var _ parts.PhysicalFork = rigid
	if tr, sag, ok := rigid.SagStatus(); tr != parts.TravelRigid || sag != 0 || ok {
		t.Errorf("RigidFork.SagStatus() = (%v, %v, %v), want (rigid, 0, false)", tr, sag, ok)
	}
	for _, state := range []bounds.LoadState{bounds.Static, bounds.Dynamic} {
		p := rigid.AxleInFork(state)
		assertNear(t, "rigid X", p.X(), 495, 1e-12)
		assertNear(t, "rigid Y", p.Y(), 54, 1e-12)
	}

	// 2. SuspensionFork implements Fork and PhysicalFork, with SagStatus = (Travel120, 20, true).
	susp, err := parts.NewSuspensionFork(530, 44, parts.Travel120, parts.PhysicalSteererTapered, 20)
	if err != nil {
		t.Fatalf("NewSuspensionFork: %v", err)
	}
	var _ parts.PhysicalFork = susp
	if tr, sag, ok := susp.SagStatus(); tr != parts.Travel120 || sag != 20 || !ok {
		t.Errorf("SuspensionFork.SagStatus() = (%v, %v, %v), want (120mm, 20, true)", tr, sag, ok)
	}
	assertNear(t, "susp static X", susp.AxleInFork(bounds.Static).X(), 530, 1e-12)
	assertNear(t, "susp dynamic X", susp.AxleInFork(bounds.Dynamic).X(), 506, 1e-12)

	// 3. BasisFork implements Fork (not PhysicalFork), with SagStatus = (TravelRigid, 0, false).
	basis, err := parts.NewBasisFork(495, 54)
	if err != nil {
		t.Fatalf("NewBasisFork: %v", err)
	}
	var basisAsFork parts.Fork = basis
	if _, isPhysical := basisAsFork.(parts.PhysicalFork); isPhysical {
		t.Error("BasisFork must not implement PhysicalFork")
	}
	if tr, sag, ok := basis.SagStatus(); tr != parts.TravelRigid || sag != 0 || ok {
		t.Errorf("BasisFork.SagStatus() = (%v, %v, %v), want (rigid, 0, false)", tr, sag, ok)
	}

	// ForkSketch builds SegForkSteerer and SegForkRake in ForkLocal.
	fkSketch := parts.ForkSketch(susp.AxleInFork(bounds.Dynamic))
	if len(fkSketch.Segments) != 2 || fkSketch.Segments[0].Kind != parts.SegForkSteerer || fkSketch.Segments[1].Kind != parts.SegForkRake {
		t.Fatalf("ForkSketch = %+v", fkSketch)
	}
	assertNear(t, "SegForkSteerer length", fkSketch.Segments[0].From.DistanceTo(fkSketch.Segments[0].To), 506.0, 1e-12)
	assertNear(t, "SegForkRake length", fkSketch.Segments[1].From.DistanceTo(fkSketch.Segments[1].To), 44.0, 1e-12)
	assertPanics(t, "ForkSketch wrong CoordinateSystem", func() {
		_ = parts.ForkSketch(parts.FramePoint(500, 44))
	})

	var zeroRigid parts.RigidFork
	var zeroSusp parts.SuspensionFork
	var zeroBasis parts.BasisFork
	assertPanics(t, "zero RigidFork SagStatus", func() { _, _, _ = zeroRigid.SagStatus() })
	assertPanics(t, "zero SuspensionFork SagStatus", func() { _, _, _ = zeroSusp.SagStatus() })
	assertPanics(t, "zero BasisFork SagStatus", func() { _, _, _ = zeroBasis.SagStatus() })
}

// TestForkTravelClasses checks every travel class's length and its single
// seated class sag, including the 110 mm class.
func TestForkTravelClasses(t *testing.T) {
	for _, tc := range []struct {
		travel     parts.ForkTravel
		suspension bool
		mm, sagPct float64
		label      string
	}{
		{parts.TravelRigid, false, 0, 0, "rigid"},
		{parts.Travel100, true, 100, 15, "100mm"},
		{parts.Travel110, true, 110, 15, "110mm"},
		{parts.Travel120, true, 120, 20, "120mm"},
		{parts.Travel130, true, 130, 25, "130mm"},
	} {
		if !tc.travel.Valid() || tc.travel.IsSuspension() != tc.suspension || tc.travel.Mm() != tc.mm ||
			tc.travel.SeatedSagPct() != tc.sagPct || tc.travel.String() != tc.label {
			t.Errorf("%v: valid %v, suspension %v, %v mm, %v%% sag, label %q; want true, %v, %v mm, %v%% sag, %q",
				tc.travel, tc.travel.Valid(), tc.travel.IsSuspension(), tc.travel.Mm(), tc.travel.SeatedSagPct(), tc.travel.String(),
				tc.suspension, tc.mm, tc.sagPct, tc.label)
		}
	}
	if unsupported := parts.ForkTravel(115); unsupported.Valid() || unsupported.IsSuspension() || unsupported.SeatedSagPct() != 0 {
		t.Errorf("115 mm travel is accepted: valid %v, suspension %v, sag %v", unsupported.Valid(), unsupported.IsSuspension(), unsupported.SeatedSagPct())
	}

	// The SID D1 110 at its class sag drops 16.5 mm from 521 mm.
	fork, err := parts.NewSuspensionFork(521, 44, parts.Travel110, parts.PhysicalSteererTapered, parts.Travel110.SeatedSagPct())
	if err != nil {
		t.Fatal(err)
	}
	if a2c := fork.AxleInFork(bounds.Dynamic).X(); !near(a2c, 504.5, 1e-9) {
		t.Errorf("dynamic A2C = %v, want 504.5", a2c)
	}

	// Suspension forks must retain positive A2C even at full bottom-out (100% travel),
	// not just at the active seated sag.
	for _, tc := range []struct {
		name      string
		staticA2c float64
		travel    parts.ForkTravel
		sagPct    float64
	}{
		{"static A2C equals travel at 20% sag", 120, parts.Travel120, 20},
		{"static A2C below travel at 20% sag", 100, parts.Travel120, 20},
		{"static A2C below travel at 0% sag", 90, parts.Travel100, 0},
	} {
		var inputErr *bounds.InputError
		if _, err := parts.NewSuspensionFork(tc.staticA2c, 44, tc.travel, parts.PhysicalSteererTapered, tc.sagPct); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputForkA2c {
			t.Errorf("%s: err = %v, want InputForkA2c", tc.name, err)
		}
	}
}

func TestForkInLowerHeadset(t *testing.T) {
	tf := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12}.ForkInLowerHeadset()
	if tf.Src() != parts.ForkLocal || tf.Dst() != parts.LowerHeadsetLocal {
		t.Fatalf("ForkInLowerHeadset maps %s → %s", tf.Src(), tf.Dst())
	}
	assertNear(t, "crown race seat X", tf.OriginInDst().X(), 12, 1e-12)
	assertNear(t, "crown race seat Y", tf.OriginInDst().Y(), 0, 1e-12)
	assertNear(t, "fork heading", float64(tf.HeadingInDst().Deg()), 0, 1e-12)
}

func TestForkSteererBase(t *testing.T) {
	base := parts.ForkSteererBase(parts.ForkPoint(500, 44))
	if base != parts.ForkPoint(500, 0) {
		t.Errorf("ForkSteererBase = %+v, want (500, 0) in %s", base, parts.ForkLocal)
	}
	assertPanics(t, "ForkSteererBase wrong system", func() {
		_ = parts.ForkSteererBase(parts.FramePoint(500, 44))
	})
}
