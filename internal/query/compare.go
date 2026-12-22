// The multi-frame comparison (/compare) query, its resolution into a compare
// request, catalog-to-compare frame adaptation, and row-to-workbench URLs.

package query

import (
	"fmt"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/clause"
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
	// Order sorts every setup, best first: each frame, size, and fork with
	// each stem and spacer stack. An entry is a column, smallest first, or a
	// column followed by "desc", largest first, such as
	// "stem.angle_deg desc". Each entry decides between setups that tie on all
	// those before it. The columns are listed below the fields.
	//
	// The outcome always sorts before any entry: reached, then
	// hands_out_of_range, rear_limit, and height_out_of_range. A setup with no
	// value in a column sorts after those with one, with or without "desc".
	//
	// Each frame, size, and fork is shown by its first setup in this order, so
	// the order also chooses the stem and spacers a row shows. Setups that tie
	// on the outcome and every entry come in no particular order, which can
	// change from run to run, so add an entry to choose between them. Unset,
	// the outcome alone sorts them, and each row's stem and spacers are an
	// arbitrary choice among those with the best outcome.
	Order []string `json:"order"`
	// Limit caps the ranked rows. Unset, rows_per_frame is 1, and rows is 0,
	// which keeps every row.
	Limit Limit `json:"limit"`
}

// compareOrderPath is how errors name Compare.Order, the key as a query spells
// it.
const compareOrderPath = "order"

// ResolvedCompare holds a compare query resolved against the catalog and the
// ready-to-run compare.Request.
type ResolvedCompare struct {
	Query      Compare
	Post       catalog.Seatpost
	Bar        catalog.Handlebar
	BrpTarget  pose.Point
	GripTarget pose.Point
	Request    compare.Request
	// Clauses are the query's resolved order, grouping, and row limits, to
	// pass to SelectCompareSetups with Request.
	Clauses clause.Query[compare.Setup]
}

// CompareResult is a catalog-resolved comparison readout for CLI JSON output.
type CompareResult struct {
	PostID string       `json:"post_id"`
	Rows   []CompareRow `json:"rows"`
}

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
	resolveSaddleTopPitch(c.Settings.SaddleTopPitchDeg, &errs)
	sags := resolveSagPct(c.Settings.SagPct, SuspensionForks(), &errs)
	order := resolveSetupOrder(compareOrderPath, c.Order, allQueryFiguresAvailable, &errs)
	perFrame, total := c.Limit.resolve(1, 0, &errs)
	brp, grip := c.Target.points()
	target := resolveFitTarget(&brp, &grip, &c.Target.Hands, &errs)
	if err := errs.Err(); err != nil {
		return ResolvedCompare{}, err
	}

	request, bar := defaultCompareHardware(post)
	request.ForkSagPct = sags
	request.GripOval = oval
	request.SaddleTopPitchDeg = c.Settings.SaddleTopPitchDeg
	request.Frames = CatalogFrames()
	request.Target = target
	return ResolvedCompare{
		Query:      c,
		Post:       post,
		Bar:        bar,
		BrpTarget:  brp,
		GripTarget: grip,
		Request:    request,
		Clauses:    compareSetupClauses(order, perFrame, total),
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
				EntryID:  opt.Fork.ID,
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
		Wheels:       assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm()},
		Seatpost:     post.Part,
		Saddle:       saddle,
		UpperStackMm: catalog.UpperHeadsetStackMm(),
		MaxSpacersMm: parts.DefaultMaxSpacersMm,

		Stems:        catalog.StemOptions(),
		SpacerStepMm: catalog.SpacerStepMm,
		Handlebar:    bar.Part,
	}, bar
}

// BikeForRow returns the /bike query that inspects one row of the comparison:
// the row's frame, size, fork, and cockpit, with the comparison's seatpost,
// targets, and settings.
func (c ResolvedCompare) BikeForRow(row PlacedSetup) (Bike, error) {
	setup := row.Setup
	frame, ok := catalog.FrameByID(setup.FrameID)
	if !ok {
		return Bike{}, fmt.Errorf("unknown frame %q", setup.FrameID)
	}
	if _, ok := frame.Size(setup.SizeName); !ok {
		return Bike{}, fmt.Errorf("frame %q has no size %q", setup.FrameID, setup.SizeName)
	}
	opt, ok := findForkOption(frame, setup.ForkID)
	if !ok {
		return Bike{}, fmt.Errorf("frame %q has no fork %q", setup.FrameID, setup.ForkID)
	}
	sags := map[string]float64{}
	if opt.Fork.Travel.IsSuspension() {
		sags[setup.ForkID] = setup.SagPercent
	}
	q := Bike{
		Frame: setup.FrameID,
		Size:  setup.SizeName,
		Build: BikeSetup{
			Fork:     setup.ForkID,
			Stem:     row.Build.StemID(),
			Seatpost: c.Post.ID,
		},
		Target: BikeTarget{BRP: document.Some(c.Query.Target.BRP), Grip: document.Some(c.Query.Target.Grip), Hands: document.Some(c.Query.Target.Hands)},
		Settings: BikeSettings{
			SaddleTopPitchDeg: c.Query.Settings.SaddleTopPitchDeg,
			GripOval:          c.Query.Settings.GripOval,
			SagPct:            sags,
		},
	}
	return withSettings(q, row.Build.Placement().Settings)
}

// ResolveResult builds the CLI JSON comparison result.
func (c ResolvedCompare) ResolveResult(placed []PlacedSetup) (CompareResult, error) {
	rows := make([]CompareRow, len(placed))
	for i, row := range placed {
		rows[i] = CompareRow{PlacedSetup: row, AssumedInputs: c.RowAssumptions(row)}
	}
	return CompareResult{
		PostID: c.Post.ID,
		Rows:   rows,
	}, nil
}
