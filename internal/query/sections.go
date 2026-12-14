// The query document sections compare and coverage share: the parts held
// fixed across every ranked build, the fit target, the settings every build is
// fitted with, and the row limits. Each resolves into catalog and domain
// values, reporting a rejected field by its dotted path.

package query

import (
	"errors"
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// ComparisonBuild holds the part choices a comparison keeps the same on every
// frame it ranks.
type ComparisonBuild struct {
	// Seatpost is the catalog seatpost ID.
	Seatpost string `json:"seatpost"`
}

// The values of target.hands: how the HandGrip target relates to the saddle.
const (
	// HandsCoupled moves the HandGrip target with the placed saddle.
	HandsCoupled = "coupled"
	// HandsFixed keeps the HandGrip target where it was entered.
	HandsFixed = "fixed"
)

// ComparisonTarget holds the BRP and HandGrip targets every compared build is
// fitted to. A comparison needs both, so neither may be absent; a query whose
// targets are optional holds each as a document.Optional[TargetPoint].
type ComparisonTarget struct {
	// BRP is the saddle's BRP target.
	BRP TargetPoint `json:"brp"`
	// Grip is the HandGrip target.
	Grip TargetPoint `json:"grip"`
	// Hands is "coupled" to move the HandGrip target with the placed saddle
	// by the same displacement, or "fixed" to keep it where entered.
	Hands string `json:"hands"`
}

// NominalTarget holds the BRP and HandGrip targets a coverage query covers
// around. Coverage's hand neighborhood is defined around the BRP-to-HandGrip
// offset, so the hands are always coupled and the query takes no hands key.
type NominalTarget struct {
	// BRP is the saddle's BRP target.
	BRP TargetPoint `json:"brp"`
	// Grip is the HandGrip target.
	Grip TargetPoint `json:"grip"`
}

// TargetPoint is a dynamic-state position in millimeters from BB, +X forward
// and +Y up.
type TargetPoint struct {
	// XMm is the distance forward of BB, negative behind it.
	XMm float64 `json:"x_mm"`
	// YMm is the height above BB.
	YMm float64 `json:"y_mm"`
}

// Settings change how every build is fitted. Every one is required.
type Settings struct {
	// SaddleTopPitchDeg is the saddle's top surface pitch in degrees from
	// horizontal, positive nose-up.
	SaddleTopPitchDeg pose.Deg `json:"saddle_top_pitch_deg"`
	// HandlebarHeadingDeg is the handlebar's HandGrip orientation in
	// DynamicWorld, in degrees counter-clockwise from forward; 0 is level.
	HandlebarHeadingDeg pose.Deg `json:"handlebar_heading_deg"`
	// GripOval is the HandGrip oval every build is fitted with.
	GripOval GripOvalSetting `json:"grip_oval"`
	// SagPct is the seated sag percentage of each suspension fork the query
	// evaluates, keyed by fork ID. Rigid forks take none.
	SagPct map[string]float64 `json:"sag_pct"`
}

// GripOvalSetting is the HandGrip oval: its semi-axes and the heading of its
// major axis in the dynamic world, in degrees.
type GripOvalSetting struct {
	// SemiMinorMm is the oval's semi-minor axis length.
	SemiMinorMm float64 `json:"semi_minor_mm"`
	// SemiMajorMm is the oval's semi-major axis length.
	SemiMajorMm float64 `json:"semi_major_mm"`
	// MajorAxisHeadingDeg is the heading of the oval's major axis in the
	// dynamic world, counter-clockwise from +X (forward).
	MajorAxisHeadingDeg pose.Deg `json:"major_axis_heading_deg"`
}

// Limit caps the ordered rows. An unset cap takes the command's default, and
// 0 keeps every row.
type Limit struct {
	// RowsPerFrame is the most rows kept for each frame.
	RowsPerFrame document.Optional[int] `json:"rows_per_frame"`
	// Rows is the most rows kept overall.
	Rows document.Optional[int] `json:"rows"`
}

// The dotted paths of the shared sections' fields that resolving checks.
const (
	seatpostPath    = "build.seatpost"
	handsTargetPath = "target.hands"
	// brpTargetSectionPath names the BRP target as a whole, for a failure that
	// is not about one of its coordinates.
	brpTargetSectionPath  = "target.brp"
	brpTargetHeightPath   = "target.brp.y_mm"
	saddleTopPitchPath    = "settings.saddle_top_pitch_deg"
	handlebarHeadingPath  = "settings.handlebar_heading_deg"
	gripOvalMinorPath     = "settings.grip_oval.semi_minor_mm"
	gripOvalMajorPath     = "settings.grip_oval.semi_major_mm"
	gripOvalHeadingPath   = "settings.grip_oval.major_axis_heading_deg"
	sagPctPath            = "settings.sag_pct"
	limitRowsPerFramePath = "limit.rows_per_frame"
	limitRowsPath         = "limit.rows"
)

func fieldError(path string, raw any, format string, args ...any) *document.FieldError {
	return &document.FieldError{Path: path, Raw: fmt.Sprint(raw), Err: fmt.Errorf(format, args...)}
}

// resolve looks up the seatpost.
func (b ComparisonBuild) resolve(errs *document.Errors) catalog.Seatpost {
	post, ok := catalog.SeatpostByID(b.Seatpost)
	if !ok {
		*errs = append(*errs, fieldError(seatpostPath, b.Seatpost, "unknown seatpost %q", b.Seatpost))
	}
	return post
}

// points returns the targets as dynamic-state points.
func (t ComparisonTarget) points() (brp, grip pose.Point) { return t.Nominal().points() }

// Nominal returns the targets without their hands, which coverage does not take.
func (t ComparisonTarget) Nominal() NominalTarget { return NominalTarget{BRP: t.BRP, Grip: t.Grip} }

// points returns the targets as dynamic-state points.
func (t NominalTarget) points() (brp, grip pose.Point) {
	return bounds.UnsafeDynamicPoint(t.BRP.XMm, t.BRP.YMm), bounds.UnsafeDynamicPoint(t.Grip.XMm, t.Grip.YMm)
}

// handsMode maps a target.hands value to its mode. ok is false for any other
// value.
func handsMode(value string) (mode assembly.HandsMode, ok bool) {
	switch value {
	case HandsCoupled:
		return assembly.HandsCoupled, true
	case HandsFixed:
		return assembly.HandsFixed, true
	}
	return assembly.HandsNone, false
}

// resolveFitTarget builds the fit target from the entered targets and hands
// value, reporting a rejected field by its dotted path. brp and grip are nil
// when unset; hands is nil when target.hands is unset. A BRP target must sit
// above BB, since the rear is fitted on the circle of its height about BB.
func resolveFitTarget(brp, grip *pose.Point, hands *string, errs *document.Errors) assembly.FitTarget {
	before := len(*errs)
	if brp != nil && !(brp.Y() > 0) {
		*errs = append(*errs, fieldError(brpTargetHeightPath, FormatFloat(brp.Y()), "the BRP target must be above BB, got %v mm", brp.Y()))
	}
	mode := assembly.HandsNone
	switch {
	case grip != nil && hands == nil:
		*errs = append(*errs, fieldError(handsTargetPath, "", "a grip target needs target.hands, %q or %q", HandsCoupled, HandsFixed))
	case grip == nil && hands != nil:
		*errs = append(*errs, fieldError(handsTargetPath, *hands, "target.hands needs a grip target"))
	case hands != nil:
		var ok bool
		if mode, ok = handsMode(*hands); !ok {
			*errs = append(*errs, fieldError(handsTargetPath, *hands, "want %q or %q, got %q", HandsCoupled, HandsFixed, *hands))
		} else if mode == assembly.HandsCoupled && brp == nil {
			*errs = append(*errs, fieldError(brpTargetSectionPath, "", "coupled hands need a BRP target"))
		}
	}
	if len(*errs) > before {
		return assembly.FitTarget{}
	}
	target, err := assembly.NewFitTarget(brp, grip, mode)
	if err != nil {
		panic(fmt.Sprintf("query: checked fit target rejected: %v", err))
	}
	return target
}

// resolve builds the grip oval. A rejection that the constructor does not
// attribute to one field is returned as the error.
func (s GripOvalSetting) resolve(errs *document.Errors) (fit.GripOval, error) {
	oval, err := fit.NewGripOval(s.SemiMinorMm, s.SemiMajorMm, s.MajorAxisHeadingDeg)
	if err == nil {
		return oval, nil
	}
	inputErr, ok := errors.AsType[*bounds.InputError](err)
	if !ok {
		return fit.GripOval{}, err
	}
	fields := map[bounds.InputField]struct {
		path string
		raw  float64
	}{
		bounds.InputGripOvalMinor:   {gripOvalMinorPath, s.SemiMinorMm},
		bounds.InputGripOvalMajor:   {gripOvalMajorPath, s.SemiMajorMm},
		bounds.InputGripOvalHeading: {gripOvalHeadingPath, float64(s.MajorAxisHeadingDeg)},
	}
	field, ok := fields[inputErr.Field]
	if !ok {
		return fit.GripOval{}, err
	}
	*errs = append(*errs, &document.FieldError{Path: field.path, Raw: FormatFloat(field.raw), Err: err})
	return fit.GripOval{}, nil
}

// resolveSaddleTopPitch appends the error for a saddle-top pitch that is not
// finite and reports whether it is usable.
func resolveSaddleTopPitch(pitch pose.Deg, errs *document.Errors) bool {
	if math.IsNaN(float64(pitch)) || math.IsInf(float64(pitch), 0) {
		*errs = append(*errs, fieldError(saddleTopPitchPath, FormatFloat(float64(pitch)), "saddle-top pitch must be finite, got %v°", pitch))
		return false
	}
	return true
}

// resolveHandlebarHeading appends the error for a handlebar heading that is
// not finite and reports whether it is usable.
func resolveHandlebarHeading(heading pose.Deg, errs *document.Errors) bool {
	if math.IsNaN(float64(heading)) || math.IsInf(float64(heading), 0) {
		*errs = append(*errs, fieldError(handlebarHeadingPath, FormatFloat(float64(heading)), "handlebar heading must be finite, got %v°", heading))
		return false
	}
	return true
}

// railPitchFor returns the rail pitch that puts the saddle's top surface at
// saddleTopPitch, positive nose-up. Both are counter-clockwise angles from
// forward, so the saddle's level rail pitch adds directly.
func railPitchFor(saddle parts.Saddle, saddleTopPitch pose.Deg) pose.Deg {
	return saddle.LevelRailPitchDeg() + saddleTopPitch
}

// rejectRigidOrOutOfRangeSag appends the error for a sag that names a rigid
// fork, which takes no sag, or that is outside [0, 100], and reports whether it
// did. The rigid check comes first.
func rejectRigidOrOutOfRangeSag(id string, pct float64, errs *document.Errors) bool {
	path := sagPctPath + "." + id
	switch {
	case isRigidForkID(id):
		*errs = append(*errs, fieldError(path, FormatFloat(pct), "names rigid fork %q, which takes no sag", id))
	case pct < 0 || pct > 100:
		*errs = append(*errs, fieldError(path, FormatFloat(pct), "sag percent must be in [0, 100], got %v", pct))
	default:
		return false
	}
	return true
}

// resolveSagPct checks that sags holds a seated sag in [0, 100] for each fork
// in evaluated, and none for any other fork.
func resolveSagPct(sags map[string]float64, evaluated []catalog.ForkOption, errs *document.Errors) map[string]float64 {
	out := make(map[string]float64, len(evaluated))
	for id, pct := range sags {
		switch {
		case !containsForkID(evaluated, id) && isRigidForkID(id):
			rejectRigidOrOutOfRangeSag(id, pct, errs)
		case !containsForkID(evaluated, id):
			*errs = append(*errs, fieldError(sagPctPath+"."+id, FormatFloat(pct), "names fork %q, which this query does not evaluate", id))
		case !rejectRigidOrOutOfRangeSag(id, pct, errs):
			out[id] = pct
		}
	}
	for _, fork := range evaluated {
		if _, ok := sags[fork.ID()]; !ok {
			*errs = append(*errs, fieldError(sagPctPath+"."+fork.ID(), "", "required: suspension fork %q needs a seated sag", fork.ID()))
		}
	}
	return out
}

// resolve returns the caps, taking each unset one from its default.
func (l Limit) resolve(defaultRowsPerFrame, defaultRows int, errs *document.Errors) (rowsPerFrame, rows int) {
	resolveCap := func(path string, cap document.Optional[int], defaultValue int) int {
		value, set := cap.Get()
		if !set {
			return defaultValue
		}
		if value < 0 {
			*errs = append(*errs, fieldError(path, value, "must be a non-negative integer, got %d", value))
		}
		return value
	}
	return resolveCap(limitRowsPerFramePath, l.RowsPerFrame, defaultRowsPerFrame), resolveCap(limitRowsPath, l.Rows, defaultRows)
}
