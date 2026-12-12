package query

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
)

func TestSaddleFitAccessorsAndZeroValueGuards(t *testing.T) {
	// Reached saddle fit exposes target and placement, and reports false for
	// BRPMiss and LimitedBy.
	qReached, err := ParseBike(url.Values{
		"frame": {"surly-krampus"},
		"size":  {"L"},
		"fork":  {"fox34_120-534x44"},
		"post":  {"setback_15"},
		"brp_x": {"-216.2"},
		"brp_y": {"714.0"},
		"grip":  {"off"},
	})
	if err != nil {
		t.Fatalf("ParseBike reached: %v", err)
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
	if _, ok := resReached.SaddleFit.BRPMiss(); ok {
		t.Error("reached SaddleFit.BRPMiss() = true, want false")
	}
	if lim, ok := resReached.SaddleFit.LimitedBy(); ok || lim != nil {
		t.Errorf("reached SaddleFit.LimitedBy() = (%v, %v), want (nil, false)", lim, ok)
	}

	// Rear-limit saddle fit exposes BRPMiss and returns a defensive copy from LimitedBy.
	qLimited, err := ParseBike(url.Values{
		"frame": {"otso-fenrir-stainless"},
		"size":  {"L"},
		"fork":  {"sid_d1_110_sag15"},
		"post":  {"redshift_shockstop_pro"},
		"brp_x": {"-260"},
		"brp_y": {"714"},
		"grip":  {"off"},
	})
	if err != nil {
		t.Fatalf("ParseBike rear_limit: %v", err)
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
	miss, ok := resLimited.SaddleFit.BRPMiss()
	if !ok || miss.Norm() < 10 {
		t.Errorf("rear_limit BRPMiss() = (%v, %v), want true with >10 mm miss", miss, ok)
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
		{"BRPMiss", func() { _, _ = zero.BRPMiss() }},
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
	q, err := ParseBike(url.Values{
		"frame":  {"surly-krampus"},
		"size":   {"L"},
		"fork":   {"fox34_120-534x44"},
		"post":   {"setback_15"},
		"brp_x":  {"-216.2"},
		"brp_y":  {"714.0"},
		"grip_x": {"472.7"},
		"grip_y": {"689.1"},
	})
	if err != nil {
		t.Fatalf("ParseBike: %v", err)
	}
	res, err := q.Evaluate(5)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if res.SaddleFit == nil || res.Builds == nil || len(res.Builds.Builds) == 0 {
		t.Fatal("expected non-empty SaddleFit and Builds")
	}
	validBuild := res.Builds.Builds[0]

	qNoBrp, err := ParseBike(url.Values{
		"frame":  {"surly-krampus"},
		"size":   {"L"},
		"fork":   {"fox34_120-534x44"},
		"post":   {"setback_15"},
		"brp":    {"off"},
		"grip_x": {"472.7"},
		"grip_y": {"689.1"},
	})
	if err != nil {
		t.Fatalf("ParseBike brp=off: %v", err)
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
			name: "SaddleFit reached with limited_by",
			val: SaddleFit{
				status:    fit.StatusReached,
				target:    res.SaddleFit.BRPTarget(),
				limitedBy: []bounds.InputField{bounds.InputSaddleRailOffset},
				placement: res.SaddleFit.Placement(),
				valid:     true,
			},
		},
		{
			name: "SaddleFit rear_limit without limited_by",
			val: SaddleFit{
				status:    fit.StatusRearLimit,
				target:    res.SaddleFit.BRPTarget(),
				placement: res.SaddleFit.Placement(),
				valid:     true,
			},
		},
		{
			name: "SaddleFit hands_out_of_range status",
			val: SaddleFit{
				status:    fit.StatusHandsOutOfRange,
				target:    res.SaddleFit.BRPTarget(),
				placement: res.SaddleFit.Placement(),
				valid:     true,
			},
		},
		{
			name: "SaddleFit unknown status",
			val: SaddleFit{
				status:    fit.Status("bogus"),
				target:    res.SaddleFit.BRPTarget(),
				placement: res.SaddleFit.Placement(),
				valid:     true,
			},
		},
		{
			name: "BikeBuild reached with non-empty RearLimitedBy",
			val: func() BikeBuild {
				b := validBuild
				b.Status = fit.StatusReached
				b.RearLimitedBy = []bounds.InputField{bounds.InputSaddleRailOffset}
				return b
			}(),
		},
		{
			name: "BikeBuild hands_out_of_range with non-empty RearLimitedBy",
			val: func() BikeBuild {
				b := validBuild
				b.Status = fit.StatusHandsOutOfRange
				b.RearLimitedBy = []bounds.InputField{bounds.InputSaddleRailOffset}
				return b
			}(),
		},
		{
			name: "BikeBuild rear_limit missing brp_miss or rear_limited_by",
			val: func() BikeBuild {
				b := validBuild
				b.Status = fit.StatusRearLimit
				b.RearLimitedBy = nil
				return b
			}(),
		},
		{
			name: "BikeBuild unknown status",
			val: func() BikeBuild {
				b := validBuild
				b.Status = fit.Status("bogus")
				return b
			}(),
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
		{
			name: "CompareRow reached with non-empty RearLimitedBy",
			val: func() CompareRow {
				b := validBuild.Build
				b.Status = fit.StatusReached
				b.RearLimitedBy = []bounds.InputField{bounds.InputSaddleRailOffset}
				return CompareRow{
					FrameID: "surly-krampus",
					Size:    "L",
					ForkID:  "fox34_120-534x44",
					Build:   b}
			}(),
		},
		{
			name: "CompareRow rear_limit missing brp_miss or rear_limited_by",
			val: func() CompareRow {
				b := validBuild.Build
				b.Status = fit.StatusRearLimit
				b.RearLimitedBy = nil
				return CompareRow{
					FrameID: "surly-krampus",
					Size:    "L",
					ForkID:  "fox34_120-534x44",
					Build:   b}
			}(),
		},
		{
			name: "CompareRow unknown status",
			val: func() CompareRow {
				b := validBuild.Build
				b.Status = fit.Status("bogus")
				return CompareRow{
					FrameID: "surly-krampus",
					Size:    "L",
					ForkID:  "fox34_120-534x44",
					Build:   b}
			}(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if raw, err := json.Marshal(tc.val); err == nil {
				t.Errorf("json.Marshal succeeded with %s, want error", raw)
			}
		})
	}
}
