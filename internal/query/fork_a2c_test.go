package query_test

import (
	"strconv"
	"testing"

	"github.com/matta/bikegeo/internal/query"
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

const fenrirFrameQuery = "frame=otso-fenrir-stainless&size=L&"

// Compression the Fenrir session measured on the SID, in mm of its 110 mm travel.
const fenrirMeasuredCompressionMm = 16.0

// staticFullExtensionNegativeMm are the static A2C lengths of the SID D1 forks.
// A ranked SID build that reports one of them is stating the unsagged length.
var staticFullExtensionNegativeMm = []float64{504.5, 514.5, 524.5}

// sidD1Forks are the SID D1 entries the Fenrir offers.
var sidD1Forks = []string{"sid_d1_100_sag15", "sid_d1_100_sag20", "sid_d1_110_sag15", "sid_d1_110_sag20", "sid_d1_120_sag20"}

// rankedBuilds evaluates raw's ranked builds and fails if there are none.
func rankedBuilds(t *testing.T, raw string) []query.BikeBuild {
	t.Helper()
	r, err := mustParseBike(t, raw).Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(%q): %v", raw, err)
	}
	if r.Builds == nil || len(r.Builds.Builds) == 0 {
		t.Fatalf("Evaluate(%q): no ranked builds", raw)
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
// reading at the fork's default sag, or at the sag the case sets.
func TestRankedBuildsReportDynamicForkA2c(t *testing.T) {
	sag16MmPct := strconv.FormatFloat(100*fenrirMeasuredCompressionMm/110, 'f', -1, 64)
	cases := []struct {
		name     string
		raw      string
		forkID   string
		wantA2c  float64
		wantRake float64
	}{
		// SID D1 100: 504.5 static, less 15% or 20% of 100 mm travel.
		{"SID D1 100 at 15% sag", fenrirFrameQuery + "fork=sid_d1_100_sag15", "sid_d1_100_sag15", 489.5, 44},
		{"SID D1 100 at 20% sag", fenrirFrameQuery + "fork=sid_d1_100_sag20", "sid_d1_100_sag20", 484.5, 44},
		// SID D1 110: 514.5 static, less 15% or 20% of 110 mm travel.
		{"SID D1 110 at 15% sag", fenrirFrameQuery + "fork=sid_d1_110_sag15", "sid_d1_110_sag15", 498, 44},
		{"SID D1 110 at 20% sag", fenrirFrameQuery + "fork=sid_d1_110_sag20", "sid_d1_110_sag20", 492.5, 44},
		// Same fork at the measured 16 mm compression: 514.5 less 16 mm.
		{"SID D1 110 at 16 mm compression", fenrirFrameQuery + "fork=sid_d1_110_sag15&sag=" + sag16MmPct, "sid_d1_110_sag15", 498.5, 44},
		// SID D1 120: 524.5 static, less 20% of 120 mm travel.
		{"SID D1 120 at 20% sag", fenrirFrameQuery + "fork=sid_d1_120_sag20", "sid_d1_120_sag20", 500.5, 44},
		// Rigid Lithic: dynamic equals static.
		{"Lithic 495 mm axle", fenrirFrameQuery + "fork=lithic_carbon_mountain-495x44", "lithic_carbon_mountain-495x44", 495, 44},
		{"Lithic 498 mm axle", fenrirFrameQuery + "fork=lithic_carbon_mountain-498x51.5", "lithic_carbon_mountain-498x51.5", 498, 51.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for i, b := range rankedBuilds(t, tc.raw) {
				if b.ForkID != tc.forkID {
					t.Fatalf("ranked build %d fork = %q, want %q", i, b.ForkID, tc.forkID)
				}
				assertBuildA2c(t, "ranked build", b, tc.wantA2c, tc.wantRake)
			}
		})
	}
}

// TestRankedBuildsFollowSagOverride changes sag on one fork and checks that the
// ranked builds read the new sag's dynamic A2C, not the default sag's.
func TestRankedBuildsFollowSagOverride(t *testing.T) {
	defaultSag := rankedBuilds(t, fenrirFrameQuery+"fork=sid_d1_110_sag15")
	overridden := rankedBuilds(t, fenrirFrameQuery+"fork=sid_d1_110_sag15&sag=20")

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
	_, _, row := rankRow(t, "", bikeRow{"otso-fenrir-stainless", "L", "sid_d1_110_sag15", 15})
	fs := row.Build.Placement().Frameset
	assertNear(t, "compare A2C", fs.EffectiveA2cMm, 498, 0.05)
	assertNear(t, "compare rake", fs.ForkRakeMm, 44, 0.05)
}

// TestRankedBuildsOmitStaticForkA2c checks that no ranked SID build at its
// default sag reports the static full-extension length.
func TestRankedBuildsOmitStaticForkA2c(t *testing.T) {
	for _, id := range sidD1Forks {
		raw := fenrirFrameQuery + "fork=" + id
		for i, b := range rankedBuilds(t, raw) {
			a2c := b.Placement().Frameset.EffectiveA2cMm
			for _, static := range staticFullExtensionNegativeMm {
				if near(a2c, static, 0.05) {
					t.Errorf("%s ranked build %d A2C = %v, the static length %v", raw, i, a2c, static)
				}
			}
		}
	}
}

// TestAllForkOptionsEvaluatesEachForkAtItsOwnSag checks that fork_options=all
// evaluates mixed travel-class forks at each fork's own sag (15% vs 20% vs 0%)
// when sag is unset, and continues to evaluate each offered fork at its own
// sag even when &sag=25 overrides the selected fork.
func TestAllForkOptionsEvaluatesEachForkAtItsOwnSag(t *testing.T) {
	checkMixedSags := func(t *testing.T, raw string) {
		t.Helper()
		b := mustParseBike(t, raw)
		r, err := b.Evaluate(50)
		if err != nil {
			t.Fatalf("Evaluate(%q): %v", raw, err)
		}
		if r.Builds == nil || len(r.Builds.Builds) == 0 {
			t.Fatalf("Evaluate(%q): no ranked builds", raw)
		}
		wantA2cByFork := map[string]struct {
			sagPct float64
			a2cMm  float64
		}{
			"sid_d1_100_sag15":              {15, 489.5},
			"sid_d1_110_sag15":              {15, 498.0},
			"sid_d1_110_sag20":              {20, 492.5},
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

	const base = fenrirFrameQuery + "post=setback_25&brp_x=-189&brp_y=713.1&grip_x=453.8&grip_y=748.0&fork=sid_d1_110_sag15"
	checkMixedSags(t, base+"&fork_options=all")

	// When &sag=25 is set, the selected fork uses 25% sag in Placement (and in
	// fork_options=selected), while fork_options=all keeps each offered fork at
	// its own sag so rigid forks and different travel classes stay valid.
	selectedRes, err := mustParseBike(t, base+"&sag=25").Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, "selected fork sag override", selectedRes.Placement.Settings.SagPct, 25, 1e-9)
	assertNear(t, "selected fork ranked build sag", selectedRes.Builds.Builds[0].Placement().Settings.SagPct, 25, 1e-9)
	assertNear(t, "selected fork ranked build A2C", selectedRes.Builds.Builds[0].Placement().Frameset.EffectiveA2cMm, 514.5-0.25*110, 0.05)

	allSagRes, err := mustParseBike(t, base+"&fork_options=all&sag=25").Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, "all-fork placement sag override", allSagRes.Placement.Settings.SagPct, 25, 1e-9)
	checkMixedSags(t, base+"&fork_options=all&sag=25")
}
