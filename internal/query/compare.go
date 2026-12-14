// The multi-frame comparison (/compare) query, its resolution into a compare
// request, catalog-to-compare frame adaptation, and row-to-workbench URLs.

package query

import (
	"fmt"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// Compare is a /compare query: it ranks every size and compatible fork of
// every catalog frame against one fit target with one seatpost.
type Compare struct {
	// Build holds the part choices every ranked frame shares.
	Build ComparisonBuild `json:"build"`
	// Target holds the BRP and HandGrip targets every build is fitted to.
	Target ComparisonTarget `json:"target"`
	// Settings change how every build is fitted. The sag of every
	// suspension fork in the catalog is required.
	Settings Settings `json:"settings"`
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

// CompareEntryURL is the /compare URL web entry links open: the starting
// compare query.
func CompareEntryURL() string { return "/compare?" + document.Flatten(StartCompare()).Encode() }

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
	pitchOK := resolveSaddleTopPitch(c.Settings.SaddleTopPitchDeg, &errs)
	headingOK := resolveHandlebarHeading(c.Settings.HandlebarHeadingDeg, &errs)
	sags := resolveSagPct(c.Settings.SagPct, SuspensionForks(), &errs)
	topPerFrame, top := c.Limit.resolve(1, 0, &errs)
	brp, grip := c.Target.points()
	target := resolveFitTarget(&brp, &grip, &c.Target.Hands, &errs)
	if err := errs.Err(); err != nil {
		return ResolvedCompare{}, err
	}

	request, bar := defaultCompareHardware(post)
	request.ForkSagPct = sags
	request.GripOval = oval
	if pitchOK {
		request.DynamicRailPitch = railPitchFor(request.Saddle, c.Settings.SaddleTopPitchDeg)
	}
	if headingOK {
		request.HandlebarHeadingDeg = c.Settings.HandlebarHeadingDeg
	}
	request.Frames = CatalogFrames()
	request.Target = target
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

// BikeForRow returns the /bike query that inspects a ranked compare row: the
// row's frame, size, fork, and cockpit, with the comparison's seatpost,
// targets, and settings.
func (c ResolvedCompare) BikeForRow(row compare.Row) (Bike, error) {
	frame, ok := catalog.FrameByID(row.FrameID)
	if !ok {
		return Bike{}, fmt.Errorf("unknown frame %q", row.FrameID)
	}
	if _, ok := frame.Size(row.Size); !ok {
		return Bike{}, fmt.Errorf("frame %q has no size %q", row.FrameID, row.Size)
	}
	opt, ok := findForkOption(frame, row.ForkID)
	if !ok {
		return Bike{}, fmt.Errorf("frame %q has no fork %q", row.FrameID, row.ForkID)
	}
	sags := map[string]float64{}
	if opt.Fork.Travel.IsSuspension() {
		sags[row.ForkID] = c.Request.ForkSagPct[row.ForkID]
	}
	q := Bike{
		Frame: row.FrameID,
		Size:  row.Size,
		Build: BikeSetup{
			Fork:     row.ForkID,
			Stem:     row.Build.StemID(),
			Seatpost: c.Post.ID,
		},
		Target: BikeTarget{BRP: document.Some(c.Query.Target.BRP), Grip: document.Some(c.Query.Target.Grip), Hands: document.Some(c.Query.Target.Hands)},
		Settings: BikeSettings{
			SaddleTopPitchDeg:   c.Query.Settings.SaddleTopPitchDeg,
			HandlebarHeadingDeg: c.Query.Settings.HandlebarHeadingDeg,
			GripOval:            c.Query.Settings.GripOval,
			SagPct:              sags,
			ForkOptions:         ForkOptionsSelected,
		},
	}
	return withSettings(q, row.Build.Placement().Settings)
}

// RowBikeURL returns the /bike URL that inspects a ranked compare row.
func (c ResolvedCompare) RowBikeURL(row compare.Row) (string, error) {
	b, err := c.BikeForRow(row)
	if err != nil {
		return "", err
	}
	return "/bike?" + document.Flatten(b).Encode(), nil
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
