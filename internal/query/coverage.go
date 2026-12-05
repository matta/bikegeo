// Coverage query parsing builds a nominal fit coverage request with the same
// hardware as the frame ranking and makes each build inspectable in bikegeo bike.

package query

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
)

// Coverage holds the selected seatpost and the ready-to-run coverage request.
type Coverage struct {
	Post    catalog.Seatpost
	Request compare.CoverageRequest

	topPerFrame, top int // readout caps when an anchor is selected
}

var coverageAnchorKeys = []string{"anchor_frame", "anchor_size", "anchor_fork"}
var coverageSingleValueKeys = slices.Concat(comparisonKeys, coverageAnchorKeys)
var coverageKeys = slices.Concat(coverageSingleValueKeys, []string{"fork"})

// CoverageBuild is the nominal coverage of one frame, size, and fork.
type CoverageBuild struct {
	FrameID   string           `json:"frame_id"`
	Size      string           `json:"size"`
	ForkID    string           `json:"fork_id"`
	SagPct    float64          `json:"sag_pct"`
	Rigid     bool             `json:"rigid"`
	FitCount  int              `json:"fit_count"`
	BikeQuery string           `json:"bike_query"`
	Overlap   *CoverageOverlap `json:"overlap,omitempty"`
}

// CoverageOverlap describes how a build's nominal fits overlap with the anchor's.
type CoverageOverlap struct {
	AnchorOnly int `json:"anchor_only"`
	BuildOnly  int `json:"build_only"`
	Shared     int `json:"shared"`
}

// CoverageResult is the CLI JSON readout for a nominal coverage request.
type CoverageResult struct {
	FitTotal int             `json:"fit_total"`        // fits sampled per build
	RowCount int             `json:"row_count"`        // builds selected by the filter, before applying caps
	Anchor   *CoverageBuild  `json:"anchor,omitempty"` // full anchor build when anchored, regardless of filter or caps (omits overlap)
	Builds   []CoverageBuild `json:"builds"`           // kept builds, in readout order
}

// ParseCoverage parses a coverage query at the nominal target, using the
// reference grid and keeping all builds by default. Each coverage key has one
// role:
//   - filter (fork): removes builds before fitting; different filter keys
//     combine with AND, and repeated values of one filter key combine with OR
//   - reference (anchor_frame, anchor_size, anchor_fork): names the overlap
//     reference reported in anchor and builds[].overlap without adding or
//     removing builds
//   - setting (post, targets): changes how every build is fitted
//   - limit (top, top_per_frame): caps the ordered list
//
// It reports rejected query keys as *InputError.
func ParseCoverage(q url.Values) (Coverage, error) {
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
	frames := CatalogFrames()
	anchor, err := parseCoverageAnchor(q, frames)
	if err != nil {
		return Coverage{}, err
	}

	neighborhood, err := compare.NewFitNeighborhood(compare.DefaultNeighborhoodSpec(0.1, 1))
	if err != nil {
		return Coverage{}, fmt.Errorf("reference fit neighborhood: %w", err)
	}
	hardware, _ := defaultCompareHardware(post)
	stems := make([]compare.StemSpec, len(hardware.Stems))
	for i, stem := range hardware.Stems {
		stems[i] = compare.StemSpec{LengthMm: stem.LengthMm, AngleDeg: stem.AngleDeg}
	}
	parsed := Coverage{
		Post: post,
		Request: compare.CoverageRequest{
			Frames:       frames,
			ForkFilter:   forkFilter,
			Wheels:       hardware.Wheels,
			UpperStackMm: hardware.UpperStackMm,
			MaxSpacersMm: hardware.MaxSpacersMm,
			Cockpit: compare.CockpitSetup{
				Seatpost:          hardware.Seatpost,
				Saddle:            hardware.Saddle,
				DynamicRailPitch:  hardware.DynamicRailPitch,
				StemClampHeightMm: hardware.StemClampHeightMm,
				Stems:             stems,
				SpacerStepMm:      hardware.SpacerStepMm,
				Handlebar:         hardware.Handlebar,
			},
			Neighborhood: neighborhood,
			Scenarios:    []assembly.FitTarget{target},
			Anchor:       anchor,
			TopPerFrame:  topPerFrame,
			Top:          top,
		},
	}
	if anchor != nil {
		// The core prunes in dominance order. Keep all candidates until the
		// readout has sorted by the fits each build preserves from the anchor.
		parsed.topPerFrame, parsed.top = topPerFrame, top
		parsed.Request.TopPerFrame, parsed.Request.Top = 0, 0
	}
	return parsed, nil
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

// ResolveResult reports the kept rows of the nominal comparison and any
// anchor reference. Unanchored builds keep the core's most-fits-first order;
// anchored builds sort by fewest anchor-only fits first with uniform caps.
func (c Coverage) ResolveResult(result compare.CoverageResult) CoverageResult {
	rows := slices.Concat(result.Shortlist, result.Dominated)
	if c.Request.Anchor != nil {
		rows = c.orderWithAnchor(rows)
	}

	target := c.Request.Scenarios[0]
	values := url.Values{}
	values.Set("post", c.Post.ID)
	values.Set("brp_x", FormatFloat(target.BRP.X()))
	values.Set("brp_y", FormatFloat(target.BRP.Y()))
	values.Set("grip_x", FormatFloat(target.HandGrip.X()))
	values.Set("grip_y", FormatFloat(target.HandGrip.Y()))
	values.Set("fork_options", ForkOptionsSelected)

	build := func(row compare.CoverageRow, overlap *CoverageOverlap) CoverageBuild {
		values.Set("frame", row.FrameID)
		values.Set("size", row.Size)
		values.Set("fork", row.ForkID)
		return CoverageBuild{
			FrameID:   row.FrameID,
			Size:      row.Size,
			ForkID:    row.ForkID,
			SagPct:    row.SagPct,
			Rigid:     row.Rigid,
			FitCount:  row.ScenarioPassed[0],
			BikeQuery: values.Encode(),
			Overlap:   overlap,
		}
	}

	var anchor *CoverageBuild
	if result.Anchor != nil {
		b := build(*result.Anchor, nil)
		anchor = &b
	}

	builds := make([]CoverageBuild, 0, len(rows))
	for _, row := range rows {
		builds = append(builds, build(row, (*CoverageOverlap)(row.AnchorOverlap)))
	}
	return CoverageResult{FitTotal: result.FitTotal, RowCount: result.RowCount, Anchor: anchor, Builds: builds}
}

// orderWithAnchor sorts rows by the anchor's fits each build misses, fewest
// first, and applies the readout caps uniformly in that order. An anchor
// stands for a position the rider rides or might settle on, so a build that
// loses fewer of its fits is the safer replacement, whatever its total. The
// stable sort keeps the core's most-fits-first order among builds that miss
// equally many.
func (c Coverage) orderWithAnchor(rows []compare.CoverageRow) []compare.CoverageRow {
	slices.SortStableFunc(rows, func(left, right compare.CoverageRow) int {
		return cmp.Compare(left.AnchorOverlap.AnchorOnly, right.AnchorOverlap.AnchorOnly)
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
