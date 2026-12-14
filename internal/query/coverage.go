// The coverage query, its resolution into a fit coverage request with the same
// hardware as the frame ranking, and the readout that makes each build
// inspectable in bikegeo bike.

package query

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/pose"
)

// Coverage is a coverage query: it counts the passing fits around one fit
// target for every size and compatible fork of every catalog frame with one
// seatpost. Each key has one role:
//   - filter (filter.fork): removes builds before fitting; repeats of the key
//     combine with OR
//   - setting (build, target, settings, scenarios): changes how every build is
//     fitted; sag names each suspension fork the filter keeps, plus the
//     anchor's, and no other
//   - reference (anchor, landmarks): adds figures measured against it, without
//     adding, removing or reordering builds
//   - order (order): sorts the builds before the limit applies
//   - limit (limit): caps the ordered list
type Coverage struct {
	// Filter removes builds before fitting.
	Filter CoverageFilter `json:"filter"`
	// Build holds the part choices every build shares.
	Build ComparisonBuild `json:"build"`
	// Target is the nominal BRP and HandGrip targets every build is covered
	// around.
	Target NominalTarget `json:"target"`
	// Settings change how every build is fitted. sag_pct names each
	// suspension fork the filter keeps, plus the anchor's, and no other.
	Settings Settings `json:"settings"`
	// Scenarios is "nominal" to cover only the target the query gives, or
	// "uncertainty" to also cover every build at the target shifted within
	// the recorded measurement uncertainty. Unset, it is "nominal".
	//
	// An uncertainty query covers 49 targets: the given one, then single
	// coordinate shifts and box corners at 1 and 2 standard deviations of the
	// uncertainty recorded for the Fenrir fit measurement, whatever target the
	// query gives. They model how far off the measured position may be, not
	// where the rider might move the saddle; brp_reach and landmarks answer
	// that. No field changes the box. It is much slower than a nominal query,
	// and a fork filter narrows it.
	Scenarios document.Optional[string] `json:"scenarios"`
	// Anchor is the reference build that overlap counts and handling
	// differences are measured against. Unset, no build reports them. The
	// readout's anchor field always reports it, whatever the filter and
	// limit; it appears among the builds only when the filter selects it and
	// the limit keeps it, as an ordinary row.
	Anchor document.Optional[CoverageAnchor] `json:"anchor"`
	// Landmarks adds per-build figures at saddle positions.
	Landmarks CoverageLandmarks `json:"landmarks"`
	// Order is "coverage" or "anchor_overlap". Unset, it is "coverage".
	//
	// Under "coverage", frontier builds come first, then the rest, each by
	// most fits at the given target, and the limit never cuts the frontier.
	// At the given target alone the frontier is every build tied for the most
	// fits, so rows = 1 can return several builds. With scenarios =
	// "uncertainty", rows = 1 returns exactly the frontier.
	//
	// Under "anchor_overlap", builds sharing equally many fits sort most fits
	// first, and the limit applies uniformly in that order. Shared plus
	// anchor-only fits always equal the anchor's fit count, so this is also
	// fewest anchor-only fits first. It needs an anchor.
	Order document.Optional[string] `json:"order"`
	// Limit caps the ordered builds. Both caps default to 0, which keeps
	// every build.
	Limit Limit `json:"limit"`
}

// CoverageFilter selects the builds to cover.
type CoverageFilter struct {
	// Fork keeps the builds whose fork matches any value: "all" (the same as
	// no filter), "rigid", "suspension", a suspension travel in mm, a fork
	// model ID, or a variant ID. No value keeps every fork.
	Fork []string `json:"fork"`
}

// CoverageAnchor names the reference build that overlap counts and handling
// differences are measured against.
type CoverageAnchor struct {
	// Frame is the catalog frame ID.
	Frame string `json:"frame"`
	// Size is a size name on that frame.
	Size string `json:"size"`
	// Fork is the fork_id of a coverage build on that frame.
	Fork string `json:"fork"`
}

// CoverageLandmarks adds per-build figures at saddle positions along the
// circle about BB at the target's BRP height.
type CoverageLandmarks struct {
	// BRPAngleDeltaDeg lists landmarks as angles from the target's BRP angle,
	// in degrees, measured as brp_angle_deg is. Positive is steeper, moving BRP
	// forward. Values must be distinct, and are reported in the order given.
	BRPAngleDeltaDeg []pose.Deg `json:"brp_angle_delta_deg"`
}

// ResolvedCoverage holds a coverage query resolved against the catalog: the
// selected seatpost and the ready-to-run coverage request.
type ResolvedCoverage struct {
	Query   Coverage
	Post    catalog.Seatpost
	Request compare.CoverageRequest

	order            coverageOrder
	scenarios        coverageScenarios
	topPerFrame, top int // readout caps when the readout orders by anchor overlap
}

// coverageOrder names the quantity that orders the coverage readout.
type coverageOrder string

const (
	// coverageOrderCoverage puts the builds that reach the most fits first.
	coverageOrderCoverage coverageOrder = "coverage"
	// coverageOrderAnchorOverlap puts the builds that share the most fits
	// with the anchor first.
	coverageOrderAnchorOverlap coverageOrder = "anchor_overlap"
)

// coverageScenarios names the set of targets every build is covered at.
type coverageScenarios string

const (
	// coverageScenariosNominal covers only the target the query gives.
	coverageScenariosNominal coverageScenarios = "nominal"
	// coverageScenariosUncertainty also covers that target shifted within the
	// recorded measurement uncertainty.
	coverageScenariosUncertainty coverageScenarios = "uncertainty"
)

// The dotted paths of the coverage-only fields that resolving checks.
const (
	coverageForkPath      = "filter.fork"
	coverageScenariosPath = "scenarios"
	coverageOrderPath     = "order"
	coverageLandmarkPath  = "landmarks.brp_angle_delta_deg"
	anchorFramePath       = "anchor.frame"
	anchorSizePath        = "anchor.size"
	anchorForkPath        = "anchor.fork"
)

// CoverageBuild is the coverage of one frame, size, and fork. Its figures hold
// at the nominal target, except those only an uncertainty query reports: the
// embedded fit range and Frontier span every covered target.
type CoverageBuild struct {
	AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
	FrameID       string                `json:"frame_id"`
	Size          string                `json:"size"`
	// ForkID is the fork variant ID, the value anchor.fork takes.
	ForkID string `json:"fork_id"`
	// Fork is the fork at its seated sag. Its axle-to-crown is dynamic.
	Fork CoverageFork `json:"fork"`
	// Handling is the dynamic geometry.
	Handling CoverageHandling `json:"handling"`
	// BRPReach is how far the saddle can move along the circle about BB at the
	// target's BRP height. In range, it gives front_delta_deg and
	// rear_delta_deg, angles from the target's BRP angle measured as
	// brp_angle_deg is, so the front end is the larger, plus the hands_short
	// stretches sampled at each tenth of a degree and both exact ends;
	// height_miss gives brp_height_miss_mm, the target minus the nearest
	// reachable height.
	BRPReach BRPReach `json:"brp_reach"`
	// Landmarks holds one entry per requested brp_angle_delta_deg, in query
	// order. Reachable gives hands_passing in the hand neighborhood;
	// out_of_range gives miss_deg, the landmark minus the nearer end;
	// height_miss means the target BRP height is out of reach.
	Landmarks []LandmarkReach `json:"landmarks"`
	// FitCount is the number of sampled fits the build reaches.
	FitCount int `json:"fit_count"`
	// CoverageFitRange adds min_fit_count and max_fit_count with
	// scenarios = "uncertainty": the fewest and most fits the build reaches
	// across the covered targets. Every other figure holds at the given target.
	*CoverageFitRange
	// Frontier is reported with scenarios = "uncertainty": on_frontier when no
	// other selected build reaches at least as many fits at every target and
	// more at one; beaten when one does, with beaten_by listing the frontier
	// builds that (frame_id, size, fork_id), in frontier order, even if the
	// limit cuts them.
	Frontier Frontier `json:"frontier,omitempty"`
	// BikeQuery is the dotted query that rebuilds the build in bikegeo bike.
	BikeQuery string `json:"bike_query"`
	// Overlap is reported with an anchor: anchor_only, build_only and shared
	// are the fits only the anchor, only the build, or both reach.
	Overlap *CoverageOverlap `json:"overlap,omitempty"`
	// HandlingVsAnchor is reported with an anchor: each handling value as
	// build minus anchor.
	HandlingVsAnchor *CoverageHandling `json:"handling_vs_anchor,omitempty"`
}

// CoverageFork describes the fork as placed at its seated sag.
type CoverageFork struct {
	TravelMm float64 `json:"travel_mm"`
	SagPct   float64 `json:"sag_pct"`
	Rigid    bool    `json:"rigid"`
	A2cMm    float64 `json:"a2c_mm"`
	OffsetMm float64 `json:"offset_mm"`
}

// MarshalJSON encodes f with -0.0 normalized to 0.
func (f CoverageFork) MarshalJSON() ([]byte, error) {
	type fields CoverageFork
	f.TravelMm = normalizeZero(f.TravelMm)
	f.SagPct = normalizeZero(f.SagPct)
	f.A2cMm = normalizeZero(f.A2cMm)
	f.OffsetMm = normalizeZero(f.OffsetMm)
	return json.Marshal(fields(f))
}

// CoverageHandling holds dynamic geometry in millimeters or its signed
// difference from the anchor.
type CoverageHandling struct {
	// TrailMm is the dynamic trail.
	TrailMm float64 `json:"trail_mm"`
	// BbDropMm is the BB drop with the bike leveled.
	BbDropMm float64 `json:"bb_drop_mm"`
	// RearCenterMm is the horizontal rear center.
	RearCenterMm float64 `json:"rear_center_mm"`
	// WheelbaseMm is the horizontal wheelbase.
	WheelbaseMm float64 `json:"wheelbase_mm"`
}

// MarshalJSON encodes h with -0.0 normalized to 0.
func (h CoverageHandling) MarshalJSON() ([]byte, error) {
	type fields CoverageHandling
	h.TrailMm = normalizeZero(h.TrailMm)
	h.BbDropMm = normalizeZero(h.BbDropMm)
	h.RearCenterMm = normalizeZero(h.RearCenterMm)
	h.WheelbaseMm = normalizeZero(h.WheelbaseMm)
	return json.Marshal(fields(h))
}

// CoverageOverlap describes how a build's nominal fits overlap with the anchor's.
type CoverageOverlap struct {
	AnchorOnly int `json:"anchor_only"`
	BuildOnly  int `json:"build_only"`
	Shared     int `json:"shared"`
}

// CoverageResult is the CLI JSON readout for a coverage request.
type CoverageResult struct {
	AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
	// Target is the nominal BRP height and angle. The angle is measured about
	// BB as a geometry chart measures a seat tube angle, from horizontal on the
	// forward side, so a larger angle is steeper, further forward.
	Target CoverageTarget `json:"target"`
	// FitTotal is the number of fits sampled around the target for every
	// build.
	FitTotal int `json:"fit_total"`
	// RowCount is the number of builds the filter selects, before the limit.
	RowCount int `json:"row_count"`
	// Anchor is the full build readout of the anchor when the query has one.
	// With scenarios = "uncertainty" it has the fit range and no frontier.
	Anchor *CoverageBuild `json:"anchor,omitempty"`
	// Builds are the kept builds, in readout order.
	Builds []CoverageBuild `json:"builds"`
}

// CoverageTarget gives the nominal BRP height from BB and its chart angle.
type CoverageTarget struct {
	BRPHeightMm float64  `json:"brp_height_mm"`
	BRPAngleDeg pose.Deg `json:"brp_angle_deg"`
}

// MarshalJSON encodes t with -0.0 normalized to 0.
func (t CoverageTarget) MarshalJSON() ([]byte, error) {
	type fields CoverageTarget
	t.BRPHeightMm = normalizeZero(t.BRPHeightMm)
	t.BRPAngleDeg = normalizeDeg(t.BRPAngleDeg)
	return json.Marshal(fields(t))
}

// ResolveCoverage decodes a coverage query document and resolves it. Every
// rejected field is reported, by its dotted path, in one document.Errors.
func ResolveCoverage(tree map[string]any) (ResolvedCoverage, error) {
	var c Coverage
	if err := document.Decode(tree, &c); err != nil {
		return ResolvedCoverage{}, err
	}
	return c.Resolve()
}

// Resolve resolves c against the catalog into a ready-to-run coverage
// request, using the reference grid. Every rejected field is reported, by its
// dotted path, in one document.Errors.
func (c Coverage) Resolve() (ResolvedCoverage, error) {
	if err := catalog.Check(); err != nil {
		return ResolvedCoverage{}, err
	}
	var errs document.Errors
	frames := CatalogFrames()
	forkFilter := resolveCoverageForkFilter(c.Filter.Fork, &errs)
	landmarks := c.Landmarks.resolve(&errs)
	topPerFrame, top := c.Limit.resolve(0, 0, &errs)
	post := c.Build.resolve(&errs)
	oval, err := c.Settings.GripOval.resolve(&errs)
	if err != nil {
		return ResolvedCoverage{}, err
	}
	pitchOK := resolveSaddleTopPitch(c.Settings.SaddleTopPitchDeg, &errs)
	scenarios := resolveCoverageScenarios(c.Scenarios, &errs)
	anchor, anchorOK := resolveCoverageAnchor(c.Anchor, frames, &errs)
	_, anchored := c.Anchor.Get()
	order := resolveCoverageOrder(c.Order, anchored, &errs)
	brp, grip := c.Target.points()
	coupled := HandsCoupled
	var targets []assembly.FitTarget
	if target := resolveFitTarget(&brp, &grip, &coupled, &errs); targetHasBRP(target) {
		targets, err = coverageTargets(scenarios, target)
		if err != nil {
			return ResolvedCoverage{}, err
		}
	}
	// Which forks need a sag follows from the filter and the anchor, so a
	// rejected one leaves the sags unchecked rather than cascading.
	var sags map[string]float64
	if _, filtered := document.Errors(errs).Paths()[coverageForkPath]; !filtered && anchorOK {
		sags = resolveSagPct(c.Settings.SagPct, coverageSagForks(frames, forkFilter, anchor), &errs)
	}
	if err := errs.Err(); err != nil {
		return ResolvedCoverage{}, err
	}

	neighborhood, err := compare.NewFitNeighborhood(compare.DefaultNeighborhoodSpec(0.1, 1))
	if err != nil {
		return ResolvedCoverage{}, fmt.Errorf("reference fit neighborhood: %w", err)
	}
	hardware, _ := defaultCompareHardware(post)
	if pitchOK {
		hardware.DynamicRailPitch = railPitchFor(hardware.Saddle, c.Settings.SaddleTopPitchDeg)
	}
	resolved := ResolvedCoverage{
		Query:     c,
		Post:      post,
		order:     order,
		scenarios: scenarios,
		Request: compare.CoverageRequest{
			Frames:       frames,
			ForkSagPct:   sags,
			ForkFilter:   forkFilter,
			Wheels:       hardware.Wheels,
			UpperStackMm: hardware.UpperStackMm,
			MaxSpacersMm: hardware.MaxSpacersMm,
			Cockpit: compare.CockpitSetup{
				Seatpost:         hardware.Seatpost,
				Saddle:           hardware.Saddle,
				DynamicRailPitch: hardware.DynamicRailPitch,

				Stems:        hardware.Stems,
				SpacerStepMm: hardware.SpacerStepMm,
				Handlebar:    hardware.Handlebar,
				GripOval:     oval,
			},
			Neighborhood:   neighborhood,
			Scenarios:      targets,
			BRPAngleDeltas: landmarks,
			Anchor:         anchor,
			TopPerFrame:    topPerFrame,
			Top:            top,
		},
	}
	if order == coverageOrderAnchorOverlap {
		// The core prunes in dominance order. Keep all candidates until the
		// readout has sorted by the fits each build shares with the anchor.
		resolved.topPerFrame, resolved.top = topPerFrame, top
		resolved.Request.TopPerFrame, resolved.Request.Top = 0, 0
	}
	return resolved, nil
}

// coverageSagForks lists the suspension forks coverage evaluates: those the
// filter keeps on some frame, and the anchor's.
func coverageSagForks(frames []compare.Frame, filter func(compare.Fork) bool, anchor *compare.RowKey) []catalog.ForkOption {
	evaluated := make(map[string]bool)
	for _, frame := range frames {
		for _, fork := range frame.Forks {
			if filter == nil || filter(fork) {
				evaluated[fork.ID] = true
			}
		}
	}
	if anchor != nil {
		evaluated[anchor.ForkID] = true
	}
	return slices.DeleteFunc(SuspensionForks(), func(fork catalog.ForkOption) bool { return !evaluated[fork.ID()] })
}

// resolve returns the landmarks in the order given, rejecting a repeat, as the
// counter-clockwise deltas compare takes: a chart angle grows clockwise.
func (l CoverageLandmarks) resolve(errs *document.Errors) []pose.Deg {
	deltas := make([]pose.Deg, 0, len(l.BRPAngleDeltaDeg))
	seen := make(map[pose.Deg]bool, len(l.BRPAngleDeltaDeg))
	for _, delta := range l.BRPAngleDeltaDeg {
		if seen[delta] {
			*errs = append(*errs, fieldError(coverageLandmarkPath, FormatFloat(float64(delta)), "repeats %v°", delta))
		}
		seen[delta] = true
		deltas = append(deltas, -delta)
	}
	return deltas
}

// resolveCoverageAnchor looks up the anchor on the catalog frames. The bool
// reports whether the anchor, or its absence, is valid.
func resolveCoverageAnchor(anchor document.Optional[CoverageAnchor], frames []compare.Frame, errs *document.Errors) (*compare.RowKey, bool) {
	value, set := anchor.Get()
	if !set {
		return nil, true
	}
	frameIndex := slices.IndexFunc(frames, func(frame compare.Frame) bool { return frame.ID == value.Frame })
	if frameIndex < 0 {
		*errs = append(*errs, fieldError(anchorFramePath, value.Frame, "unknown frame %q", value.Frame))
		return nil, false
	}
	frame := frames[frameIndex]
	ok := true
	if !slices.ContainsFunc(frame.Sizes, func(size compare.Size) bool { return size.Name == value.Size }) {
		*errs = append(*errs, fieldError(anchorSizePath, value.Size, "size %q is unavailable on frame %q", value.Size, frame.ID))
		ok = false
	}
	if !slices.ContainsFunc(frame.Forks, func(fork compare.Fork) bool { return fork.ID == value.Fork }) {
		*errs = append(*errs, fieldError(anchorForkPath, value.Fork, "fork %q is unavailable on frame %q; use the fork_id of a coverage build", value.Fork, frame.ID))
		ok = false
	}
	if !ok {
		return nil, false
	}
	return &compare.RowKey{FrameID: value.Frame, Size: value.Size, ForkID: value.Fork}, true
}

// resolveCoverageOrder reads the readout order, which defaults to coverage.
// Ordering by anchor overlap needs an anchor to overlap with.
func resolveCoverageOrder(order document.Optional[string], anchored bool, errs *document.Errors) coverageOrder {
	raw, set := order.Get()
	if !set {
		return coverageOrderCoverage
	}
	switch value := coverageOrder(raw); value {
	case coverageOrderCoverage:
		return value
	case coverageOrderAnchorOverlap:
		if !anchored {
			*errs = append(*errs, fieldError(coverageOrderPath, raw, "%s needs an anchor", value))
		}
		return value
	default:
		*errs = append(*errs, fieldError(coverageOrderPath, raw, "must be %s or %s, got %q", coverageOrderCoverage, coverageOrderAnchorOverlap, raw))
		return coverageOrderCoverage
	}
}

// resolveCoverageScenarios reads which targets to cover, by default only the
// nominal one.
func resolveCoverageScenarios(scenarios document.Optional[string], errs *document.Errors) coverageScenarios {
	raw, set := scenarios.Get()
	if !set {
		return coverageScenariosNominal
	}
	switch value := coverageScenarios(raw); value {
	case coverageScenariosNominal, coverageScenariosUncertainty:
		return value
	default:
		*errs = append(*errs, fieldError(coverageScenariosPath, raw, "must be %s or %s, got %q", coverageScenariosNominal, coverageScenariosUncertainty, raw))
		return coverageScenariosNominal
	}
}

// coverageTargets lists the targets to cover, nominal first. The uncertainty
// shifts model how far off the measured position may be, so their size is the
// default fit's recorded uncertainty whatever target the query gives.
func coverageTargets(scenarios coverageScenarios, nominal assembly.FitTarget) ([]assembly.FitTarget, error) {
	if scenarios == coverageScenariosNominal {
		return []assembly.FitTarget{nominal}, nil
	}
	targets, err := compare.TargetBoxScenarios(nominal, compare.TargetUncertainty(catalog.DefaultFitUncertainty()))
	if err != nil {
		return nil, fmt.Errorf("target uncertainty scenarios: %w", err)
	}
	return targets, nil
}

// ResolveResult reports the kept rows of the comparison and any anchor
// reference. The coverage order keeps the core's order, frontier builds first;
// the anchor overlap order sorts by most shared fits first with uniform caps.
// An uncertainty query adds each build's fit range and frontier standing, and
// the anchor's fit range alone, since an excluded anchor competes with no build.
func (c ResolvedCoverage) ResolveResult(result compare.CoverageResult) CoverageResult {
	rows := slices.Concat(result.Shortlist, result.Dominated)
	if c.order == coverageOrderAnchorOverlap {
		rows = c.orderByAnchorOverlap(result.RowsByCoverage())
	}

	target := c.Request.Scenarios[0]
	targetBRP, _ := target.BRP() // coverage scenarios always carry a BRP target
	polar := bounds.NewBRPPolar(targetBRP)
	brp := CoverageTarget{BRPHeightMm: polar.HeightMm, BRPAngleDeg: polar.ChartAngle()}
	// The bike query takes the starting query's stem and spacers: coverage
	// fixes no cockpit, and /bike ranks cockpit builds whatever they are.
	start := StartBike().Build
	bikeQuery := Bike{
		Build: BikeSetup{SpacersMm: start.SpacersMm, Stem: start.Stem, Seatpost: c.Post.ID},
		Target: BikeTarget{
			BRP:   document.Some(c.Query.Target.BRP),
			Grip:  document.Some(c.Query.Target.Grip),
			Hands: document.Some(HandsCoupled),
		},
		Settings: BikeSettings{SaddleTopPitchDeg: c.Query.Settings.SaddleTopPitchDeg, GripOval: c.Query.Settings.GripOval, ForkOptions: ForkOptionsSelected},
	}

	build := func(row compare.CoverageRow) CoverageBuild {
		q := bikeQuery
		q.Frame, q.Size, q.Build.Fork = row.FrameID, row.Size, row.ForkID
		q.Settings.SagPct = map[string]float64{}
		if !row.Rigid {
			q.Settings.SagPct[row.ForkID] = row.SagPct
		}
		var fitRange *CoverageFitRange
		if c.scenarios == coverageScenariosUncertainty {
			fitRange = coverageFitRange(row.ScenarioPassed)
		}
		return CoverageBuild{
			AssumedInputs:    catalog.LowerCupAssumptions(row.LowerCup),
			CoverageFitRange: fitRange,
			FrameID:          row.FrameID,
			Size:             row.Size,
			ForkID:           row.ForkID,
			Fork: CoverageFork{
				TravelMm: row.Travel.Mm(),
				SagPct:   row.SagPct,
				Rigid:    row.Rigid,
				A2cMm:    row.A2cMm,
				OffsetMm: row.OffsetMm,
			},
			Handling: CoverageHandling{
				TrailMm:      row.TrailMm,
				BbDropMm:     row.BbDropMm,
				RearCenterMm: row.RearCenterMm,
				WheelbaseMm:  row.WheelbaseMm,
			},
			BRPReach:  coverageBRPReach(row.BRPReach),
			Landmarks: coverageLandmarks(row.BRPReach.InRange, row.Landmarks),
			FitCount:  row.ScenarioPassed[0],
			BikeQuery: document.Flatten(q).Encode(),
		}
	}

	var anchor *CoverageBuild
	if result.Anchor != nil {
		b := build(*result.Anchor)
		anchor = &b
	}

	builds := make([]CoverageBuild, 0, len(rows))
	for _, row := range rows {
		b := build(row)
		if c.scenarios == coverageScenariosUncertainty {
			b.Frontier = coverageFrontier(row.DominatedBy)
		}
		if anchor != nil {
			b.Overlap = (*CoverageOverlap)(row.AnchorOverlap)
			b.HandlingVsAnchor = &CoverageHandling{
				TrailMm:      b.Handling.TrailMm - anchor.Handling.TrailMm,
				BbDropMm:     b.Handling.BbDropMm - anchor.Handling.BbDropMm,
				RearCenterMm: b.Handling.RearCenterMm - anchor.Handling.RearCenterMm,
				WheelbaseMm:  b.Handling.WheelbaseMm - anchor.Handling.WheelbaseMm,
			}
		}
		builds = append(builds, b)
	}
	var assumedInputs []datafile.Assumption
	if result.RowCount != 0 || anchor != nil {
		for _, stem := range c.Request.Cockpit.Stems {
			if known, ok := catalog.StemByID(stem.ID); ok && known.Part == stem.Part {
				assumedInputs = append(assumedInputs, catalog.StemAssumptions(stem.ID)...)
			}
		}
		assumedInputs = append(assumedInputs, catalog.BuildAssumptions(c.Post.ID)...)
		assumedInputs = append(assumedInputs, catalog.SaddlePitchAssumptions()...)
	}
	return CoverageResult{AssumedInputs: assumedInputs, Target: brp, FitTotal: result.FitTotal, RowCount: result.RowCount, Anchor: anchor, Builds: builds}
}

// orderByAnchorOverlap sorts rows by the fits each build shares with the
// anchor, most first, and applies the readout caps uniformly in that order.
// An anchor stands for a position the rider rides or might settle on, so a
// build that keeps more of its fits is the safer replacement, whatever its
// total. Every build's shared and anchor-only fits add up to the anchor's fit
// count, so this is also fewest anchor-only fits first. The rows arrive most
// fits first, and the stable sort keeps that order among builds that share
// equally many.
func (c ResolvedCoverage) orderByAnchorOverlap(rows []compare.CoverageRow) []compare.CoverageRow {
	slices.SortStableFunc(rows, func(left, right compare.CoverageRow) int {
		return cmp.Compare(right.AnchorOverlap.Shared, left.AnchorOverlap.Shared)
	})
	kept := rows[:0]
	perFrame := make(map[string]int)
	for _, row := range rows {
		if c.top > 0 && len(kept) >= c.top {
			break
		}
		if c.topPerFrame > 0 && perFrame[row.FrameID] >= c.topPerFrame {
			continue
		}
		kept = append(kept, row)
		perFrame[row.FrameID]++
	}
	return kept
}

// targetHasBRP reports whether target carries a BRP target, which is how a
// resolved coverage target shows it was entered without errors.
func targetHasBRP(target assembly.FitTarget) bool {
	_, ok := target.BRP()
	return ok
}
