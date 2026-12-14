// Multi-frame comparison (/compare) handler and template view construction.

package web

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

type selectOption struct {
	Value    string
	Label    string
	Selected bool
	Invalid  bool
}

type compareFormValues struct {
	PostOptions     []selectOption
	SagInputs       []sagInput
	BrpX            string
	BrpY            string
	GripX           string
	GripY           string
	GripOvalMinor   string
	GripOvalMajor   string
	GripOvalHeading string
	TopPerFrame     string
	Top             string
	PostInvalid     bool
	BrpXInvalid     bool
	BrpYInvalid     bool
	GripXInvalid    bool
	GripYInvalid    bool

	GripOvalMinorInvalid   bool
	GripOvalMajorInvalid   bool
	GripOvalHeadingInvalid bool
	TopPerFrameInvalid     bool
	TopInvalid             bool
	ExampleBrpX            string
	ExampleBrpY            string
	ExampleGripX           string
	ExampleGripY           string
}

type compareRowView struct {
	AssumedInputs        []datafile.Assumption
	Rank                 int
	InspectURL           string
	InspectAriaLabel     string
	FrameID              string
	FrameLabel           string
	Size                 string
	ForkID               string
	ForkLabel            string
	SlidingDropouts      bool
	Status               fit.Status
	StatusClass          string
	StatusLabel          string
	GripR                float64
	GripMissText         string
	GripFitText          string
	GripFitTitle         string
	BrpMissText          string
	BrpFitText           string
	BrpFitNote           string
	BrpFitTitle          string
	StemText             string
	SpacersText          string
	RailPositionText     string
	RailOffsetText       string
	RailTitle            string
	SaddleRailWarning    string
	PostInsertionText    string
	PostInsertionWarning string
	LeveledReachMm       float64
	LeveledStackMm       float64
	EttMm                float64
	LeveledHtaDeg        pose.Deg
	LeveledStaDeg        pose.Deg
	ChainstayMm          float64
	WheelbaseMm          float64
	RcWbRatioPct         float64
	LeveledBbDropMm      float64
	TrailMm              float64
}

type compareSummaryView struct {
	ShownCount       int
	RowCount         int
	Evaluated        int
	HandlebarSummary string
	BrpTargetText    string
	GripTargetText   string
}

type compareView struct {
	PageTitle              string
	HeaderBadge            string
	FrameCount             int // frames the page ranks
	HasResults             bool
	ErrorMessage           string
	Form                   compareFormValues
	Summary                compareSummaryView
	StatusLegend           []fitStatusLegendItem
	Rows                   []compareRowView
	SlidingDropoutsSummary string
	CompareURL             string // entry links for navigation and reset
	BikeURL                string
}

func cleanZero(v, halfStep float64) float64 {
	if math.Abs(v) < halfStep || (halfStep == 0.5 && v == -0.5) {
		return 0
	}
	return v
}

// formatPlacedOffset describes where a placed landmark sits relative to its
// target given miss = target - placed (+X forward, +Y up).
func formatPlacedOffset(missX, missY float64) string {
	dx := cleanZero(-missX, 0.05)
	dy := cleanZero(-missY, 0.05)
	if dx == 0 && dy == 0 {
		return "On target"
	}
	var parts []string
	if dx > 0 {
		parts = append(parts, fmt.Sprintf("%.1f mm fwd", dx))
	} else if dx < 0 {
		parts = append(parts, fmt.Sprintf("%.1f mm back", -dx))
	}
	if dy > 0 {
		parts = append(parts, fmt.Sprintf("%.1f mm high", dy))
	} else if dy < 0 {
		parts = append(parts, fmt.Sprintf("%.1f mm low", -dy))
	}
	return strings.Join(parts, ", ")
}

// formatBrpPlacedOffset formats the placed saddle BRP offset relative to its
// target. When rearLimited is true and a sub-0.05 mm miss would otherwise round
// to "On target", it reports "< 0.1 mm" along the non-zero miss direction(s) so
// a Rear limit row never claims to be on target.
func formatBrpPlacedOffset(missX, missY float64, rearLimited bool) string {
	text := formatPlacedOffset(missX, missY)
	if !rearLimited || text != "On target" {
		return text
	}
	const tol = 1e-9
	dx := -missX
	dy := -missY
	var parts []string
	if dx > tol {
		parts = append(parts, "< 0.1 mm fwd")
	} else if dx < -tol {
		parts = append(parts, "< 0.1 mm back")
	}
	if dy > tol {
		parts = append(parts, "< 0.1 mm high")
	} else if dy < -tol {
		parts = append(parts, "< 0.1 mm low")
	}
	if len(parts) == 0 {
		return "< 0.1 mm off target"
	}
	return strings.Join(parts, ", ")
}

// formatBrpMissVector formats target − placed BRP miss, preserving sub-0.05 mm
// precision when rearLimited is true and tenths would round both axes to zero.
func formatBrpMissVector(missX, missY float64, rearLimited bool) string {
	cx := cleanZero(missX, 0.05)
	cy := cleanZero(missY, 0.05)
	if rearLimited && cx == 0 && cy == 0 {
		if math.Abs(missX) >= 0.005 || math.Abs(missY) >= 0.005 {
			return fmt.Sprintf("(%+.2f, %+.2f) mm", cleanZero(missX, 0.005), cleanZero(missY, 0.005))
		}
		return fmt.Sprintf("(%+.2g, %+.2g) mm", missX, missY)
	}
	return fmt.Sprintf("(%+.1f, %+.1f) mm", cx, cy)
}

// brpFitNote returns a concise physical explanation when a hardware bound holds
// the saddle off its BRP target.
func brpFitNote(placement assembly.Placement, missX, missY float64, rearLimited bool) string {
	dx := cleanZero(-missX, 0.05)
	dy := cleanZero(-missY, 0.05)
	if !rearLimited && dx == 0 && dy == 0 {
		return ""
	}
	const tol = 1e-4
	railAtRear := placement.Bounds.SaddleRailOffset.AtMin(tol)
	railAtFront := placement.Bounds.SaddleRailOffset.AtMax(tol)
	postAtMaxExt := placement.Bounds.SeatpostInsertion.AtMin(tol)
	postAtBottom := placement.Bounds.SeatpostInsertion.AtMax(tol)

	var reasons []string
	if railAtRear {
		reasons = append(reasons, "rail maxed back")
	} else if railAtFront {
		reasons = append(reasons, "rail maxed fwd")
	}
	if postAtMaxExt {
		reasons = append(reasons, "post maxed out")
	} else if postAtBottom {
		reasons = append(reasons, "post bottomed out")
	}
	return strings.Join(reasons, ", ")
}

// formatRailPosition describes where the saddle sits along its rails relative
// to a centered ±5 mm band and the hardware travel limits.
func formatRailPosition(offsetMm, limitMm float64) string {
	const (
		tol              = 1e-4
		railIdealLimitMm = 5.0
	)
	if offsetMm >= limitMm-tol {
		return "Max fwd"
	}
	if offsetMm <= -limitMm+tol {
		return "Max back"
	}
	if math.Abs(offsetMm) <= railIdealLimitMm+tol {
		return "Centered"
	}
	if offsetMm > 0 {
		return "Shifted fwd"
	}
	return "Shifted back"
}

// handleCompare serves /compare using the frames compareFrames returns.
func handleCompare(w http.ResponseWriter, r *http.Request, compareFrames func() []compare.Frame) {
	frames := compareFrames()
	q := r.URL.Query()
	tree, err := document.Unflatten(q)
	if err != nil {
		renderCompareError(w, q, len(frames), err)
		return
	}
	parsed, err := query.ResolveCompare(tree)
	if err != nil {
		renderCompareError(w, q, len(frames), err)
		return
	}
	parsed.Request.Frames = frames
	ranking, err := compare.Rank(parsed.Request)
	if err != nil {
		renderCompareError(w, q, len(frames), err)
		return
	}
	view, err := buildCompareView(parsed, ranking)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	renderCompareTemplate(w, http.StatusOK, view)
}

func buildCompareView(parsed query.ResolvedCompare, ranking compare.Ranking) (compareView, error) {
	allFrames := catalog.Frames()
	framesByID := make(map[string]catalog.Frame, len(allFrames))
	for _, f := range allFrames {
		framesByID[f.ID] = f
	}

	rows := make([]compareRowView, len(ranking.Rows))
	slidingFrames := make(map[string]catalog.Frame)
	for i, row := range ranking.Rows {
		f, ok := framesByID[row.FrameID]
		if !ok {
			return compareView{}, fmt.Errorf("unknown frame %q", row.FrameID)
		}
		sz, ok := f.Size(row.Size)
		if !ok {
			return compareView{}, fmt.Errorf("frame %q has no size %q", row.FrameID, row.Size)
		}
		placement := row.Build.Placement()
		fs := placement.Frameset
		settings := placement.Settings
		frameLabel := f.Manufacturer + " " + f.Model
		var forkLabel string
		for _, opt := range f.ForkOptions() {
			if opt.ID() == row.ForkID {
				forkLabel = forkCellName(opt.Fork.Name, opt.Fork.Travel.IsSuspension(), settings.SagPct, fs.EffectiveA2cMm, fs.ForkRakeMm)
				break
			}
		}
		if forkLabel == "" {
			forkLabel = row.ForkID
		}

		inspectURL, err := parsed.RowBikeURL(row)
		if err != nil {
			return compareView{}, err
		}

		status := row.Build.Status()
		statusClass, statusLabel := fitStatusPresentation(status)
		sliding := f.MaxChainstayMm > 0
		if sliding {
			slidingFrames[f.ID] = f
		}
		gripMiss := row.Build.GripMiss()
		var brpMissX, brpMissY float64
		brpMiss, rearLimited := row.Build.BRPMiss()
		if rearLimited {
			brpMissX, brpMissY = brpMiss.X(), brpMiss.Y()
		}
		gripMissText := fmt.Sprintf("(%+.1f, %+.1f) mm", cleanZero(gripMiss.X(), 0.05), cleanZero(gripMiss.Y(), 0.05))
		brpMissText := formatBrpMissVector(brpMissX, brpMissY, rearLimited)
		brpNote := brpFitNote(placement, brpMissX, brpMissY, rearLimited)
		railLimit := placement.Bounds.SaddleRailOffset.Max
		railOffsetText := fmt.Sprintf("%+.1f mm", cleanZero(settings.RailOffsetMm, 0.05))
		gripR := row.Build.GripR()

		rows[i] = compareRowView{
			AssumedInputs:        parsed.RowAssumptions(row),
			Rank:                 i + 1,
			InspectURL:           inspectURL,
			InspectAriaLabel:     fmt.Sprintf("Inspect #%d %s %s, %s", i+1, frameLabel, row.Size, forkLabel),
			FrameID:              row.FrameID,
			FrameLabel:           frameLabel,
			Size:                 row.Size,
			ForkID:               row.ForkID,
			ForkLabel:            forkLabel,
			SlidingDropouts:      sliding,
			Status:               status,
			StatusClass:          statusClass,
			StatusLabel:          statusLabel,
			GripR:                gripR,
			GripMissText:         gripMissText,
			GripFitText:          formatPlacedOffset(gripMiss.X(), gripMiss.Y()),
			GripFitTitle:         fmt.Sprintf("Oval R %.2f · target − placed %s (%.1f mm)", gripR, gripMissText, gripMiss.Norm()),
			BrpMissText:          brpMissText,
			BrpFitText:           formatBrpPlacedOffset(brpMissX, brpMissY, rearLimited),
			BrpFitNote:           brpNote,
			BrpFitTitle:          fmt.Sprintf("target − placed %s", brpMissText),
			StemText:             fmt.Sprintf("%.0f mm, %+.0f°", settings.StemLengthMm, cleanZero(float64(settings.StemAngleDeg), 0.5)),
			SpacersText:          fmt.Sprintf("%.0f mm", settings.SpacersMm),
			RailPositionText:     formatRailPosition(settings.RailOffsetMm, railLimit),
			RailOffsetText:       railOffsetText,
			RailTitle:            fmt.Sprintf("Rail offset %s (range ±%.1f mm)", railOffsetText, railLimit),
			SaddleRailWarning:    saddleRailWarning(placement.Bounds.SaddleRailOffset),
			PostInsertionText:    fmt.Sprintf("%.1f mm", settings.PostInsertMm),
			PostInsertionWarning: postInsertionWarning(placement.Bounds.SeatpostInsertion),
			LeveledReachMm:       cleanZero(fs.LeveledReachMm(), 0.05),
			LeveledStackMm:       cleanZero(fs.LeveledStackMm(), 0.05),
			EttMm:                fs.EttMm(),
			LeveledHtaDeg:        fs.LeveledHeadTubeAngleDeg(),
			LeveledStaDeg:        fs.LeveledSeatTubeAngleDeg(),
			ChainstayMm:          f.InstalledDims(sz).ChainstayMm,
			WheelbaseMm:          fs.WheelbaseMm(),
			RcWbRatioPct:         fs.RcWbRatioPct(),
			LeveledBbDropMm:      cleanZero(fs.LeveledBbDropMm(), 0.05),
			TrailMm:              cleanZero(fs.TrailMm(), 0.05),
		}
	}

	var slidingDropoutsSummary string
	if len(slidingFrames) > 0 {
		ids := make([]string, 0, len(slidingFrames))
		for id := range slidingFrames {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		parts := make([]string, len(ids))
		for i, id := range ids {
			f := slidingFrames[id]
			parts[i] = fmt.Sprintf("%s %s (%.0f mm)", f.Manufacturer, f.Model, f.MaxChainstayMm)
		}
		slidingDropoutsSummary = strings.Join(parts, ", ")
	}

	frameCount := len(parsed.Request.Frames)
	pageTitle, headerBadge := compareTitle(frameCount)

	var topPerFrameStr, topStr string
	if rowsPerFrame, set := parsed.Query.Limit.RowsPerFrame.Get(); set {
		topPerFrameStr = strconv.Itoa(rowsPerFrame)
	}
	if rows, set := parsed.Query.Limit.Rows.Get(); set {
		topStr = strconv.Itoa(rows)
	}

	defBrp := catalog.DefaultBrpTarget()
	defGrip := catalog.DefaultGripTarget()

	return compareView{
		PageTitle:   pageTitle,
		HeaderBadge: headerBadge,
		FrameCount:  frameCount,
		HasResults:  true,
		Form: compareFormValues{
			PostOptions:     buildPostSelectOptions(parsed.Post.ID, false),
			SagInputs:       compareSagInputs(func(id string) string { return formatTrimmedFloat(parsed.Request.ForkSagPct[id]) }, nil),
			BrpX:            formatFormFloat(parsed.BrpTarget.X()),
			BrpY:            formatFormFloat(parsed.BrpTarget.Y()),
			GripX:           formatFormFloat(parsed.GripTarget.X()),
			GripY:           formatFormFloat(parsed.GripTarget.Y()),
			GripOvalMinor:   formatFormFloat(parsed.Request.GripOval.SemiMinorMm()),
			GripOvalMajor:   formatFormFloat(parsed.Request.GripOval.SemiMajorMm()),
			GripOvalHeading: formatFormFloat(float64(parsed.Request.GripOval.MajorAxisHeadingDeg())),

			TopPerFrame:  topPerFrameStr,
			Top:          topStr,
			ExampleBrpX:  formatFormFloat(defBrp.X()),
			ExampleBrpY:  formatFormFloat(defBrp.Y()),
			ExampleGripX: formatFormFloat(defGrip.X()),
			ExampleGripY: formatFormFloat(defGrip.Y()),
		},
		Summary: compareSummaryView{
			ShownCount:       len(rows),
			RowCount:         ranking.RowCount,
			Evaluated:        ranking.Evaluated,
			HandlebarSummary: parsed.Bar.Name,
			BrpTargetText:    fmt.Sprintf("(%s, %s) mm", formatFormFloat(parsed.BrpTarget.X()), formatFormFloat(parsed.BrpTarget.Y())),
			GripTargetText:   fmt.Sprintf("(%.1f, %.1f) mm", cleanZero(parsed.GripTarget.X(), 0.05), cleanZero(parsed.GripTarget.Y(), 0.05)),
		},
		StatusLegend:           fitStatusLegend(parsed.Request.GripOval),
		CompareURL:             query.CompareEntryURL(),
		BikeURL:                query.BikeEntryURL(),
		Rows:                   rows,
		SlidingDropoutsSummary: slidingDropoutsSummary,
	}, nil
}

// compareTitle returns the page title and header badge for ranking frameCount frames.
func compareTitle(frameCount int) (pageTitle, headerBadge string) {
	return fmt.Sprintf("Compare %d Frames — bikegeo", frameCount), fmt.Sprintf("All %d frames", frameCount)
}

// renderCompareError renders the compare form without results. Each field
// echoes the text submitted for it, or, when its key is absent, the entry
// query's value, so submitting the form completes the query. A field cause rejects is
// marked invalid.
func renderCompareError(w http.ResponseWriter, q url.Values, frameCount int, cause error) {
	var invalid map[string]bool
	if fieldErrs, ok := errors.AsType[document.Errors](cause); ok {
		invalid = fieldErrs.Paths()
	}
	entry := document.Flatten(query.CompareEntry())
	echo := func(path string) string {
		if q.Has(path) {
			return strings.TrimSpace(q.Get(path))
		}
		return entry.Get(path)
	}

	postRaw := echo("build.seatpost")
	_, postOK := catalog.SeatpostByID(postRaw)
	defBrp := catalog.DefaultBrpTarget()
	defGrip := catalog.DefaultGripTarget()

	view := compareView{
		CompareURL:   query.CompareEntryURL(),
		BikeURL:      query.BikeEntryURL(),
		PageTitle:    "Invalid Comparison — bikegeo",
		HeaderBadge:  "Invalid query",
		FrameCount:   frameCount,
		HasResults:   false,
		ErrorMessage: cause.Error(),
		Form: compareFormValues{
			PostOptions:        buildPostSelectOptions(postRaw, !postOK),
			SagInputs:          compareSagInputs(func(id string) string { return echo(compareSagPath(id)) }, invalid),
			BrpX:               echo("target.brp.x_mm"),
			BrpY:               echo("target.brp.y_mm"),
			GripX:              echo("target.grip.x_mm"),
			GripY:              echo("target.grip.y_mm"),
			GripOvalMinor:      echo("settings.grip_oval.semi_minor_mm"),
			GripOvalMajor:      echo("settings.grip_oval.semi_major_mm"),
			GripOvalHeading:    echo("settings.grip_oval.major_axis_heading_deg"),
			TopPerFrame:        strings.TrimSpace(q.Get("limit.rows_per_frame")),
			Top:                strings.TrimSpace(q.Get("limit.rows")),
			PostInvalid:        !postOK || invalid["build.seatpost"],
			BrpXInvalid:        invalid["target.brp.x_mm"],
			BrpYInvalid:        invalid["target.brp.y_mm"],
			GripXInvalid:       invalid["target.grip.x_mm"],
			GripYInvalid:       invalid["target.grip.y_mm"],
			TopPerFrameInvalid: invalid["limit.rows_per_frame"],

			GripOvalMinorInvalid:   invalid["settings.grip_oval.semi_minor_mm"],
			GripOvalMajorInvalid:   invalid["settings.grip_oval.semi_major_mm"],
			GripOvalHeadingInvalid: invalid["settings.grip_oval.major_axis_heading_deg"],
			TopInvalid:             invalid["limit.rows"],
			ExampleBrpX:            formatFormFloat(defBrp.X()),
			ExampleBrpY:            formatFormFloat(defBrp.Y()),
			ExampleGripX:           formatFormFloat(defGrip.X()),
			ExampleGripY:           formatFormFloat(defGrip.Y()),
		},
	}
	renderCompareTemplate(w, http.StatusBadRequest, view)
}

func buildPostSelectOptions(selectedID string, invalid bool) []selectOption {
	posts := catalog.Seatposts()
	opts := make([]selectOption, 0, len(posts)+1)
	if invalid {
		opts = append(opts, selectOption{
			Value:    selectedID,
			Label:    "Invalid: " + selectedID,
			Selected: true,
			Invalid:  true,
		})
	}
	for _, p := range posts {
		opts = append(opts, selectOption{
			Value:    p.ID,
			Label:    p.Name,
			Selected: !invalid && p.ID == selectedID,
		})
	}
	return opts
}
