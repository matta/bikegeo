package query

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
)

func TestSaddleFitAccessorsAndZeroValueGuards(t *testing.T) {
	// Reached saddle fit exposes target and placement, and reports false for
	// its BRP misses and LimitedBy.
	qReachedQuery := readoutBike("surly-krampus", "L", "fox34_120-534x44", "setback_15")
	qReachedQuery.Target = BikeTarget{BRP: pointTarget(-216.2, 714.0)}
	qReached, err := resolveTestBike(qReachedQuery)
	if err != nil {
		t.Fatalf("resolveTestBike reached: %v", err)
	}
	resReached, err := qReached.Evaluate()
	if err != nil {
		t.Fatalf("Evaluate reached: %v", err)
	}
	if resReached.SaddleFit == nil {
		t.Fatal("reached SaddleFit nil")
	}
	if got := resReached.SaddleFit.Status(); got != fit.StatusReached {
		t.Fatalf("reached Status() = %q, want %q", got, fit.StatusReached)
	}
	if _, ok := resReached.SaddleFit.BRPAngleMiss(); ok {
		t.Error("reached SaddleFit.BRPAngleMiss() = true, want false")
	}
	if _, ok := resReached.SaddleFit.BRPHeightMiss(); ok {
		t.Error("reached SaddleFit.BRPHeightMiss() = true, want false")
	}
	if lim, ok := resReached.SaddleFit.LimitedBy(); ok || lim != nil {
		t.Errorf("reached SaddleFit.LimitedBy() = (%v, %v), want (nil, false)", lim, ok)
	}

	// Rear-limit saddle fit exposes its angle miss and returns a defensive copy
	// from LimitedBy.
	qLimitedQuery := readoutBike("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
	qLimitedQuery.Target = BikeTarget{BRP: pointTarget(-260, 714)}
	qLimited, err := resolveTestBike(qLimitedQuery)
	if err != nil {
		t.Fatalf("resolveTestBike rear_limit: %v", err)
	}
	resLimited, err := qLimited.Evaluate()
	if err != nil {
		t.Fatalf("Evaluate rear_limit: %v", err)
	}
	if resLimited.SaddleFit == nil {
		t.Fatal("rear_limit SaddleFit nil")
	}
	if got := resLimited.SaddleFit.Status(); got != fit.StatusRearLimit {
		t.Fatalf("rear_limit Status() = %q, want %q", got, fit.StatusRearLimit)
	}
	// The target sits behind the saddle's reach, so its chart angle is smaller.
	if miss, ok := resLimited.SaddleFit.BRPAngleMiss(); !ok || !(miss < 0) {
		t.Errorf("rear_limit BRPAngleMiss() = (%v, %v), want a negative miss", miss, ok)
	}
	if _, ok := resLimited.SaddleFit.BRPHeightMiss(); ok {
		t.Error("rear_limit BRPHeightMiss() = true, want false")
	}
	lim, ok := resLimited.SaddleFit.LimitedBy()
	if !ok || len(lim) == 0 {
		t.Fatalf("rear_limit LimitedBy() = (%v, %v), want non-empty", lim, ok)
	}
	orig := lim[0]
	lim[0] = bounds.InputStemSpacers
	limAgain, _ := resLimited.SaddleFit.LimitedBy()
	if limAgain[0] != orig {
		t.Errorf("mutating LimitedBy() slice mutated SaddleFit: got %v, want %v", limAgain[0], orig)
	}

	// Uninitialized zero-value SaddleFit panics on method access and fails MarshalJSON.
	var zero SaddleFit
	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{"Status", func() { _ = zero.Status() }},
		{"BRPTarget", func() { _ = zero.BRPTarget() }},
		{"Placement", func() { _ = zero.Placement() }},
		{"BRPAngleMiss", func() { _, _ = zero.BRPAngleMiss() }},
		{"BRPHeightMiss", func() { _, _ = zero.BRPHeightMiss() }},
		{"LimitedBy", func() { _, _ = zero.LimitedBy() }},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("zero SaddleFit.%s did not panic", tc.name)
				}
			}()
			tc.fn()
		}()
	}
	if _, err := json.Marshal(zero); err == nil {
		t.Error("json.Marshal(zero SaddleFit) succeeded, want error")
	}
}

func TestReadoutMarshalJSONRejectsCorruptStates(t *testing.T) {
	qNoBrpQuery := readoutBike("surly-krampus", "L", "fox34_120-534x44", "setback_15")
	qNoBrpQuery.Target = BikeTarget{Grip: pointTarget(472.7, 689.1), Hands: document.Some("fixed")}
	noBrpBuild := placeEnteredCockpit(t, qNoBrpQuery)

	for _, tc := range []struct {
		name string
		val  any
	}{
		{
			name: "CompareRow zero-value fit.Build",
			val: CompareRow{PlacedSetup: PlacedSetup{Setup: compare.Setup{
				FrameID:  "surly-krampus",
				SizeName: "L",
				ForkID:   "fox34_120-534x44",
			}}},
		},
		{
			name: "CompareRow missing brp_target",
			val: CompareRow{PlacedSetup: PlacedSetup{
				Setup: compare.Setup{
					FrameID:  "surly-krampus",
					SizeName: "L",
					ForkID:   "fox34_120-534x44",
				},
				Build: noBrpBuild,
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if raw, err := json.Marshal(tc.val); err == nil {
				t.Errorf("json.Marshal succeeded with %s, want error", raw)
			}
		})
	}
}

func TestReadoutJSONNormalizesNegativeZero(t *testing.T) {
	negZero := math.Copysign(0, -1)
	_, mint := pose.NewCoordinateSystem("test:readout_neg_zero")

	t.Run("point", func(t *testing.T) {
		raw, err := json.Marshal(marshalPoint(mint.Point(negZero, negZero)))
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		if got, want := string(raw), `{"x_mm":0,"y_mm":0}`; got != want {
			t.Errorf("point JSON = %s, want %s", got, want)
		}
	})

	t.Run("vector", func(t *testing.T) {
		raw, err := json.Marshal(marshalVector(mint.Vector(negZero, negZero)))
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		if got, want := string(raw), `{"x_mm":0,"y_mm":0}`; got != want {
			t.Errorf("vector JSON = %s, want %s", got, want)
		}
	})

	t.Run("pose", func(t *testing.T) {
		raw, err := json.Marshal(marshalPose(pose.NewPose(mint.Point(negZero, negZero), pose.Deg(negZero))))
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		if got, want := string(raw), `{"origin":{"x_mm":0,"y_mm":0},"heading_deg":0}`; got != want {
			t.Errorf("pose JSON = %s, want %s", got, want)
		}
	})

	t.Run("bound status", func(t *testing.T) {
		rng, err := bounds.NewBoundedRange(negZero, negZero)
		if err != nil {
			t.Fatalf("NewBoundedRange: %v", err)
		}
		status, err := rng.Bind(bounds.InputStemSpacers, negZero)
		if err != nil {
			t.Fatalf("Bind: %v", err)
		}
		wire, err := marshalBoundStatus(status)
		if err != nil {
			t.Fatalf("marshalBoundStatus: %v", err)
		}
		raw, err := json.Marshal(wire)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		if strings.Contains(string(raw), "-0") {
			t.Errorf("bound status JSON contains -0: %s", raw)
		}
		for _, want := range []string{`"value_mm":0`, `"min_mm":0`, `"max_mm":0`} {
			if !strings.Contains(string(raw), want) {
				t.Errorf("bound status JSON %s missing %s", raw, want)
			}
		}
	})

	t.Run("coverage handling trail_mm", func(t *testing.T) {
		h := CoverageHandling{
			TrailMm:      negZero,
			BbDropMm:     negZero,
			RearCenterMm: negZero,
			WheelbaseMm:  negZero,
		}
		raw, err := json.Marshal(h)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		if got, want := string(raw), `{"trail_mm":0,"bb_drop_mm":0,"rear_center_mm":0,"wheelbase_mm":0}`; got != want {
			t.Errorf("CoverageHandling JSON = %s, want %s", got, want)
		}
	})

	t.Run("placement summary trail_mm and bb_height_mm", func(t *testing.T) {
		qQuery := readoutBike("surly-krampus", "L", "fox34_120-534x44", "setback_15")
		qQuery.Target = BikeTarget{}
		q, err := resolveTestBike(qQuery)
		if err != nil {
			t.Fatalf("resolveTestBike: %v", err)
		}
		res, err := q.Evaluate()
		if err != nil {
			t.Fatalf("Evaluate: %v", err)
		}
		res.Placement.Summary.TrailMm = negZero
		res.Placement.Summary.BBHeightMm = negZero
		raw, err := json.Marshal(res)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		if !strings.Contains(string(raw), `"trail_mm":0,`) {
			t.Errorf("BikeResult JSON did not normalize trail_mm -0.0 to 0: %s", raw)
		}
		if !strings.Contains(string(raw), `"bb_height_mm":0,`) {
			t.Errorf("BikeResult JSON did not normalize bb_height_mm -0.0 to 0: %s", raw)
		}
	})

	t.Run("adjustment room", func(t *testing.T) {
		room := adjustmentRoomJSON{
			Rail:      railRoomJSON{ForwardMm: normalizeZero(negZero), BackMm: normalizeZero(negZero), MinMm: normalizeZero(negZero)},
			Insertion: insertionRoomJSON{DeeperMm: normalizeZero(negZero), ShallowerMm: normalizeZero(negZero), MinMm: normalizeZero(negZero)},
			Saddle:    &saddleRoomJSON{ForwardDeg: normalizeDeg(pose.Deg(negZero)), BackDeg: normalizeDeg(pose.Deg(negZero)), MinDeg: normalizeDeg(pose.Deg(negZero))},
		}
		raw, err := json.Marshal(room)
		if err != nil {
			t.Fatalf("json.Marshal(room): %v", err)
		}
		if strings.Contains(string(raw), "-0") {
			t.Errorf("adjustmentRoomJSON contains -0: %s", raw)
		}
	})

	t.Run("bike fit exact grip zero", func(t *testing.T) {
		seedQuery := readoutBike("surly-krampus", "L", "fox34_120-534x44", "setback_15")
		seedQuery.Target = BikeTarget{}
		seed, err := resolveTestBike(seedQuery)
		if err != nil {
			t.Fatalf("resolveTestBike seed: %v", err)
		}
		seedRes, err := seed.Evaluate()
		if err != nil {
			t.Fatalf("Evaluate seed: %v", err)
		}
		grip := seedRes.Placement.Handlebar.HandGrip.Origin()
		qQuery := readoutBike("surly-krampus", "L", "fox34_120-534x44", "setback_15")
		qQuery.Target = BikeTarget{Grip: pointTarget(grip.X(), grip.Y()), Hands: document.Some("fixed")}
		q, err := resolveTestBike(qQuery)
		if err != nil {
			t.Fatalf("resolveTestBike exact grip: %v", err)
		}
		res, err := q.Evaluate()
		if err != nil {
			t.Fatalf("Evaluate exact grip: %v", err)
		}
		raw, err := json.Marshal(res.Fit)
		if err != nil {
			t.Fatalf("json.Marshal(BikeFit): %v", err)
		}
		if strings.Contains(string(raw), "-0") {
			t.Errorf("BikeFit JSON contains -0: %s", raw)
		}
		if !strings.Contains(string(raw), `"grip_miss_ratio":0`) {
			t.Errorf("BikeFit JSON missing exact grip_miss_ratio 0: %s", raw)
		}
		if !strings.Contains(string(raw), `"grip_miss_distance_mm":0`) {
			t.Errorf("BikeFit JSON missing exact grip_miss_distance_mm 0: %s", raw)
		}
	})

	t.Run("coverage fork, target, brp reach, and landmarks", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			val  any
		}{
			{"CoverageFork", CoverageFork{TravelMm: negZero, SagPct: negZero, A2cMm: negZero, OffsetMm: negZero}},
			{"CoverageTarget", CoverageTarget{BRPHeightMm: negZero, BRPAngleDeg: pose.Deg(negZero)}},
			{"brpInRange", brpInRange{
				FrontDeltaDeg: pose.Deg(negZero), RearDeltaDeg: pose.Deg(negZero),
				HandsShort: []coverageAngleRange{{FrontDeltaDeg: pose.Deg(negZero), RearDeltaDeg: pose.Deg(negZero)}},
			}},
			{"brpHeightMiss", brpHeightMiss{BRPHeightMissMm: negZero}},
			{"reachableLandmark", reachableLandmark{BRPAngleDeltaDeg: pose.Deg(negZero)}},
			{"outOfRangeLandmark", outOfRangeLandmark{BRPAngleDeltaDeg: pose.Deg(negZero), MissDeg: pose.Deg(negZero)}},
			{"heightMissLandmark", heightMissLandmark{BRPAngleDeltaDeg: pose.Deg(negZero)}},
		} {
			raw, err := json.Marshal(tc.val)
			if err != nil {
				t.Fatalf("%s: json.Marshal: %v", tc.name, err)
			}
			if strings.Contains(string(raw), "-0") {
				t.Errorf("%s JSON contains -0: %s", tc.name, raw)
			}
		}
	})
}

func TestMarshalBoundStatusUnboundedAndValidation(t *testing.T) {
	for _, tc := range []struct {
		name           string
		min, max, val  float64
		minSrc, maxSrc string
		wantContains   []string
		wantAbsent     []string
	}{
		{
			name:         "finite bounds",
			min:          100,
			max:          250,
			val:          125,
			minSrc:       "seatpost min insertion",
			maxSrc:       "seatpost max insertion",
			wantContains: []string{`"value_mm":125`, `"min_mm":100`, `"max_mm":250`},
			wantAbsent:   []string{"null"},
		},
		{
			name:         "one-sided unbounded above",
			min:          0,
			max:          math.Inf(1),
			val:          15,
			minSrc:       "non-negative",
			maxSrc:       "unbounded",
			wantContains: []string{`"min_mm":0`},
			wantAbsent:   []string{`"max_mm"`, "null"},
		},
		{
			name:         "one-sided unbounded below",
			min:          math.Inf(-1),
			max:          100,
			val:          15,
			minSrc:       "unbounded",
			maxSrc:       "upper limit",
			wantContains: []string{`"max_mm":100`},
			wantAbsent:   []string{`"min_mm"`, "null"},
		},
		{
			name:         "doubly unbounded",
			min:          math.Inf(-1),
			max:          math.Inf(1),
			val:          15,
			minSrc:       "none",
			maxSrc:       "none",
			wantContains: []string{`"value_mm":15`},
			wantAbsent:   []string{`"min_mm"`, `"max_mm"`, "null"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := bounds.NewBoundedRange(tc.min, tc.max)
			if err != nil {
				t.Fatalf("NewBoundedRange: %v", err)
			}
			status, err := r.Bind(bounds.InputSeatpostSetback, tc.val)
			if err != nil {
				t.Fatalf("Bind: %v", err)
			}
			wire, err := marshalBoundStatus(status)
			if err != nil {
				t.Fatalf("marshalBoundStatus: %v", err)
			}
			raw, err := json.Marshal(wire)
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			for _, sub := range tc.wantContains {
				if !strings.Contains(string(raw), sub) {
					t.Errorf("JSON %s missing %s", raw, sub)
				}
			}
			for _, sub := range tc.wantAbsent {
				if strings.Contains(string(raw), sub) {
					t.Errorf("JSON %s unexpectedly contains %s", raw, sub)
				}
			}
		})
	}

	for _, tc := range []struct {
		name   string
		status bounds.BoundStatus
	}{
		{"empty Field", bounds.BoundStatus{Value: 10, Min: 0, Max: 20}},
		{"+Inf Min", bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: 10, Min: math.Inf(1), Max: 20}},
		{"-Inf Max", bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: 10, Min: 0, Max: math.Inf(-1)}},
		{"NaN Min", bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: 10, Min: math.NaN(), Max: 20}},
		{"NaN Max", bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: 10, Min: 0, Max: math.NaN()}},
		{"+Inf Value", bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: math.Inf(1), Min: 0, Max: 20}},
		{"inverted Min > Max", bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: 15, Min: 20, Max: 10}},
		{"Value outside [Min, Max]", bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: 25, Min: 0, Max: 20}},
	} {
		t.Run("reject "+tc.name, func(t *testing.T) {
			if _, err := marshalBoundStatus(tc.status); err == nil {
				t.Errorf("marshalBoundStatus(%s) succeeded, want error", tc.name)
			}
		})
	}
}

func TestMarshalPoseRejectsNonFinite(t *testing.T) {
	_, mint := pose.NewCoordinateSystem("test:readout_nonfinite")
	for _, tc := range []struct {
		name string
		p    pose.Pose
	}{
		{"NaN X", pose.NewPose(mint.Point(math.NaN(), 0), 0)},
		{"Inf Y", pose.NewPose(mint.Point(0, math.Inf(1)), 0)},
		{"NaN heading", pose.NewPose(mint.Origin(), pose.Deg(math.NaN()))},
		{"Inf heading", pose.NewPose(mint.Origin(), pose.Deg(math.Inf(-1)))},
	} {
		if _, err := json.Marshal(marshalPose(tc.p)); err == nil {
			t.Errorf("%s: json.Marshal succeeded, want error", tc.name)
		}
	}
}

func TestCompareRowJSONAcrossStatuses(t *testing.T) {
	krampusXL := func(edit func(target *BikeTarget)) Bike {
		q := readoutBike("surly-krampus", "XL", "fox34_120-534x44", "redshift_shockstop_pro")
		q.Settings.SagPct = map[string]float64{"fox34_120-534x44": 20}
		q.Build.Stem, q.Build.SpacersMm = "generic-90--30", 9 // reaches the first case's targets
		edit(&q.Target)
		return q
	}
	cases := []struct {
		name           string
		bike           Bike
		wantStatus     fit.Status
		wantRearFields bool
	}{
		{
			name: "reached with BRP",
			bike: krampusXL(func(target *BikeTarget) {
				target.BRP, target.Grip = pointTarget(-216.2, 714.0), pointTarget(472.7, 689.1)
			}),
			wantStatus:     fit.StatusReached,
			wantRearFields: false,
		},
		{
			name: "hands_out_of_range with BRP",
			bike: krampusXL(func(target *BikeTarget) {
				target.BRP, target.Grip = pointTarget(-216.2, 714.0), pointTarget(700, 700)
			}),
			wantStatus:     fit.StatusHandsOutOfRange,
			wantRearFields: false,
		},
		{
			name: "rear_limit with BRP",
			bike: func() Bike {
				q := readoutBike("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
				q.Target.BRP, q.Target.Grip = pointTarget(-260, 714), pointTarget(453.8, 743)
				return q
			}(),
			wantStatus:     fit.StatusRearLimit,
			wantRearFields: true,
		},
	}

	checkOutcomeFields := func(t *testing.T, label string, raw []byte, wantStatus fit.Status, wantRearFields bool) {
		t.Helper()
		if strings.Contains(string(raw), "null") {
			t.Errorf("%s JSON contains null: %s", label, raw)
		}
		var obj map[string]any
		if err := json.Unmarshal(raw, &obj); err != nil {
			t.Fatalf("%s json.Unmarshal: %v", label, err)
		}
		if got, _ := obj["status"].(string); got != string(wantStatus) {
			t.Errorf("%s status = %q, want %q", label, got, wantStatus)
		}
		for _, k := range []string{"brp_target", "grip_target", "grip_miss_ratio", "grip_miss", "placement", "frame_id", "size", "fork_id", "sag_pct"} {
			if _, ok := obj[k]; !ok {
				t.Errorf("%s missing required key %q", label, k)
			}
		}
		for _, k := range []string{"brp_angle_miss_deg", "rear_limited_by"} {
			if _, has := obj[k]; has != wantRearFields {
				t.Errorf("%s %s present = %v, want %v", label, k, has, wantRearFields)
			}
		}
		for _, k := range []string{"brp_miss", "brp_height_miss_mm"} {
			if _, has := obj[k]; has {
				t.Errorf("%s has %s, which no build status carries but height_out_of_range", label, k)
			}
		}
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			build := placeEnteredCockpit(t, tc.bike)
			raw, err := json.Marshal(CompareRow{
				Setup: compare.Setup{
					FrameID:    tc.bike.Frame,
					SizeName:   tc.bike.Size,
					ForkID:     tc.bike.Build.Fork,
					SagPercent: math.Copysign(0, -1), // verify -0.0 normalization
				},
				Build: build})
			if err != nil {
				t.Fatalf("json.Marshal(CompareRow): %v", err)
			}
			if strings.Contains(string(raw), `"sag_pct":-0`) {
				t.Errorf("CompareRow did not normalize -0.0 sag_pct: %s", raw)
			}
			checkOutcomeFields(t, "CompareRow", raw, tc.wantStatus, tc.wantRearFields)
		})
	}
}

func TestBikeFitAccessorsZeroValueAndParallelRailPitch(t *testing.T) {
	// Unfitted midpoint saddle against a rear_limit BRP target reports
	// saddle_off_target (no counterfactual rear_limited_by), while SaddleFit
	// reports rear_limit.
	qUnfittedQuery := readoutBike("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
	qUnfittedQuery.Target.BRP, qUnfittedQuery.Target.Grip = pointTarget(-260, 714), pointTarget(453.8, 743)
	qUnfitted, err := resolveTestBike(qUnfittedQuery)
	if err != nil {
		t.Fatalf("resolveTestBike unfitted: %v", err)
	}
	resUnfitted, err := qUnfitted.Evaluate()
	if err != nil {
		t.Fatalf("Evaluate unfitted: %v", err)
	}
	if resUnfitted.SaddleFit == nil || resUnfitted.SaddleFit.Status() != fit.StatusRearLimit {
		t.Fatalf("SaddleFit = %+v, want rear_limit", resUnfitted.SaddleFit)
	}
	if resUnfitted.Fit == nil || resUnfitted.Fit.Status() != fit.SubmittedSaddleOffTarget {
		t.Fatalf("unfitted Fit = %+v, want saddle_off_target", resUnfitted.Fit)
	}
	if _, ok := resUnfitted.Fit.RearLimitedBy(); ok {
		t.Error("unfitted Fit.RearLimitedBy() ok = true, want false")
	}

	// Submitting the fitted rear_limit settings reports rear_limit with rear_limited_by.
	fitSettings := resUnfitted.SaddleFit.Placement().Settings
	qFittedLimitQuery := readoutBike("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
	qFittedLimitQuery.Build.PostInsertMm = document.Some(fitSettings.PostInsertMm)
	qFittedLimitQuery.Build.RailOffsetMm = document.Some(fitSettings.RailOffsetMm)
	qFittedLimitQuery.Target.BRP, qFittedLimitQuery.Target.Grip = pointTarget(-260, 714), pointTarget(453.8, 743)
	qFittedLimit, err := resolveTestBike(qFittedLimitQuery)
	if err != nil {
		t.Fatalf("resolveTestBike fitted rear_limit: %v", err)
	}
	resFittedLimit, err := qFittedLimit.Evaluate()
	if err != nil {
		t.Fatalf("Evaluate fitted rear_limit: %v", err)
	}
	if resFittedLimit.Fit == nil || resFittedLimit.Fit.Status() != fit.SubmittedRearLimit {
		t.Fatalf("fitted rear_limit Fit = %+v, want rear_limit", resFittedLimit.Fit)
	}
	if lim, ok := resFittedLimit.Fit.RearLimitedBy(); !ok || len(lim) == 0 {
		t.Fatalf("fitted rear_limit RearLimitedBy() = (%v, %v), want non-empty", lim, ok)
	}

	// A submitted rail pitch parallel to the seat tube axis (where Assemble
	// succeeds) must return an error, not crash Bike.Evaluate, when a BRP
	// target is active.
	seatHeadingDeg := resUnfitted.Placement.Frameset.SeatAxis.HeadingDeg()
	qParallelQuery := readoutBike("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
	qParallelQuery.Settings.SaddleTopPitchDeg = seatHeadingDeg - catalog.DefaultSaddle().Part.LevelRailPitchDeg()
	qParallelQuery.Target = BikeTarget{BRP: pointTarget(-216.2, 714.0)}
	qParallel, err := resolveTestBike(qParallelQuery)
	if err != nil {
		t.Fatalf("resolveTestBike parallel rail_pitch: %v", err)
	}
	// The saddle rails parallel to the seat axis leave the saddle nowhere to
	// move, so it is rejected as the saddle-top pitch input, before any fitting.
	_, err = qParallel.Evaluate()
	var errs document.Errors
	if !errors.As(err, &errs) {
		t.Fatalf("Evaluate parallel saddle-top pitch error = %v, want document.Errors", err)
	}
	if _, ok := errs.Paths()[saddleTopPitchPath]; !ok || len(errs) != 1 {
		t.Fatalf("Evaluate parallel saddle-top pitch paths = %v, want only %s", errs.Paths(), saddleTopPitchPath)
	}
	inputErr, ok := errors.AsType[*bounds.InputError](err)
	if !ok || inputErr.Field != bounds.InputSaddleRailPitch {
		t.Fatalf("Evaluate parallel saddle-top pitch error = %v, want InputSaddleRailPitch", err)
	}

	// Zero-value BikeFit fails MarshalJSON.
	var zero BikeFit
	if _, err := json.Marshal(zero); err == nil {
		t.Error("json.Marshal(zero BikeFit) succeeded, want error")
	}
}

func TestBikeFitSubMicronRearLimitStaysRearLimit(t *testing.T) {
	// Place a bike at its rearward rail-offset stop, then put the BRP target
	// 5e-7 mm further rearward at the same BRP height. FitRear classifies that
	// target as rear_limit, so BikeResult.Fit must agree (status rear_limit,
	// BRPReached() == false) rather than treating <= 1e-6 mm as reached.
	seedQuery := readoutBike("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
	seedQuery.Target = BikeTarget{}
	seed, err := resolveTestBike(seedQuery)
	if err != nil {
		t.Fatalf("resolveTestBike seed: %v", err)
	}
	insBounds, railBounds, err := seed.RearBounds()
	if err != nil {
		t.Fatalf("RearBounds: %v", err)
	}
	atStopQuery := readoutBike("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
	atStopQuery.Build.PostInsertMm = document.Some(insBounds.Midpoint())
	atStopQuery.Build.RailOffsetMm = document.Some(railBounds.Min())
	atStopQuery.Target = BikeTarget{}
	atStop, err := resolveTestBike(atStopQuery)
	if err != nil {
		t.Fatalf("resolveTestBike atStop: %v", err)
	}
	stopRes, err := atStop.Evaluate()
	if err != nil {
		t.Fatalf("Evaluate atStop: %v", err)
	}
	stopBRP := stopRes.Placement.Saddle.BRP.Origin()
	stopGrip := stopRes.Placement.Handlebar.HandGrip.Origin()

	// Turn the target 5e-7 mm of arc rearward past the rail stop, at the
	// stop's BRP height, so the fit places the saddle back at the stop.
	const tinyExceedMm = 5e-7
	stopPolar := bounds.NewBRPPolar(stopBRP)
	tinyTarget := bounds.BRPPolar{HeightMm: stopPolar.HeightMm, Heading: stopPolar.Heading.Turn(pose.Deg(tinyExceedMm / stopPolar.HeightMm * 180 / math.Pi))}.Point()
	qQuery := readoutBike("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
	qQuery.Build.PostInsertMm = document.Some(insBounds.Midpoint())
	qQuery.Build.RailOffsetMm = document.Some(railBounds.Min())
	qQuery.Target.BRP, qQuery.Target.Grip = pointTarget(tinyTarget.X(), tinyTarget.Y()), pointTarget(stopGrip.X(), stopGrip.Y())
	q, err := resolveTestBike(qQuery)
	if err != nil {
		t.Fatalf("resolveTestBike tiny rear_limit: %v", err)
	}
	res, err := q.Evaluate()
	if err != nil {
		t.Fatalf("Evaluate tiny rear_limit: %v", err)
	}
	if res.SaddleFit == nil || res.SaddleFit.Status() != fit.StatusRearLimit {
		t.Fatalf("SaddleFit = %+v, want rear_limit", res.SaddleFit)
	}
	if res.Fit == nil {
		t.Fatal("Fit nil")
	}
	if res.Fit.Status() != fit.SubmittedRearLimit {
		t.Errorf("Fit.Status() = %q, want %q", res.Fit.Status(), fit.SubmittedRearLimit)
	}
	if res.Fit.BRPReached() {
		t.Error("Fit.BRPReached() = true for 5e-7 mm rear_limit, want false")
	}
	// 5e-7 mm of arc at a BRP height near 750 mm is about 4e-8°.
	if miss, ok := res.Fit.BRPAngleMiss(); !ok || !(miss < 0) || miss < -1e-7 {
		t.Errorf("Fit.BRPAngleMiss() = (%v, %v), want a tiny negative miss", miss, ok)
	}
	if lim, ok := res.Fit.RearLimitedBy(); !ok || len(lim) == 0 {
		t.Errorf("Fit.RearLimitedBy() = (%v, %v), want non-empty", lim, ok)
	}
	if !res.Fit.GripReached() {
		t.Error("Fit.GripReached() = false when HandGrip sits at target, want true")
	}
}

// readoutBike returns the starting bike query on the given frame, size, fork,
// and seatpost.
func readoutBike(frame, size, fork, seatpost string) Bike {
	q := StartBike()
	q.Frame, q.Size, q.Build.Fork, q.Build.Seatpost = frame, size, fork, seatpost
	return q
}

// placeEnteredCockpit returns the build of bike's entered stem and spacers on
// its saddle, fitted to the BRP target when bike has one.
func placeEnteredCockpit(t *testing.T, bike Bike) fit.Build {
	t.Helper()
	resolved, err := resolveTestBike(bike)
	if err != nil {
		t.Fatalf("resolveTestBike: %v", err)
	}
	entered, err := resolved.Assemble()
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	rear := fit.FixedRear(entered.SeatedFrameset())
	target := resolved.FitTarget()
	if brp, ok := target.BRP(); ok {
		rearDoF, err := assembly.OpenRearCockpit(entered.SeatedFrameset().Frameset(), resolved.Post.Part, entered.Saddle(), resolved.Params.SaddleTopPitchDeg)
		if err != nil {
			t.Fatalf("OpenRearCockpit: %v", err)
		}
		if rear, err = fit.FitRear(rearDoF, brp); err != nil {
			t.Fatalf("FitRear: %v", err)
		}
	}
	build, err := rear.PlaceCockpit(target.Hands(), resolved.GripOval, resolved.Bar.Part, resolved.Params.SpacersMm, resolved.Stem)
	if err != nil {
		t.Fatalf("PlaceCockpit: %v", err)
	}
	return build
}

// pointTarget returns the fit target at (xMm, yMm).
func pointTarget(xMm, yMm float64) document.Optional[TargetPoint] {
	return document.Some(TargetPoint{XMm: xMm, YMm: yMm})
}

// resolveTestBike resolves q, with the starting coverage query's sag of every
// suspension fork q does not set a sag for. This is what querytest does, which
// this package's own tests cannot import without a cycle.
func resolveTestBike(q Bike) (ResolvedBike, error) {
	sags := maps.Clone(q.Settings.SagPct)
	if sags == nil {
		sags = map[string]float64{}
	}
	for id, pct := range StartCoverage().Settings.SagPct {
		if _, set := sags[id]; !set {
			sags[id] = pct
		}
	}
	q.Settings.SagPct = sags
	return q.Resolve()
}

// TestCompareRowReportedNumbersHaveColumns enforces the rule in
// docs/QUERY_CLAUSES_DESIGN.md: every numeric leaf marshaled on a CompareRow
// of each outcome is either mapped to a column in setupColumns whose value on
// that row's Setup equals the marshaled JSON number, or is a documented
// exception (drawing/target coordinates, signed misses, bound endpoints, or
// part attributes arriving in later slices). It fails closed if any outcome is
// missing, if any exception is never seen, or if any numeric column in
// setupColumns is left uncovered.
func TestCompareRowReportedNumbersHaveColumns(t *testing.T) {
	selectOneRow := func(t *testing.T, frameID, sizeName, forkID, postID string, brp, grip TargetPoint) CompareRow {
		t.Helper()
		q := StartCompare()
		q.Build.Seatpost = postID
		q.Target.BRP = brp
		q.Target.Grip = grip
		q.Limit.RowsPerFrame = document.Some(0)
		resolved, err := q.Resolve()
		if err != nil {
			t.Fatalf("Compare.Resolve: %v", err)
		}
		var trimmed []compare.Frame
		for _, f := range resolved.Request.Frames {
			if f.ID != frameID {
				continue
			}
			var sizes []compare.Size
			for _, sz := range f.Sizes {
				if sz.Name == sizeName {
					sizes = append(sizes, sz)
				}
			}
			var forks []compare.Fork
			for _, fk := range f.Forks {
				if fk.ID == forkID {
					forks = append(forks, fk)
				}
			}
			trimmed = append(trimmed, compare.Frame{ID: f.ID, Sizes: sizes, Forks: forks})
		}
		if len(trimmed) != 1 || len(trimmed[0].Sizes) != 1 || len(trimmed[0].Forks) != 1 {
			t.Fatalf("failed to isolate %s/%s/%s", frameID, sizeName, forkID)
		}
		resolved.Request.Frames = trimmed
		placed, err := SelectCompareSetups(resolved.Request, resolved.Clauses)
		if err != nil {
			t.Fatalf("SelectCompareSetups: %v", err)
		}
		res, err := resolved.ResolveResult(placed)
		if err != nil {
			t.Fatalf("ResolveResult: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("got %d rows for %s/%s/%s, want 1", len(res.Rows), frameID, sizeName, forkID)
		}
		return res.Rows[0]
	}

	rows := []CompareRow{
		selectOneRow(t, "surly-krampus", "XL", "fox34_120-534x44", "setback_15",
			TargetPoint{XMm: -216.2, YMm: 714.0}, TargetPoint{XMm: 472.7, YMm: 689.1}),
		selectOneRow(t, "surly-krampus", "XL", "fox34_120-534x44", "setback_15",
			TargetPoint{XMm: -216.2, YMm: 714.0}, TargetPoint{XMm: 900.0, YMm: 743.0}),
		selectOneRow(t, "otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro",
			TargetPoint{XMm: -260.0, YMm: 714.0}, TargetPoint{XMm: 472.7, YMm: 689.1}),
		selectOneRow(t, "otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro",
			TargetPoint{XMm: -216.0, YMm: 1400.0}, TargetPoint{XMm: 472.7, YMm: 689.1}),
	}

	seenOutcomes := map[fit.Status]bool{}
	for _, row := range rows {
		seenOutcomes[row.Setup.Status] = true
	}
	for _, want := range fit.AllStatuses() {
		if !seenOutcomes[want] {
			t.Fatalf("missing outcome %q in CompareRow test fixtures", want)
		}
	}

	// Map every reported JSON numeric leaf to the setup column that reads it.
	jsonPathToColumn := map[string]string{
		"sag_pct":                                      forkSagPercentColumn,
		"grip_miss_ratio":                              gripMissRatioColumn,
		"grip_miss_distance_mm":                        gripMissDistanceColumn,
		"room.rail.forward_mm":                         railRoomForwardColumn,
		"room.rail.back_mm":                            railRoomBackColumn,
		"room.rail.min_mm":                             railRoomMinColumn,
		"room.insertion.deeper_mm":                     insertionRoomDeeperColumn,
		"room.insertion.shallower_mm":                  insertionRoomShallowerColumn,
		"room.insertion.min_mm":                        insertionRoomMinColumn,
		"room.saddle.forward_deg":                      saddleRoomForwardColumn,
		"room.saddle.back_deg":                         saddleRoomBackColumn,
		"room.saddle.min_deg":                          saddleRoomMinColumn,
		"placement.settings.sag_pct":                   forkSagPercentColumn,
		"placement.settings.fork_a2c_mm":               forkStaticA2cColumn,
		"placement.settings.post_insert_mm":            seatpostInsertionColumn,
		"placement.settings.rail_offset_mm":            railOffsetColumn,
		"placement.settings.rail_pitch_deg":            railPitchColumn,
		"placement.settings.spacers_mm":                spacersColumn,
		"placement.settings.stem_length_mm":            stemLengthColumn,
		"placement.settings.stem_angle_deg":            stemAngleColumn,
		"placement.frameset.effective_a2c_mm":          forkDynamicA2cColumn,
		"placement.frameset.fork_rake_mm":              forkOffsetColumn,
		"placement.seatpost.exposed_mm":                seatpostExposedColumn,
		"placement.bounds.seatpost_insertion.value_mm": seatpostInsertionColumn,
		"placement.bounds.saddle_rail_offset.value_mm": railOffsetColumn,
		"placement.bounds.stem_spacers.value_mm":       spacersColumn,
		"placement.summary.pitch_deg":                  framePitchColumn,
		"placement.summary.leveled_head_tube_deg":      headTubeAngleColumn,
		"placement.summary.leveled_seat_tube_deg":      seatTubeAngleColumn,
		"placement.summary.wheelbase_mm":               wheelbaseColumn,
		"placement.summary.trail_mm":                   trailColumn,
		"placement.summary.rear_center_mm":             rearCenterColumn,
		"placement.summary.rc_wb_ratio_pct":            rcWbRatioColumn,
		"placement.summary.leveled_bb_drop_mm":         bbDropColumn,
		"placement.summary.bb_height_mm":               bbHeightColumn,
		"placement.summary.leveled_reach_mm":           reachColumn,
		"placement.summary.leveled_stack_mm":           stackColumn,
		"placement.summary.ett_mm":                     effectiveTopTubeColumn,
		"placement.summary.seat_axis_to_post_top_mm":   seatAxisToPostTopColumn,
		"placement.summary.brp_height_mm":              brpHeightColumn,
		"placement.summary.brp_to_grip_dist_mm":        brpToGripDistanceColumn,
		"placement.summary.sit_bones_to_grip_rise_mm":  sitBonesToGripRiseColumn,
	}

	// Magnitude columns derived from a signed JSON number.
	signedPathToMagnitudeColumn := map[string]string{
		"brp_angle_miss_deg":                brpAngleMissMagnitudeColumn,
		"brp_height_miss_mm":                brpHeightMissMagnitudeColumn,
		"placement.settings.stem_angle_deg": stemAngleMagnitudeColumn,
	}

	// Documented exceptions per docs/QUERY_CLAUSES_DESIGN.md:
	// - drawing coordinates (poses) and target coordinates
	// - signed misses (their sign convention isn't settled)
	// - placement.bounds.*.min_mm/max_mm endpoints (room columns cover distances)
	// - part attributes arriving in Slice 6 (lower cup, wheel)
	exceptions := map[string]string{
		"brp_target.x_mm":                            "target coordinate",
		"brp_target.y_mm":                            "target coordinate",
		"grip_target.x_mm":                           "target coordinate",
		"grip_target.y_mm":                           "target coordinate",
		"grip_miss.x_mm":                             "signed miss vector",
		"grip_miss.y_mm":                             "signed miss vector",
		"brp_angle_miss_deg":                         "signed miss (magnitude is a column)",
		"brp_height_miss_mm":                         "signed miss (magnitude is a column)",
		"placement.bounds.seatpost_insertion.min_mm": "bound endpoint",
		"placement.bounds.seatpost_insertion.max_mm": "bound endpoint",
		"placement.bounds.saddle_rail_offset.min_mm": "bound endpoint",
		"placement.bounds.saddle_rail_offset.max_mm": "bound endpoint",
		"placement.bounds.stem_spacers.min_mm":       "bound endpoint",
		"placement.bounds.stem_spacers.max_mm":       "bound endpoint",
		"placement.settings.lower_cup_mm":            "part attribute arriving in Slice 6 (lower cup slot)",
		"placement.settings.wheel_radius_mm":         "part attribute arriving in Slice 6 (wheel slot)",
		"placement.frameset.wheel_radius_mm":         "part attribute arriving in Slice 6 (wheel slot)",
	}
	// Columns a query can use though no row reports them.
	unreportedColumns := map[string]string{
		forkTravelColumn: "a row identifies its fork by ID and dimensions, not travel",
	}
	drawingPoses := []string{
		"placement.frameset.bb",
		"placement.frameset.rear_axle",
		"placement.frameset.rear_tire_contact",
		"placement.frameset.seat_axis",
		"placement.frameset.seat_tube_top",
		"placement.frameset.head_tube_top",
		"placement.frameset.head_tube_bottom",
		"placement.frameset.lower_cup_bottom",
		"placement.frameset.fork_steerer_base",
		"placement.frameset.front_axle",
		"placement.frameset.front_tire_contact",
		"placement.seatpost.seat_tube_top",
		"placement.seatpost.shaft_top",
		"placement.seatpost.rail_pivot",
		"placement.saddle.rail_pivot",
		"placement.saddle.rail_clamp",
		"placement.saddle.rail_center",
		"placement.saddle.brp",
		"placement.saddle.sit_bones",
		"placement.stem.head_tube_top",
		"placement.stem.cover_top",
		"placement.stem.spacer_top",
		"placement.stem.steerer_clamp",
		"placement.stem.bar_clamp",
		"placement.handlebar.bar_clamp",
		"placement.handlebar.bar_center",
		"placement.handlebar.hand_grip",
	}
	for _, posePrefix := range drawingPoses {
		exceptions[posePrefix+".origin.x_mm"] = "drawing coordinate"
		exceptions[posePrefix+".origin.y_mm"] = "drawing coordinate"
		exceptions[posePrefix+".heading_deg"] = "drawing coordinate"
	}

	seenMappedPaths := map[string]bool{}
	seenExceptions := map[string]bool{}
	coveredColumns := map[string]bool{}

	var walkJSON func(prefix string, value any, out map[string]float64)
	walkJSON = func(prefix string, value any, out map[string]float64) {
		switch v := value.(type) {
		case map[string]any:
			for k, child := range v {
				path := k
				if prefix != "" {
					path = prefix + "." + k
				}
				walkJSON(path, child, out)
			}
		case []any:
			for i, child := range v {
				walkJSON(fmt.Sprintf("%s[%d]", prefix, i), child, out)
			}
		case float64:
			out[prefix] = v
		}
	}

	for _, row := range rows {
		raw, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("%s: json.Marshal: %v", row.Setup.Status, err)
		}
		var tree any
		if err := json.Unmarshal(raw, &tree); err != nil {
			t.Fatalf("%s: json.Unmarshal: %v", row.Setup.Status, err)
		}
		leaves := map[string]float64{}
		walkJSON("", tree, leaves)

		for path, jsonVal := range leaves {
			colName, isMapped := jsonPathToColumn[path]
			_, isException := exceptions[path]
			if isMapped && isException {
				t.Errorf("%s: path %q is in both jsonPathToColumn and exceptions", row.Setup.Status, path)
			}
			if !isMapped && !isException {
				t.Errorf("%s: reported numeric leaf %q (%v) has no setup column and is not a documented exception", row.Setup.Status, path, jsonVal)
				continue
			}
			if isMapped {
				seenMappedPaths[path] = true
				coveredColumns[colName] = true
				col, ok := lookupSetupColumnEntry(colName)
				if !ok || col.readNumber == nil {
					t.Errorf("mapped column %q is not a numeric setup column", colName)
					continue
				}
				gotVal, ok := col.readNumber(&row.Setup)
				if !ok {
					t.Errorf("%s: column %q returned missing for reported leaf %q = %v", row.Setup.Status, colName, path, jsonVal)
				} else if gotVal != jsonVal {
					t.Errorf("%s: column %q = %.17g, marshaled %q = %.17g", row.Setup.Status, colName, gotVal, path, jsonVal)
				}
			}
			if isException {
				seenExceptions[path] = true
			}
			if magColName, hasMag := signedPathToMagnitudeColumn[path]; hasMag {
				coveredColumns[magColName] = true
				col, ok := lookupSetupColumnEntry(magColName)
				if !ok || col.readNumber == nil {
					t.Errorf("magnitude column %q is not a numeric setup column", magColName)
					continue
				}
				gotVal, ok := col.readNumber(&row.Setup)
				want := math.Abs(jsonVal)
				if !ok || gotVal != want {
					t.Errorf("%s: magnitude column %q = (%v, %v), want (%v, true)", row.Setup.Status, magColName, gotVal, ok, want)
				}
			}
		}

		// Verify height_out_of_range omits room.saddle and leaves saddle room columns missing.
		if row.Setup.Status == fit.StatusHeightOutOfRange {
			for _, colName := range []string{saddleRoomForwardColumn, saddleRoomBackColumn, saddleRoomMinColumn} {
				col, _ := lookupSetupColumnEntry(colName)
				if gotVal, ok := col.readNumber(&row.Setup); ok {
					t.Errorf("height_out_of_range: column %q = %v, want missing", colName, gotVal)
				}
			}
			for path := range leaves {
				if strings.HasPrefix(path, "room.saddle.") {
					t.Errorf("height_out_of_range: unexpectedly emitted %q", path)
				}
			}
		}
	}

	// Fail closed on stale mappings, stale exceptions, or uncovered numeric columns.
	for path := range jsonPathToColumn {
		if !seenMappedPaths[path] {
			t.Errorf("jsonPathToColumn entry %q was never seen in any marshaled CompareRow", path)
		}
	}
	for path, reason := range exceptions {
		if !seenExceptions[path] {
			t.Errorf("exception %q (%s) was never seen in any marshaled CompareRow", path, reason)
		}
	}
	for colName, reason := range unreportedColumns {
		col, ok := lookupSetupColumnEntry(colName)
		if !ok || col.readNumber == nil {
			t.Errorf("unreportedColumns entry %q (%s) is not a numeric setup column", colName, reason)
		} else if coveredColumns[colName] {
			t.Errorf("unreportedColumns entry %q (%s) is now reported in CompareRow JSON", colName, reason)
		}
	}
	for _, col := range setupColumns {
		if col.readNumber != nil && !coveredColumns[col.Name()] && unreportedColumns[col.Name()] == "" {
			t.Errorf("numeric setup column %q is not reported in CompareRow JSON", col.Name())
		}
	}
}
