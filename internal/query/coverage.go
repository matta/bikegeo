// Coverage query parsing builds a fit coverage request with the same hardware
// as the frame ranking and makes each build inspectable in bikegeo bike.

package query

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/pose"
)

// Coverage holds the selected seatpost and the ready-to-run coverage request.
type Coverage struct {
	Post    catalog.Seatpost
	Request compare.CoverageRequest

	order            coverageOrder
	scenarios        coverageScenarios
	defaultBRP       bool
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

var coverageAnchorKeys = []string{"anchor_frame", "anchor_size", "anchor_fork"}
var coverageSingleValueKeys = slices.Concat(comparisonKeys, coverageAnchorKeys, []string{"order", "scenarios"})
var coverageKeys = slices.Concat(coverageSingleValueKeys, []string{"fork", SagKey, coverageLandmarkKey})

const coverageLandmarkKey = "mark_brp_angle_delta"

// CoverageBuild is the coverage of one frame, size, and fork. Its figures hold
// at the nominal target, except those only an uncertainty query reports: the
// embedded fit range and Frontier span every covered target.
type CoverageBuild struct {
	AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
	FrameID       string                `json:"frame_id"`
	Size          string                `json:"size"`
	ForkID        string                `json:"fork_id"`
	Fork          CoverageFork          `json:"fork"`
	Handling      CoverageHandling      `json:"handling"`
	BRPReach      BRPReach              `json:"brp_reach"`
	Landmarks     []LandmarkReach       `json:"landmarks"`
	FitCount      int                   `json:"fit_count"`
	*CoverageFitRange
	Frontier         Frontier          `json:"frontier,omitempty"`
	BikeQuery        string            `json:"bike_query"`
	Overlap          *CoverageOverlap  `json:"overlap,omitempty"`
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
	TrailMm      float64 `json:"trail_mm"`
	BbDropMm     float64 `json:"bb_drop_mm"`
	RearCenterMm float64 `json:"rear_center_mm"`
	WheelbaseMm  float64 `json:"wheelbase_mm"`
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
	Target        CoverageTarget        `json:"target"`
	FitTotal      int                   `json:"fit_total"`        // fits sampled per build
	RowCount      int                   `json:"row_count"`        // builds selected by the filter, before applying caps
	Anchor        *CoverageBuild        `json:"anchor,omitempty"` // full anchor build when anchored
	Builds        []CoverageBuild       `json:"builds"`           // kept builds, in readout order
}

// CoverageTarget gives the nominal BRP height from BB and its angle from +X.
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

// ParseCoverage parses a coverage query around its target, using the
// reference grid and keeping all builds by default. Each coverage key has one
// role:
//   - filter (fork): removes builds before fitting; different filter keys
//     combine with AND, and repeated values of one filter key combine with OR
//   - setting (post, targets, grip oval, sag, scenarios): changes how every
//     build is fitted; sag names each suspension fork the filter keeps, plus the
//     anchor's, and no other; scenarios is nominal (default) or uncertainty, which also covers the
//     target shifted within the recorded measurement uncertainty
//   - reference (anchor_frame, anchor_size, anchor_fork): names the anchor
//     for overlap counts and handling differences without adding, removing
//     or reordering builds
//   - reference (mark_brp_angle_delta): adds per-build figures at each marked
//     saddle angle delta, in query order
//   - order (order): coverage (default) or anchor_overlap, which needs an anchor
//   - limit (top, top_per_frame): caps the ordered list
//
// It reports rejected query keys as *InputError.
func ParseCoverage(q url.Values) (Coverage, error) {
	if err := catalog.Check(); err != nil {
		return Coverage{}, err
	}
	if err := checkKnownKeys(q, coverageKeys); err != nil {
		return Coverage{}, err
	}
	if err := checkSingleValueKeys(q, coverageSingleValueKeys); err != nil {
		return Coverage{}, err
	}
	forkFilter, err := parseCoverageForkFilter(q["fork"])
	if err != nil {
		return Coverage{}, err
	}
	landmarks, err := parseCoverageLandmarks(q[coverageLandmarkKey])
	if err != nil {
		return Coverage{}, err
	}
	topPerFrame, err := parseNonNegInt(q, "top_per_frame", 0)
	if err != nil {
		return Coverage{}, err
	}
	top, err := parseNonNegInt(q, "top", 0)
	if err != nil {
		return Coverage{}, err
	}
	post, err := parseSeatpost(q)
	if err != nil {
		return Coverage{}, err
	}
	target, err := parseComparisonTarget(q, "coverage")
	if err != nil {
		return Coverage{}, err
	}
	oval, err := parseGripOval(q)
	if err != nil {
		return Coverage{}, err
	}
	scenarios, err := parseCoverageScenarios(q)
	if err != nil {
		return Coverage{}, err
	}
	targets, err := coverageTargets(scenarios, target)
	if err != nil {
		return Coverage{}, err
	}
	frames := CatalogFrames()
	anchor, err := parseCoverageAnchor(q, frames)
	if err != nil {
		return Coverage{}, err
	}
	order, err := parseCoverageOrder(q, anchor != nil)
	if err != nil {
		return Coverage{}, err
	}

	sags, err := parseForkSags(q[SagKey], coverageSagForks(frames, forkFilter, anchor))
	if err != nil {
		return Coverage{}, err
	}

	neighborhood, err := compare.NewFitNeighborhood(compare.DefaultNeighborhoodSpec(0.1, 1))
	if err != nil {
		return Coverage{}, fmt.Errorf("reference fit neighborhood: %w", err)
	}
	hardware, _ := defaultCompareHardware(post)
	parsed := Coverage{
		Post:       post,
		order:      order,
		scenarios:  scenarios,
		defaultBRP: hasDefaultBRP(q),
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
		parsed.topPerFrame, parsed.top = topPerFrame, top
		parsed.Request.TopPerFrame, parsed.Request.Top = 0, 0
	}
	return parsed, nil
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

func parseCoverageLandmarks(values []string) ([]pose.Deg, error) {
	deltas := make([]pose.Deg, 0, len(values))
	seen := make(map[pose.Deg]bool, len(values))
	for _, raw := range values {
		value, finite := parseFiniteFloat(strings.TrimSpace(raw))
		if !finite {
			return nil, &InputError{Field: coverageLandmarkKey, Err: fmt.Errorf("%s must be a finite angle delta in degrees, got %q", coverageLandmarkKey, raw)}
		}
		delta := pose.Deg(value)
		if seen[delta] {
			return nil, &InputError{Field: coverageLandmarkKey, Err: fmt.Errorf("%s repeats %v°", coverageLandmarkKey, delta)}
		}
		seen[delta] = true
		deltas = append(deltas, delta)
	}
	return deltas, nil
}

func parseCoverageAnchor(q url.Values, frames []compare.Frame) (*compare.RowKey, error) {
	if !slices.ContainsFunc(coverageAnchorKeys, q.Has) {
		return nil, nil
	}
	for _, key := range coverageAnchorKeys {
		if strings.TrimSpace(q.Get(key)) == "" {
			return nil, &InputError{Field: key, Err: fmt.Errorf("%s is required with an anchor; supply anchor_frame, anchor_size and anchor_fork together", key)}
		}
	}
	anchor := &compare.RowKey{
		FrameID: strings.TrimSpace(q.Get("anchor_frame")),
		Size:    strings.TrimSpace(q.Get("anchor_size")),
		ForkID:  strings.TrimSpace(q.Get("anchor_fork")),
	}
	frameIndex := slices.IndexFunc(frames, func(frame compare.Frame) bool { return frame.ID == anchor.FrameID })
	if frameIndex < 0 {
		return nil, &InputError{Field: "anchor_frame", Err: fmt.Errorf("anchor_frame %q is unknown", anchor.FrameID)}
	}
	frame := frames[frameIndex]
	if !slices.ContainsFunc(frame.Sizes, func(size compare.Size) bool { return size.Name == anchor.Size }) {
		return nil, &InputError{Field: "anchor_size", Err: fmt.Errorf("anchor_size %q is unavailable on frame %q", anchor.Size, frame.ID)}
	}
	if !slices.ContainsFunc(frame.Forks, func(fork compare.Fork) bool { return fork.ID == anchor.ForkID }) {
		return nil, &InputError{Field: "anchor_fork", Err: fmt.Errorf("anchor_fork %q is unavailable on frame %q; use the fork_id of a coverage build", anchor.ForkID, frame.ID)}
	}
	return anchor, nil
}

// parseCoverageOrder reads the readout order, which defaults to coverage.
// Ordering by anchor overlap needs an anchor to overlap with.
func parseCoverageOrder(q url.Values, anchored bool) (coverageOrder, error) {
	raw := strings.TrimSpace(q.Get("order"))
	switch order := coverageOrder(raw); order {
	case "", coverageOrderCoverage:
		return coverageOrderCoverage, nil
	case coverageOrderAnchorOverlap:
		if !anchored {
			return "", &InputError{Field: "order", Err: fmt.Errorf("order=%s needs an anchor; supply anchor_frame, anchor_size and anchor_fork", order)}
		}
		return order, nil
	default:
		return "", &InputError{Field: "order", Err: fmt.Errorf("order must be %s or %s, got %q", coverageOrderCoverage, coverageOrderAnchorOverlap, raw)}
	}
}

// parseCoverageScenarios reads which targets to cover, by default only the
// nominal one.
func parseCoverageScenarios(q url.Values) (coverageScenarios, error) {
	raw := strings.TrimSpace(q.Get("scenarios"))
	switch scenarios := coverageScenarios(raw); scenarios {
	case "", coverageScenariosNominal:
		return coverageScenariosNominal, nil
	case coverageScenariosUncertainty:
		return scenarios, nil
	default:
		return "", &InputError{Field: "scenarios", Err: fmt.Errorf("scenarios must be %s or %s, got %q", coverageScenariosNominal, coverageScenariosUncertainty, raw)}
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
func (c Coverage) ResolveResult(result compare.CoverageResult) CoverageResult {
	rows := slices.Concat(result.Shortlist, result.Dominated)
	if c.order == coverageOrderAnchorOverlap {
		rows = c.orderByAnchorOverlap(result.RowsByCoverage())
	}

	target := c.Request.Scenarios[0]
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	brp := CoverageTarget{BRPHeightMm: bb.DistanceTo(*target.BRP), BRPAngleDeg: bb.AngleTo(*target.BRP).Deg()}
	values := url.Values{}
	values.Set("post", c.Post.ID)
	if !c.defaultBRP {
		values.Set("brp_x", FormatFloat(target.BRP.X()))
		values.Set("brp_y", FormatFloat(target.BRP.Y()))
	}
	values.Set("grip_x", FormatFloat(target.HandGrip.X()))
	values.Set("grip_y", FormatFloat(target.HandGrip.Y()))
	SetGripOval(values, c.Request.Cockpit.GripOval)
	values.Set("fork_options", ForkOptionsSelected)

	build := func(row compare.CoverageRow) CoverageBuild {
		values.Set("frame", row.FrameID)
		values.Set("size", row.Size)
		values.Set("fork", row.ForkID)
		values.Del(SagKey)
		if !row.Rigid {
			values.Set(SagKey, SagValue(row.ForkID, row.SagPct))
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
			BikeQuery: values.Encode(),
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
		assumedInputs = appendBRPTargetAssumptions(assumedInputs, c.defaultBRP)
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
func (c Coverage) orderByAnchorOverlap(rows []compare.CoverageRow) []compare.CoverageRow {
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
