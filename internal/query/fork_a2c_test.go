package query_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// These tests pin the axle-to-crown length a fit result states. A placed fork
// reads its dynamic A2C: its static length less the sag fraction of its
// travel, and a rigid fork reads its static length in both states. Bike and
// compare results carry the placed fork, so their readings must match the
// dynamic values even though the catalog stores static lengths.
//
// The static lengths are the SID D1 entries', derived from Matt's fork:
// 504.5, 514.5 and 524.5 mm at 100, 110 and 120 mm travel. The Lithic's are
// its published axle settings.

// fenrirBike returns the starting bike query on the Fenrir size L with fork.
func fenrirBike(fork string) query.Bike {
	return bikeOn("otso-fenrir-stainless", "L", fork)
}

// fenrirBikeAtSag returns fenrirBike(fork) with that fork's seated sag set.
func fenrirBikeAtSag(fork string, sagPct float64) query.Bike {
	q := fenrirBike(fork)
	q.Settings.SagPct = map[string]float64{fork: sagPct}
	return q
}

// Compression the Fenrir session measured on the SID, in mm of its 110 mm travel.
const fenrirMeasuredCompressionMm = 16.0

// TestBikeReportsDynamicForkA2c checks the fork reading of the entered build
// and of the fitted saddle's, at the fork's entry sag or the sag the case sets.
func TestBikeReportsDynamicForkA2c(t *testing.T) {
	const sag16MmPct = 100 * fenrirMeasuredCompressionMm / 110
	cases := []struct {
		name     string
		query    query.Bike
		forkID   string
		wantA2c  float64
		wantRake float64
	}{
		// SID D1 100: 504.5 static, less 15% or 20% of 100 mm travel.
		{"SID D1 100 at 15% sag", fenrirBike("sid_d1_100"), "sid_d1_100", 489.5, 44},
		{"SID D1 100 at 20% sag", fenrirBikeAtSag("sid_d1_100", 20), "sid_d1_100", 484.5, 44},
		// SID D1 110: 514.5 static, less 15% or 20% of 110 mm travel.
		{"SID D1 110 at 15% sag", fenrirBike("sid_d1_110"), "sid_d1_110", 498, 44},
		{"SID D1 110 at 20% sag", fenrirBikeAtSag("sid_d1_110", 20), "sid_d1_110", 492.5, 44},
		// Same fork at the measured 16 mm compression: 514.5 less 16 mm.
		{"SID D1 110 at 16 mm compression", fenrirBikeAtSag("sid_d1_110", sag16MmPct), "sid_d1_110", 498.5, 44},
		// SID D1 120: 524.5 static, less 20% of 120 mm travel.
		{"SID D1 120 at 20% sag", fenrirBike("sid_d1_120"), "sid_d1_120", 500.5, 44},
		// Rigid Lithic: dynamic equals static.
		{"Lithic 495 mm axle", fenrirBike("lithic_carbon_mountain-495x44"), "lithic_carbon_mountain-495x44", 495, 44},
		{"Lithic 498 mm axle", fenrirBike("lithic_carbon_mountain-498x51.5"), "lithic_carbon_mountain-498x51.5", 498, 51.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := querytest.MustResolveBike(t, tc.query).Evaluate(1)
			if err != nil {
				t.Fatal(err)
			}
			if result.ForkID != tc.forkID {
				t.Fatalf("fork = %q, want %q", result.ForkID, tc.forkID)
			}
			for name, placement := range map[string]assembly.Placement{
				"entered build": result.Placement,
				"fitted saddle": result.SaddleFit.Placement(),
			} {
				assertNear(t, name+" A2C", placement.Frameset.EffectiveA2cMm, tc.wantA2c, 0.05)
				assertNear(t, name+" rake", placement.Frameset.ForkRakeMm, tc.wantRake, 0.05)
			}
		})
	}
}

// TestCompareRowReportsDynamicForkA2c checks the Fenrir compare row for the
// SID D1 110 at 15% sag.
func TestCompareRowReportsDynamicForkA2c(t *testing.T) {
	_, _, row := selectRow(t, query.StartCompare(), bikeRow{"otso-fenrir-stainless", "L", "sid_d1_110", 15})
	fs := row.Build.Placement().Frameset
	assertNear(t, "compare A2C", fs.EffectiveA2cMm, 498, 0.05)
	assertNear(t, "compare rake", fs.ForkRakeMm, 44, 0.05)
}
