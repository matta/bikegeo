// The multi-frame comparison (/compare) query, its resolution into a compare
// request, catalog-to-compare frame adaptation, and row-to-workbench URLs.

package query

import (
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// InputError identifies a rejected parameter of a bike or coverage query.
// Field is the URL query key (for example "post", "frame", "brp_x", or an
// unrecognized key name).
type InputError struct {
	Field string
	Err   error
}

func (e *InputError) Error() string { return e.Err.Error() }
func (e *InputError) Unwrap() error { return e.Err }

// Compare is a /compare query: it ranks every size and compatible fork of
// every catalog frame against one fit target with one seatpost.
type Compare struct {
	Build    ComparisonBuild  `json:"build"`
	Target   ComparisonTarget `json:"target"`
	Settings Settings         `json:"settings"`
	// Limit caps the ranked rows. RowsPerFrame defaults to 1 and Rows to 0,
	// which keeps every row.
	Limit Limit `json:"limit"`
}

// ResolvedCompare holds a compare query resolved against the catalog and the
// ready-to-run compare.Request.
type ResolvedCompare struct {
	Query      Compare
	Post       catalog.Seatpost
	Bar        catalog.Handlebar
	BrpTarget  pose.Point
	GripTarget pose.Point
	Request    compare.Request
}

// CompareResult is a catalog-resolved comparison readout for CLI JSON output.
type CompareResult struct {
	PostID    string       `json:"post_id"`
	RowCount  int          `json:"row_count"`
	Evaluated int          `json:"evaluated"`
	Rows      []CompareRow `json:"rows"`
}

// comparisonKeys are accepted by coverage once each. It also accepts the
// repeatable sag key.
var comparisonKeys = slices.Concat([]string{
	"top_per_frame", "top",
	"post",
	"brp_x", "brp_y", "brp",
	"grip_x", "grip_y", "grip",
}, gripOvalKeys)

// CompareEntry returns the compare query web entry links open.
func CompareEntry() Compare {
	brp, grip := catalog.DefaultBrpTarget(), catalog.DefaultGripTarget()
	return Compare{
		Build: ComparisonBuild{Seatpost: catalog.DefaultSeatpostID},
		Target: ComparisonTarget{
			BRP:  TargetPoint{XMm: brp.X(), YMm: brp.Y()},
			Grip: TargetPoint{XMm: grip.X(), YMm: grip.Y()},
		},
		Settings: entrySettings(SuspensionForks()),
	}
}

// CompareEntryURL is the /compare URL web entry links open.
func CompareEntryURL() string { return "/compare?" + document.Flatten(CompareEntry()).Encode() }

// ResolveCompare decodes a compare query document and resolves it. Every
// rejected field is reported, by its dotted path, in one document.Errors.
func ResolveCompare(tree map[string]any) (ResolvedCompare, error) {
	var c Compare
	if err := document.Decode(tree, &c); err != nil {
		return ResolvedCompare{}, err
	}
	return c.Resolve()
}

// Resolve resolves c against the catalog into a ready-to-run
// compare.Request. Every rejected field is reported, by its dotted path, in
// one document.Errors.
func (c Compare) Resolve() (ResolvedCompare, error) {
	if err := catalog.Check(); err != nil {
		return ResolvedCompare{}, err
	}
	var errs document.Errors
	post := c.Build.resolve(&errs)
	oval, err := c.Settings.GripOval.resolve(&errs)
	if err != nil {
		return ResolvedCompare{}, err
	}
	sags := resolveSagPct(c.Settings.SagPct, SuspensionForks(), &errs)
	topPerFrame, top := c.Limit.resolve(1, 0, &errs)
	if err := errs.Err(); err != nil {
		return ResolvedCompare{}, err
	}

	brp, grip := c.Target.points()
	request, bar := defaultCompareHardware(post)
	request.ForkSagPct = sags
	request.GripOval = oval
	request.Frames = CatalogFrames()
	request.Target = assembly.FitTarget{BRP: &brp, HandGrip: &grip}
	request.TopPerFrame = topPerFrame
	request.Top = top
	return ResolvedCompare{
		Query:      c,
		Post:       post,
		Bar:        bar,
		BrpTarget:  brp,
		GripTarget: grip,
		Request:    request,
	}, nil
}

// CatalogFrames adapts catalog.Frames() into compare frames in ascending
// frame ID order with declared size and fork order. Sliding-dropout frames are
// installed at MaxChainstayMm.
func CatalogFrames() []compare.Frame {
	frames := catalog.Frames()
	out := make([]compare.Frame, len(frames))
	for i, f := range frames {
		sizes := make([]compare.Size, len(f.Sizes))
		for j, sz := range f.Sizes {
			fr, err := f.InstalledFrame(sz)
			if err != nil {
				panic(fmt.Sprintf("catalog frame %q size %q is invalid: %v", f.ID, sz.Name, err))
			}
			sizes[j] = compare.Size{Name: sz.Name, Frame: fr}
		}
		opts := f.ForkOptions()
		forks := make([]compare.Fork, len(opts))
		for j, opt := range opts {
			forks[j] = compare.Fork{
				ID:       opt.ID(),
				Travel:   opt.Fork.Travel,
				LowerCup: opt.LowerCup,
				Build: func(sagPct float64) (parts.PhysicalFork, error) {
					return opt.PhysicalFork(sagPct)
				},
			}
		}
		out[i] = compare.Frame{ID: f.ID, Sizes: sizes, Forks: forks}
	}
	return out
}

// defaultCompareHardware fills the hardware fields shared by ranking and coverage.
func defaultCompareHardware(post catalog.Seatpost) (compare.Request, catalog.Handlebar) {
	bar := catalog.DefaultHandlebar()
	saddle := catalog.DefaultSaddle().Part
	return compare.Request{
		Wheels:           assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm()},
		Seatpost:         post.Part,
		Saddle:           saddle,
		DynamicRailPitch: saddle.LevelRailPitchDeg(),
		UpperStackMm:     catalog.UpperHeadsetStackMm(),
		MaxSpacersMm:     parts.DefaultMaxSpacersMm,

		Stems:        catalog.StemOptions(),
		SpacerStepMm: catalog.SpacerStepMm,
		Handlebar:    bar.Part,
	}, bar
}

func parseSeatpost(q url.Values) (catalog.Seatpost, error) {
	postID := strings.TrimSpace(q.Get("post"))
	if postID == "" {
		postID = catalog.DefaultSeatpostID
	}
	post, ok := catalog.SeatpostByID(postID)
	if !ok {
		return catalog.Seatpost{}, &InputError{Field: "post", Err: fmt.Errorf("unknown seatpost %q", postID)}
	}
	return post, nil
}

func parseComparisonTarget(q url.Values, command string) (assembly.FitTarget, error) {
	brp, err := parseTarget(q, "brp", "brp_x", "brp_y", "BRP target", catalog.DefaultBrpTarget())
	if err != nil {
		return assembly.FitTarget{}, err
	}
	if brp == nil {
		return assembly.FitTarget{}, &InputError{Field: "brp", Err: fmt.Errorf("%s requires a BRP target", command)}
	}
	grip, err := parseTarget(q, "grip", "grip_x", "grip_y", "HandGrip target", catalog.DefaultGripTarget())
	if err != nil {
		return assembly.FitTarget{}, err
	}
	if grip == nil {
		return assembly.FitTarget{}, &InputError{Field: "grip", Err: fmt.Errorf("%s requires a HandGrip target", command)}
	}
	return assembly.FitTarget{BRP: brp, HandGrip: grip}, nil
}

// BikeForRow constructs the exact single-bike workbench state represented by a
// ranked compare row.
func (c ResolvedCompare) BikeForRow(row compare.Row) (Bike, error) {
	frame, ok := catalog.FrameByID(row.FrameID)
	if !ok {
		return Bike{}, fmt.Errorf("unknown frame %q", row.FrameID)
	}
	size, ok := frame.Size(row.Size)
	if !ok {
		return Bike{}, fmt.Errorf("frame %q has no size %q", row.FrameID, row.Size)
	}
	opt, ok := findForkOption(frame, row.ForkID)
	if !ok {
		return Bike{}, fmt.Errorf("frame %q has no fork %q", row.FrameID, row.ForkID)
	}
	brp := c.BrpTarget
	grip := c.GripTarget
	bike := Bike{
		Frame:          frame,
		Size:           size,
		ForkID:         row.ForkID,
		ForkOption:     opt,
		Bar:            c.Bar,
		Post:           c.Post,
		View:           ViewBike,
		BrpTarget:      &brp,
		GripTarget:     &grip,
		GripOval:       c.Request.GripOval,
		ForkSagPct:     c.Request.ForkSagPct,
		AllForkOptions: false,
	}
	placed, err := bike.WithRankedPlacement(row.Build)
	if err != nil {
		return Bike{}, err
	}
	placed.typicalCup = row.LowerCup == opt.LowerCup
	return placed, nil
}

// RowBikeURL returns the lossless /bike inspect URL for a ranked compare row,
// carrying explicit fork_options=selected.
func (c ResolvedCompare) RowBikeURL(row compare.Row) (string, error) {
	b, err := c.BikeForRow(row)
	if err != nil {
		return "", err
	}
	v := b.queryValues()
	v.Set("fork_options", ForkOptionsSelected)
	return "/bike?" + v.Encode(), nil
}

// ResolveResult builds the CLI JSON comparison result.
func (c ResolvedCompare) ResolveResult(ranking compare.Ranking) (CompareResult, error) {
	rows := make([]CompareRow, len(ranking.Rows))
	for i, row := range ranking.Rows {
		rows[i] = CompareRow{Row: row, AssumedInputs: c.RowAssumptions(row)}
	}
	return CompareResult{
		PostID:    c.Post.ID,
		Rows:      rows,
		RowCount:  ranking.RowCount,
		Evaluated: ranking.Evaluated,
	}, nil
}

// checkKnownKeys rejects any query key not in known. The first unknown key in
// ascending order is reported so the error is deterministic.
func checkKnownKeys(q url.Values, known []string) error {
	var unknown []string
	for key := range q {
		if !slices.Contains(known, key) {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	slices.Sort(unknown)
	key := unknown[0]
	return &InputError{Field: key, Err: fmt.Errorf("unknown query parameter %q", key)}
}

// checkSingleValueKeys rejects a repeated single-value key.
func checkSingleValueKeys(q url.Values, single []string) error {
	for _, key := range single {
		if len(q[key]) > 1 {
			return &InputError{Field: key, Err: fmt.Errorf("parameter %q may only be specified once", key)}
		}
	}
	return nil
}

// parseNonNegInt reads a non-negative integer; blank selects defaultVal.
func parseNonNegInt(q url.Values, key string, defaultVal int) (int, error) {
	raw := strings.TrimSpace(q.Get(key))
	if raw == "" {
		return defaultVal, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, &InputError{Field: key, Err: fmt.Errorf("%s must be a non-negative integer, got %q", key, raw)}
	}
	return n, nil
}

// parseTarget reads a fit target from its x/y keys and its "off" flag. A
// complete coordinate pair wins over "off"; a cleared target ("off", or both
// keys present and blank) returns nil; neither key nor flag selects defaultPt.
func parseTarget(q url.Values, flagKey, xKey, yKey, label string, defaultPt pose.Point) (*pose.Point, error) {
	flagRaw := strings.TrimSpace(q.Get(flagKey))
	if flagRaw != "" && flagRaw != "off" {
		return nil, &InputError{Field: flagKey, Err: fmt.Errorf("unknown %s flag %q; only \"off\" is supported", label, flagRaw)}
	}
	hasXKey, hasYKey := q.Has(xKey), q.Has(yKey)
	xRaw, yRaw := strings.TrimSpace(q.Get(xKey)), strings.TrimSpace(q.Get(yKey))
	incomplete := func(field string) error {
		return &InputError{Field: field, Err: fmt.Errorf("%s requires both %s and %s", label, xKey, yKey)}
	}

	switch {
	case xRaw != "" && yRaw != "":
		x, ok := parseFiniteFloat(xRaw)
		if !ok {
			return nil, &InputError{Field: xKey, Err: fmt.Errorf("%s %s must be a finite number, got %q", label, xKey, xRaw)}
		}
		y, ok := parseFiniteFloat(yRaw)
		if !ok {
			return nil, &InputError{Field: yKey, Err: fmt.Errorf("%s %s must be a finite number, got %q", label, yKey, yRaw)}
		}
		pt := bounds.UnsafeDynamicPoint(x, y)
		return &pt, nil
	case xRaw == "" && yRaw != "":
		return nil, incomplete(xKey)
	case xRaw != "" && yRaw == "":
		return nil, incomplete(yKey)
	}

	switch {
	case flagRaw == "off" || (hasXKey && hasYKey):
		return nil, nil
	case hasXKey:
		return nil, incomplete(yKey)
	case hasYKey:
		return nil, incomplete(xKey)
	}
	pt := defaultPt
	return &pt, nil
}

// parseFiniteFloat parses raw as a finite float64.
func parseFiniteFloat(raw string) (float64, bool) {
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}
