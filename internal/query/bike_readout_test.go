package query

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/url"
	"strings"
	"testing"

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
	qReached, err := resolveTestBike((url.Values{
		"frame":            {"surly-krampus"},
		"size":             {"L"},
		"build.fork":       {"fox34_120-534x44"},
		"build.seatpost":   {"setback_15"},
		"target.brp.x_mm":  {"-216.2"},
		"target.brp.y_mm":  {"714.0"},
		"target.grip.x_mm": {""}, "target.grip.y_mm": {""},
		"target.hands": {""},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike reached: %v", err)
	}
	resReached, err := qReached.Evaluate(5)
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
	qLimited, err := resolveTestBike((url.Values{
		"frame":            {"otso-fenrir-stainless"},
		"size":             {"L"},
		"build.fork":       {"sid_d1_110"},
		"build.seatpost":   {"redshift_shockstop_pro"},
		"target.brp.x_mm":  {"-260"},
		"target.brp.y_mm":  {"714"},
		"target.grip.x_mm": {""}, "target.grip.y_mm": {""},
		"target.hands": {""},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike rear_limit: %v", err)
	}
	resLimited, err := qLimited.Evaluate(5)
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
	q, err := resolveTestBike((url.Values{
		"frame":            {"surly-krampus"},
		"size":             {"L"},
		"build.fork":       {"fox34_120-534x44"},
		"build.seatpost":   {"setback_15"},
		"target.brp.x_mm":  {"-216.2"},
		"target.brp.y_mm":  {"714.0"},
		"target.grip.x_mm": {"472.7"},
		"target.grip.y_mm": {"689.1"},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike: %v", err)
	}
	res, err := q.Evaluate(5)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if res.SaddleFit == nil || res.Builds == nil || len(res.Builds.Builds) == 0 {
		t.Fatal("expected non-empty SaddleFit and Builds")
	}

	qNoBrp, err := resolveTestBike((url.Values{
		"frame":           {"surly-krampus"},
		"size":            {"L"},
		"build.fork":      {"fox34_120-534x44"},
		"build.seatpost":  {"setback_15"},
		"target.brp.x_mm": {""}, "target.brp.y_mm": {""},
		"target.hands":     {"fixed"},
		"target.grip.x_mm": {"472.7"},
		"target.grip.y_mm": {"689.1"},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike brp=off: %v", err)
	}
	resNoBrp, err := qNoBrp.Evaluate(5)
	if err != nil {
		t.Fatalf("Evaluate brp=off: %v", err)
	}
	noBrpBuild := resNoBrp.Builds.Builds[0]

	for _, tc := range []struct {
		name string
		val  any
	}{
		{
			name: "BikeBuild zero-value fit.Build",
			val:  BikeBuild{ForkID: "fox34_120-534x44"},
		},
		{
			name: "CompareRow zero-value fit.Build",
			val: CompareRow{Row: compare.Row{
				FrameID: "surly-krampus",
				Size:    "L",
				ForkID:  "fox34_120-534x44",
			}},
		},
		{
			name: "CompareRow missing brp_target",
			val: CompareRow{Row: compare.Row{
				FrameID: "surly-krampus",
				Size:    "L",
				ForkID:  "fox34_120-534x44",
				Build:   noBrpBuild.Build,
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

	t.Run("placement summary trail_mm", func(t *testing.T) {
		q, err := resolveTestBike((url.Values{
			"frame":           {"surly-krampus"},
			"size":            {"L"},
			"build.fork":      {"fox34_120-534x44"},
			"build.seatpost":  {"setback_15"},
			"target.brp.x_mm": {""}, "target.brp.y_mm": {""},
			"target.grip.x_mm": {""}, "target.grip.y_mm": {""},
			"target.hands": {""},
		}))
		if err != nil {
			t.Fatalf("resolveTestBike: %v", err)
		}
		res, err := q.Evaluate(1)
		if err != nil {
			t.Fatalf("Evaluate: %v", err)
		}
		res.Placement.Summary.TrailMm = negZero
		raw, err := json.Marshal(res)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		if !strings.Contains(string(raw), `"trail_mm":0,`) {
			t.Errorf("BikeResult JSON did not normalize trail_mm -0.0 to 0: %s", raw)
		}
	})

	t.Run("bike fit exact grip zero", func(t *testing.T) {
		seed, err := resolveTestBike((url.Values{
			"frame":           {"surly-krampus"},
			"size":            {"L"},
			"build.fork":      {"fox34_120-534x44"},
			"build.seatpost":  {"setback_15"},
			"target.brp.x_mm": {""}, "target.brp.y_mm": {""},
			"target.grip.x_mm": {""}, "target.grip.y_mm": {""},
			"target.hands": {""},
		}))
		if err != nil {
			t.Fatalf("resolveTestBike seed: %v", err)
		}
		seedRes, err := seed.Evaluate(1)
		if err != nil {
			t.Fatalf("Evaluate seed: %v", err)
		}
		grip := seedRes.Placement.Handlebar.HandGrip.Origin()
		q, err := resolveTestBike((url.Values{
			"frame":           {"surly-krampus"},
			"size":            {"L"},
			"build.fork":      {"fox34_120-534x44"},
			"build.seatpost":  {"setback_15"},
			"target.brp.x_mm": {""}, "target.brp.y_mm": {""},
			"target.hands":     {"fixed"},
			"target.grip.x_mm": {FormatFloat(grip.X())},
			"target.grip.y_mm": {FormatFloat(grip.Y())},
		}))
		if err != nil {
			t.Fatalf("resolveTestBike exact grip: %v", err)
		}
		res, err := q.Evaluate(1)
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
		if !strings.Contains(string(raw), `"grip_r":0`) {
			t.Errorf("BikeFit JSON missing exact grip_r 0: %s", raw)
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

func TestSharedBuildOutcomeJSONAcrossStatuses(t *testing.T) {
	evalBuild := func(t *testing.T, vals url.Values) BikeBuild {
		t.Helper()
		q, err := resolveTestBike((vals))
		if err != nil {
			t.Fatalf("resolveTestBike: %v", err)
		}
		res, err := q.Evaluate(1)
		if err != nil {
			t.Fatalf("Evaluate: %v", err)
		}
		if res.Builds == nil || len(res.Builds.Builds) == 0 {
			t.Fatal("expected non-empty Builds")
		}
		return res.Builds.Builds[0]
	}

	cases := []struct {
		name           string
		vals           url.Values
		wantStatus     fit.Status
		wantBRPTarget  bool
		wantRearFields bool
	}{
		{
			name: "reached with BRP",
			vals: url.Values{
				"frame": {"surly-krampus"}, "size": {"XL"}, "build.fork": {"fox34_120-534x44"},
				"settings.sag_pct.fox34_120-534x44": {"20"}, "build.seatpost": {"redshift_shockstop_pro"},
				"target.brp.x_mm": {"-216.2"}, "target.brp.y_mm": {"714.0"}, "target.grip.x_mm": {"472.7"}, "target.grip.y_mm": {"689.1"},
			},
			wantStatus:     fit.StatusReached,
			wantBRPTarget:  true,
			wantRearFields: false,
		},
		{
			name: "hands_out_of_range with BRP",
			vals: url.Values{
				"frame": {"surly-krampus"}, "size": {"XL"}, "build.fork": {"fox34_120-534x44"},
				"settings.sag_pct.fox34_120-534x44": {"20"}, "build.seatpost": {"redshift_shockstop_pro"},
				"target.brp.x_mm": {"-216.2"}, "target.brp.y_mm": {"714.0"}, "target.grip.x_mm": {"700"}, "target.grip.y_mm": {"700"},
			},
			wantStatus:     fit.StatusHandsOutOfRange,
			wantBRPTarget:  true,
			wantRearFields: false,
		},
		{
			name: "rear_limit with BRP",
			vals: url.Values{
				"frame": {"otso-fenrir-stainless"}, "size": {"L"}, "build.fork": {"sid_d1_110"},
				"build.seatpost":  {"redshift_shockstop_pro"},
				"target.brp.x_mm": {"-260"}, "target.brp.y_mm": {"714"}, "target.grip.x_mm": {"453.8"}, "target.grip.y_mm": {"743"},
			},
			wantStatus:     fit.StatusRearLimit,
			wantBRPTarget:  true,
			wantRearFields: true,
		},
		{
			name: "reached without BRP",
			vals: url.Values{
				"frame": {"surly-krampus"}, "size": {"XL"}, "build.fork": {"fox34_120-534x44"},
				"settings.sag_pct.fox34_120-534x44": {"20"}, "build.seatpost": {"redshift_shockstop_pro"},
				"target.brp.x_mm": {""}, "target.brp.y_mm": {""}, "target.grip.x_mm": {"472.7"}, "target.grip.y_mm": {"689.1"},
				"target.hands": {"fixed"},
			},
			wantStatus:     fit.StatusReached,
			wantBRPTarget:  false,
			wantRearFields: false,
		},
	}

	checkOutcomeFields := func(t *testing.T, label string, raw []byte, wantStatus fit.Status, wantBRPTarget, wantRearFields bool) map[string]any {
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
		for _, k := range []string{"grip_target", "grip_r", "grip_miss", "placement", "fork_id"} {
			if _, ok := obj[k]; !ok {
				t.Errorf("%s missing required key %q", label, k)
			}
		}
		if _, has := obj["brp_target"]; has != wantBRPTarget {
			t.Errorf("%s brp_target present = %v, want %v", label, has, wantBRPTarget)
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
		return obj
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bb := evalBuild(t, tc.vals)
			if bb.Status() != tc.wantStatus {
				t.Fatalf("build.Status() = %q, want %q", bb.Status(), tc.wantStatus)
			}
			bikeRaw, err := json.Marshal(bb)
			if err != nil {
				t.Fatalf("json.Marshal(BikeBuild): %v", err)
			}
			bikeObj := checkOutcomeFields(t, "BikeBuild", bikeRaw, tc.wantStatus, tc.wantBRPTarget, tc.wantRearFields)

			if !tc.wantBRPTarget {
				return
			}
			cr := CompareRow{
				FrameID:   tc.vals.Get("frame"),
				Size:      tc.vals.Get("size"),
				ForkID:    bb.ForkID,
				SagPct:    math.Copysign(0, -1), // verify -0.0 normalization
				Evaluated: 12,
				Build:     bb.Build}
			cmpRaw, err := json.Marshal(cr)
			if err != nil {
				t.Fatalf("json.Marshal(CompareRow): %v", err)
			}
			if strings.Contains(string(cmpRaw), `"sag_pct":-0`) {
				t.Errorf("CompareRow did not normalize -0.0 sag_pct: %s", cmpRaw)
			}
			cmpObj := checkOutcomeFields(t, "CompareRow", cmpRaw, tc.wantStatus, true, tc.wantRearFields)
			for _, k := range []string{"frame_id", "size", "sag_pct", "evaluated"} {
				if _, ok := cmpObj[k]; !ok {
					t.Errorf("CompareRow missing key %q", k)
				}
			}
			// Shared outcome fields must agree identically between BikeBuild and CompareRow.
			for _, k := range []string{"status", "grip_r", "brp_target", "brp_angle_miss_deg", "rear_limited_by"} {
				bJSON, _ := json.Marshal(bikeObj[k])
				cJSON, _ := json.Marshal(cmpObj[k])
				if string(bJSON) != string(cJSON) {
					t.Errorf("field %q diverged: BikeBuild=%s CompareRow=%s", k, bJSON, cJSON)
				}
			}
		})
	}
}

func TestBikeFitAccessorsZeroValueAndParallelRailPitch(t *testing.T) {
	// Unfitted midpoint saddle against a rear_limit BRP target reports
	// saddle_off_target (no counterfactual rear_limited_by), while SaddleFit
	// reports rear_limit.
	qUnfitted, err := resolveTestBike((url.Values{
		"frame":            {"otso-fenrir-stainless"},
		"size":             {"L"},
		"build.fork":       {"sid_d1_110"},
		"build.seatpost":   {"redshift_shockstop_pro"},
		"target.brp.x_mm":  {"-260"},
		"target.brp.y_mm":  {"714"},
		"target.grip.x_mm": {"453.8"},
		"target.grip.y_mm": {"743"},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike unfitted: %v", err)
	}
	resUnfitted, err := qUnfitted.Evaluate(1)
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
	qFittedLimit, err := resolveTestBike((url.Values{
		"frame":                {"otso-fenrir-stainless"},
		"size":                 {"L"},
		"build.fork":           {"sid_d1_110"},
		"build.seatpost":       {"redshift_shockstop_pro"},
		"build.post_insert_mm": {FormatFloat(fitSettings.PostInsertMm)},
		"build.rail_offset_mm": {FormatFloat(fitSettings.RailOffsetMm)},
		"target.brp.x_mm":      {"-260"},
		"target.brp.y_mm":      {"714"},
		"target.grip.x_mm":     {"453.8"},
		"target.grip.y_mm":     {"743"},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike fitted rear_limit: %v", err)
	}
	resFittedLimit, err := qFittedLimit.Evaluate(1)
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
	qParallel, err := resolveTestBike((url.Values{
		"frame":                         {"otso-fenrir-stainless"},
		"size":                          {"L"},
		"build.fork":                    {"sid_d1_110"},
		"build.seatpost":                {"redshift_shockstop_pro"},
		"settings.saddle_top_pitch_deg": {FormatFloat(float64(seatHeadingDeg - catalog.DefaultSaddle().Part.LevelRailPitchDeg()))},
		"target.brp.x_mm":               {"-216.2"},
		"target.brp.y_mm":               {"714.0"},
		"target.grip.x_mm":              {""}, "target.grip.y_mm": {""},
		"target.hands": {""},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike parallel rail_pitch: %v", err)
	}
	if _, err := qParallel.Assemble(); err != nil {
		t.Fatalf("Assemble parallel rail_pitch: %v", err)
	}
	// Fitted rails take the submitted pitch, so a pitch the fit cannot solve is
	// an error rather than a silent leveling.
	if _, err := qParallel.Evaluate(1); err == nil || !strings.Contains(err.Error(), "parallel to the seat axis") {
		t.Fatalf("Evaluate parallel rail pitch error = %v, want one naming the seat axis", err)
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
	seed, err := resolveTestBike((url.Values{
		"frame":           {"otso-fenrir-stainless"},
		"size":            {"L"},
		"build.fork":      {"sid_d1_110"},
		"build.seatpost":  {"redshift_shockstop_pro"},
		"target.brp.x_mm": {""}, "target.brp.y_mm": {""},
		"target.grip.x_mm": {""}, "target.grip.y_mm": {""},
		"target.hands": {""},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike seed: %v", err)
	}
	insBounds, railBounds, err := seed.RearBounds()
	if err != nil {
		t.Fatalf("RearBounds: %v", err)
	}
	atStop, err := resolveTestBike((url.Values{
		"frame":                {"otso-fenrir-stainless"},
		"size":                 {"L"},
		"build.fork":           {"sid_d1_110"},
		"build.seatpost":       {"redshift_shockstop_pro"},
		"build.post_insert_mm": {FormatFloat(insBounds.Midpoint())},
		"build.rail_offset_mm": {FormatFloat(railBounds.Min())},
		"target.brp.x_mm":      {""}, "target.brp.y_mm": {""},
		"target.grip.x_mm": {""}, "target.grip.y_mm": {""},
		"target.hands": {""},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike atStop: %v", err)
	}
	stopRes, err := atStop.Evaluate(1)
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
	q, err := resolveTestBike((url.Values{
		"frame":                {"otso-fenrir-stainless"},
		"size":                 {"L"},
		"build.fork":           {"sid_d1_110"},
		"build.seatpost":       {"redshift_shockstop_pro"},
		"build.post_insert_mm": {FormatFloat(insBounds.Midpoint())},
		"build.rail_offset_mm": {FormatFloat(railBounds.Min())},
		"target.brp.x_mm":      {fmt.Sprintf("%.15f", tinyTarget.X())},
		"target.brp.y_mm":      {fmt.Sprintf("%.15f", tinyTarget.Y())},
		"target.grip.x_mm":     {FormatFloat(stopGrip.X())},
		"target.grip.y_mm":     {FormatFloat(stopGrip.Y())},
	}))
	if err != nil {
		t.Fatalf("resolveTestBike tiny rear_limit: %v", err)
	}
	res, err := q.Evaluate(1)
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

// resolveTestBike resolves the starting bike query, with the starting
// compare query's sag of every suspension fork, and each key q sets replacing
// its values. A blank value leaves its key absent.
func resolveTestBike(q url.Values) (ResolvedBike, error) {
	values := document.Flatten(StartBike())
	for id, pct := range StartCompare().Settings.SagPct {
		values.Set("settings.sag_pct."+id, FormatFloat(pct))
	}
	maps.Copy(values, q)
	tree, err := document.Unflatten(values)
	if err != nil {
		return ResolvedBike{}, err
	}
	return ResolveBike(tree)
}
