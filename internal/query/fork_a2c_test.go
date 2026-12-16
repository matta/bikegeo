package query_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// These tests pin the axle-to-crown length a fit result states. A placed fork
// reads its dynamic A2C: its static length less the sag fraction of its
// travel, and a rigid fork reads its static length in both states. Ranked
// builds and compare rows carry the placed fork, so their readings must match
// the dynamic values even though the catalog stores static lengths.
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

// staticFullExtensionNegativeMm are the static A2C lengths of the SID D1 forks.
// A ranked SID build that reports one of them is stating the unsagged length.
var staticFullExtensionNegativeMm = []float64{504.5, 514.5, 524.5}

// sidD1Forks are the SID D1 entries the Fenrir offers.
var sidD1Forks = []string{"sid_d1_100", "sid_d1_110", "sid_d1_120"}

// rankedBuilds evaluates q's ranked builds and fails if there are none.
func rankedBuilds(t *testing.T, q query.Bike) []query.BikeBuild {
	t.Helper()
	r, err := querytest.MustResolveBike(t, q).Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(%s): %v", document.Flatten(q).Encode(), err)
	}
	if r.Builds == nil || len(r.Builds.Builds) == 0 {
		t.Fatalf("Evaluate(%s): no ranked builds", document.Flatten(q).Encode())
	}
	return r.Builds.Builds
}

// assertBuildA2c checks one ranked build's dynamic A2C and rake in mm.
func assertBuildA2c(t *testing.T, name string, b query.BikeBuild, wantA2cMm, wantRakeMm float64) {
	t.Helper()
	fs := b.Placement().Frameset
	assertNear(t, name+" A2C", fs.EffectiveA2cMm, wantA2cMm, 0.05)
	assertNear(t, name+" rake", fs.ForkRakeMm, wantRakeMm, 0.05)
}

// TestRankedBuildsReportDynamicForkA2c checks every ranked build's fork
// reading at the fork's entry sag, or at the sag the case sets.
func TestRankedBuildsReportDynamicForkA2c(t *testing.T) {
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
			for i, b := range rankedBuilds(t, tc.query) {
				if b.ForkID != tc.forkID {
					t.Fatalf("ranked build %d fork = %q, want %q", i, b.ForkID, tc.forkID)
				}
				assertBuildA2c(t, "ranked build", b, tc.wantA2c, tc.wantRake)
			}
		})
	}
}

// TestRankedBuildsFollowSagOverride changes sag on one fork and checks that the
// ranked builds read the new sag's dynamic A2C, not the entry sag's.
func TestRankedBuildsFollowSagOverride(t *testing.T) {
	defaultSag := rankedBuilds(t, fenrirBike("sid_d1_110"))
	overridden := rankedBuilds(t, fenrirBikeAtSag("sid_d1_110", 20))

	// 20% of the 110 mm travel is 22 mm, taken from the 514.5 mm static length.
	for i, b := range overridden {
		if b.Placement().Settings.SagPct != 20 {
			t.Fatalf("ranked build %d SagPct = %v, want 20", i, b.Placement().Settings.SagPct)
		}
		assertBuildA2c(t, "overridden ranked build", b, 492.5, 44)
	}
	if got := defaultSag[0].Placement().Frameset.EffectiveA2cMm; got == overridden[0].Placement().Frameset.EffectiveA2cMm {
		t.Errorf("sag override left the top build's A2C at %v, want it to change", got)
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

// TestRankedBuildsOmitStaticForkA2c checks that no ranked SID build at its
// entry sag reports the static full-extension length.
func TestRankedBuildsOmitStaticForkA2c(t *testing.T) {
	for _, id := range sidD1Forks {
		for i, b := range rankedBuilds(t, fenrirBike(id)) {
			a2c := b.Placement().Frameset.EffectiveA2cMm
			for _, static := range staticFullExtensionNegativeMm {
				if near(a2c, static, 0.05) {
					t.Errorf("%s ranked build %d A2C = %v, the static length %v", id, i, a2c, static)
				}
			}
		}
	}
}

// TestAllForkOptionsEvaluatesEachForkAtItsOwnSag checks that fork_options=all
// evaluates each offered fork at the sag set for that fork (15%, 20%, and the
// rigid 0%), and that changing one fork's sag moves only that fork.
func TestAllForkOptionsEvaluatesEachForkAtItsOwnSag(t *testing.T) {
	checkMixedSags := func(t *testing.T, q query.Bike, sid110SagPct float64) {
		t.Helper()
		raw := document.Flatten(q).Encode()
		b := querytest.MustResolveBike(t, q)
		r, err := b.Evaluate(50)
		if err != nil {
			t.Fatalf("Evaluate(%s): %v", raw, err)
		}
		if r.Builds == nil || len(r.Builds.Builds) == 0 {
			t.Fatalf("Evaluate(%s): no ranked builds", raw)
		}
		wantA2cByFork := map[string]struct {
			sagPct float64
			a2cMm  float64
		}{
			"sid_d1_100":                    {15, 489.5},
			"sid_d1_110":                    {sid110SagPct, 514.5 - sid110SagPct/100*110},
			"lithic_carbon_mountain-495x44": {0, 495.0},
		}
		seen := make(map[string]bool)
		allSeen := make(map[string]int)
		for _, build := range r.Builds.Builds {
			allSeen[build.ForkID]++
			want, ok := wantA2cByFork[build.ForkID]
			if !ok {
				continue
			}
			seen[build.ForkID] = true
			assertNear(t, build.ForkID+" sag", build.Placement().Settings.SagPct, want.sagPct, 1e-9)
			assertNear(t, build.ForkID+" A2C", build.Placement().Frameset.EffectiveA2cMm, want.a2cMm, 0.05)
		}
		for forkID := range wantA2cByFork {
			if !seen[forkID] {
				t.Errorf("%s: fork %q missing from ranked builds (got forks %v)", raw, forkID, allSeen)
			}
		}
	}

	base := fenrirBike("sid_d1_110")
	base.Build.Seatpost = "setback_25"
	base.Target.BRP = document.Some(query.TargetPoint{XMm: -189, YMm: 713.1})
	base.Target.Grip = document.Some(query.TargetPoint{XMm: 453.8, YMm: 748.0})
	// withSag25 sets that fork's sag to 25%, and allForks ranks every fork.
	withSag25 := func(q query.Bike) query.Bike {
		q.Settings.SagPct = map[string]float64{"sid_d1_110": 25}
		return q
	}
	allForks := func(q query.Bike) query.Bike {
		q.Settings.ForkOptions = query.ForkOptionsAll
		return q
	}
	checkMixedSags(t, allForks(base), 15)

	// sag=sid_d1_110:25 sets that fork's sag in the placement and in both fork
	// option modes.
	selectedRes, err := querytest.MustResolveBike(t, withSag25(base)).Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, "selected fork sag override", selectedRes.Placement.Settings.SagPct, 25, 1e-9)
	assertNear(t, "selected fork ranked build sag", selectedRes.Builds.Builds[0].Placement().Settings.SagPct, 25, 1e-9)
	assertNear(t, "selected fork ranked build A2C", selectedRes.Builds.Builds[0].Placement().Frameset.EffectiveA2cMm, 514.5-0.25*110, 0.05)

	allSagRes, err := querytest.MustResolveBike(t, allForks(withSag25(base))).Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, "all-fork placement sag override", allSagRes.Placement.Settings.SagPct, 25, 1e-9)
	checkMixedSags(t, allForks(withSag25(base)), 25)
}
