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
	parsed, err := query.ParseCompare(q)
	if err != nil {
		field := ""
		if inputErr, ok := errors.AsType[*query.InputError](err); ok {
			field = inputErr.Field
		}
		renderCompareError(w, q, len(frames), field, err)
		return
	}
	parsed.Request.Frames = frames
	ranking, err := compare.Rank(parsed.Request)
	if err != nil {
		renderCompareError(w, q, len(frames), "", err)
		return
	}
	view, err := buildCompareView(parsed, ranking)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	renderCompareTemplate(w, http.StatusOK, view)
}

func buildCompareView(parsed query.Compare, ranking compare.Ranking) (compareView, error) {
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
	if parsed.TopPerFrameExplicit {
		topPerFrameStr = strconv.Itoa(parsed.TopPerFrame)
	}
	if parsed.TopExplicit {
		topStr = strconv.Itoa(parsed.Top)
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
			SagInputs:       buildSagInputs(query.SuspensionForks(), nil, parsed.Request.ForkSagPct, ""),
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

func renderCompareError(w http.ResponseWriter, q url.Values, frameCount int, invalidField string, cause error) {
	postRaw := strings.TrimSpace(q.Get("post"))
	if postRaw == "" {
		postRaw = catalog.DefaultSeatpostID
	}
	_, postOK := catalog.SeatpostByID(postRaw)
	postInvalid := !postOK || invalidField == "post"

	defBrp := catalog.DefaultBrpTarget()
	brpX := formatFormFloat(defBrp.X())
	brpY := formatFormFloat(defBrp.Y())
	if q.Has("brp_x") || q.Has("brp_y") {
		brpX = strings.TrimSpace(q.Get("brp_x"))
		brpY = strings.TrimSpace(q.Get("brp_y"))
	} else if strings.TrimSpace(q.Get("brp")) == "off" {
		brpX = ""
		brpY = ""
	}

	defGrip := catalog.DefaultGripTarget()
	gripX := formatFormFloat(defGrip.X())
	gripY := formatFormFloat(defGrip.Y())
	if q.Has("grip_x") || q.Has("grip_y") {
		gripX = strings.TrimSpace(q.Get("grip_x"))
		gripY = strings.TrimSpace(q.Get("grip_y"))
	} else if strings.TrimSpace(q.Get("grip")) == "off" {
		gripX = ""
		gripY = ""
	}

	// An absent oval key is prefilled with the entry value, so submitting the
	// form completes the query.
	entry := query.EntryValues()
	oval := func(key string) string {
		if q.Has(key) {
			return strings.TrimSpace(q.Get(key))
		}
		return entry.Get(key)
	}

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
			SagInputs:          entrySagInputs(q[query.SagKey], rejectedSagFork(cause)),
			BrpX:               brpX,
			BrpY:               brpY,
			GripX:              gripX,
			GripY:              gripY,
			GripOvalMinor:      oval("grip_oval_minor"),
			GripOvalMajor:      oval("grip_oval_major"),
			GripOvalHeading:    oval("grip_oval_heading"),
			TopPerFrame:        strings.TrimSpace(q.Get("top_per_frame")),
			Top:                strings.TrimSpace(q.Get("top")),
			PostInvalid:        postInvalid,
			BrpXInvalid:        invalidField == "brp" || invalidField == "brp_x",
			BrpYInvalid:        invalidField == "brp" || invalidField == "brp_y",
			GripXInvalid:       invalidField == "grip" || invalidField == "grip_x",
			GripYInvalid:       invalidField == "grip" || invalidField == "grip_y",
			TopPerFrameInvalid: invalidField == "top_per_frame",

			GripOvalMinorInvalid:   invalidField == "grip_oval_minor",
			GripOvalMajorInvalid:   invalidField == "grip_oval_major",
			GripOvalHeadingInvalid: invalidField == "grip_oval_heading",
			TopInvalid:             invalidField == "top",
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
