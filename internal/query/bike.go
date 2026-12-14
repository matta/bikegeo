// Single-bike (/bike) query parsing, manual-switch parameter carryover,
// lossless URL encoding, and single-build evaluation.

package query

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// BasisForkID is the reserved fork query value selecting the frame's chart
// basis fork and basis lower cup.
const BasisForkID = catalog.BasisForkID

// fork_options values.
const (
	ForkOptionsSelected = "selected"
	ForkOptionsAll      = "all"
)

// Diagram view values for /bike.
const (
	ViewBike = "bike"
	ViewSeat = "seat"
	ViewStem = "stem"
)

// RankedBuildLimit is the default number of ranked builds on /bike and CLI.
const RankedBuildLimit = 5

// BikeForkOption is one physical fork configuration a frame offers to build
// fitting when fork_options=all.
type BikeForkOption struct {
	ForkOption catalog.ForkOption
	SagPct     float64
	LowerCup   parts.LowerCupSetup
}

// BikeParams holds the numeric geometry inputs parsed from a /bike query.
// Keeping raw numbers allows error pages to echo rejected values while
// Bike.Assemble validates and clamps the physical parts.
type BikeParams struct {
	ForkA2cMm    float64
	LowerCupMm   float64
	SpacersMm    float64
	StemLengthMm float64
	StemAngleDeg pose.Deg
	PostInsertMm float64
	RailOffsetMm float64
	// RailPitchDeg is the submitted build's saddle rail heading in
	// DynamicWorld, defaulting to the saddle's level installation. The
	// submitted build is placed at it; automatic fits ignore it and level the
	// saddle.
	RailPitchDeg  pose.Deg
	WheelRadiusMm float64
}

func paramsFromSettings(s assembly.FittedSettings) BikeParams {
	return BikeParams{
		ForkA2cMm:     s.ForkA2cMm,
		LowerCupMm:    s.LowerCupMm,
		SpacersMm:     s.SpacersMm,
		StemLengthMm:  s.StemLengthMm,
		StemAngleDeg:  s.StemAngleDeg,
		PostInsertMm:  s.PostInsertMm,
		RailOffsetMm:  s.RailOffsetMm,
		RailPitchDeg:  s.RailPitchDeg,
		WheelRadiusMm: s.WheelRadiusMm,
	}
}

// Bike holds the parsed, catalog-resolved /bike query and numeric build inputs.
type Bike struct {
	Frame      catalog.Frame
	Size       catalog.FrameSize
	ForkID     string             // concrete fork variant ID or BasisForkID
	ForkOption catalog.ForkOption // zero when ForkID == BasisForkID
	Bar        catalog.Handlebar
	Post       catalog.Seatpost
	View       string // ViewBike, ViewSeat, or ViewStem
	BrpTarget  *pose.Point
	GripTarget *pose.Point
	GripOval   fit.GripOval // setting: the HandGrip acceptance region
	// ForkSagPct is the setting of each suspension fork's seated sag, by fork
	// ID. SagForks names the forks that need one.
	ForkSagPct       map[string]float64
	AllForkOptions   bool
	Params           BikeParams
	stem             fit.StemOption
	typicalCup       bool
	defaultRailPitch bool
	defaultBRP       bool
}

// BikeBuild pairs a ranked fit.Build with the build's catalog fork ID.
// Embedding fit.Build flattens its fields.
type BikeBuild struct {
	fit.Build
	ForkID        string
	AssumedInputs []datafile.Assumption
}

// BikeBuildRanking is the catalog-resolved candidate builds list for /bike and
// bikegeo bike JSON output.
type BikeBuildRanking struct {
	Evaluated int         `json:"evaluated"`
	Builds    []BikeBuild `json:"builds"`
}

// BikeResult is a catalog-resolved single-bike evaluation for /bike and
// bikegeo bike JSON output.
type BikeResult struct {
	FrameID        string
	Size           string
	ForkID         string
	PostID         string
	StemID         string
	AssumedInputs  []datafile.Assumption
	AllForkOptions bool
	Placement      assembly.Placement
	Fit            *BikeFit          // non-nil when any target is set
	SaddleFit      *SaddleFit        // non-nil when BRP target is set
	Builds         *BikeBuildRanking // non-nil when HandGrip target is set
}

// knownBikeKeys are every query key /bike accepts; all are single-valued.
var knownBikeKeys = slices.Concat([]string{
	"frame", "size",
	"fork", "fork_a2c", "cup",
	"spacers", "stem", "stem_length", "stem_angle",
	"post", "post_insert", "rail_offset", "rail_pitch",
	"brp_x", "brp_y", "brp",
	"grip_x", "grip_y", "grip",
	"fork_options",
	"view",
	"prev_frame", "prev_size", "prev_fork", "prev_post",
}, gripOvalKeys)

// repeatedBikeKeys are the query keys /bike accepts more than once.
var repeatedBikeKeys = []string{SagKey, prevSagForkKey}

// FormatFloat formats v losslessly for URLs, normalizing -0 to "0".
func FormatFloat(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// DefaultBike returns the default /bike build, with the settings web entry
// links submit.
func DefaultBike() Bike {
	b, err := ParseBikeWithEntrySags(gripOvalEntryValues())
	if err != nil {
		panic(fmt.Sprintf("default bike is invalid: %v", err))
	}
	return b
}

// findForkOption returns the frame's single concrete ForkOption with the given ID.
func findForkOption(frame catalog.Frame, id string) (catalog.ForkOption, bool) {
	matches, ok := frame.LookupFork(id)
	if !ok || len(matches) != 1 {
		return catalog.ForkOption{}, false
	}
	return matches[0], true
}

// parseFloatOrDefault reads a finite float; blank selects def.
func parseFloatOrDefault(q url.Values, key string, def float64, label string) (float64, error) {
	raw := strings.TrimSpace(q.Get(key))
	if raw == "" {
		return def, nil
	}
	v, ok := parseFiniteFloat(raw)
	if !ok {
		return 0, &InputError{Field: key, Err: fmt.Errorf("%s must be a finite number, got %q", label, raw)}
	}
	return v, nil
}

// ParseBike parses a /bike query into a catalog-resolved Bike, applying the
// catalog defaults and manual-switch rules; settings such as the grip oval and
// each evaluated suspension fork's sag are required and have no default. Every
// rejection is an *InputError naming its query key.
func ParseBike(q url.Values) (Bike, error) {
	return parseBike(q, nil)
}

// ParseBikeForm parses a /bike web request. A form submission (one carrying
// prev_fork) that switched which forks are evaluated submits entry sags for the
// new ones and drops the old ones; any other request parses as ParseBike does.
func ParseBikeForm(q url.Values) (Bike, error) {
	if !q.Has("prev_fork") {
		return ParseBike(q)
	}
	return parseBike(q, switchSags(q[prevSagForkKey]))
}

// ParseBikeWithEntrySags is ParseBike with the entry value standing in for any
// missing or unusable sag. Web error pages use it to show a form that submits
// a complete query, and DefaultBike uses it to build the entry build.
func ParseBikeWithEntrySags(q url.Values) (Bike, error) {
	return parseBike(q, entrySags)
}

func parseBike(q url.Values, completeSags sagCompletion) (Bike, error) {
	if err := catalog.Check(); err != nil {
		return Bike{}, err
	}
	if err := checkKnownKeys(q, slices.Concat(knownBikeKeys, repeatedBikeKeys)); err != nil {
		return Bike{}, err
	}
	if err := checkSingleValueKeys(q, knownBikeKeys); err != nil {
		return Bike{}, err
	}

	frame, size, frameSwitched, sizeSwitched, err := parseBikeFrameAndSize(q)
	if err != nil {
		return Bike{}, err
	}

	b := Bike{Frame: frame, Size: size}
	a2cMm, cupMm, err := parseBikeFork(q, &b, frameSwitched)
	if err != nil {
		return Bike{}, err
	}

	bar := catalog.DefaultHandlebar()
	postID := strings.TrimSpace(q.Get("post"))
	if postID == "" {
		postID = catalog.DefaultSeatpostID
	}
	post, ok := catalog.SeatpostByID(postID)
	if !ok {
		return Bike{}, &InputError{Field: "post", Err: fmt.Errorf("unknown seatpost %q", postID)}
	}
	prevPost := strings.TrimSpace(q.Get("prev_post"))
	postSwitched := prevPost != "" && prevPost != post.ID

	framePart, err := b.FramePart()
	if err != nil {
		return Bike{}, &InputError{Field: "frame", Err: err}
	}
	insertionMm, err := parseBikePostInsertion(q, framePart, post, frameSwitched || sizeSwitched || postSwitched)
	if err != nil {
		return Bike{}, err
	}

	spacers, err := parseFloatOrDefault(q, "spacers", catalog.DefaultSpacersMm, "spacers")
	if err != nil {
		return Bike{}, err
	}
	stem, stemLength, stemAngle, err := parseBikeStem(q)
	if err != nil {
		return Bike{}, err
	}
	b.stem = stem
	railOffset, err := parseFloatOrDefault(q, "rail_offset", 0, "saddle rail offset")
	if err != nil {
		return Bike{}, err
	}
	railPitch, err := parseFloatOrDefault(q, "rail_pitch", float64(catalog.DefaultSaddle().Part.LevelRailPitchDeg()), "saddle rail pitch")
	if err != nil {
		return Bike{}, err
	}

	brp, err := parseTarget(q, "brp", "brp_x", "brp_y", "BRP target", catalog.DefaultBrpTarget())
	if err != nil {
		return Bike{}, err
	}
	grip, err := parseTarget(q, "grip", "grip_x", "grip_y", "HandGrip target", catalog.DefaultGripTarget())
	if err != nil {
		return Bike{}, err
	}

	allForks, view, err := parseBikeOptionsAndView(q)
	if err != nil {
		return Bike{}, err
	}
	oval, err := parseGripOval(q)
	if err != nil {
		return Bike{}, err
	}

	b.Bar = bar
	b.Post = post
	b.View = view
	b.BrpTarget = brp
	b.defaultBRP = hasDefaultBRP(q)
	b.GripTarget = grip
	b.GripOval = oval
	b.AllForkOptions = allForks
	b.defaultRailPitch = strings.TrimSpace(q.Get("rail_pitch")) == ""
	b.Params = BikeParams{
		ForkA2cMm:     a2cMm,
		LowerCupMm:    cupMm,
		SpacersMm:     spacers,
		StemLengthMm:  stemLength,
		StemAngleDeg:  pose.Deg(stemAngle),
		PostInsertMm:  insertionMm,
		RailOffsetMm:  railOffset,
		RailPitchDeg:  pose.Deg(railPitch),
		WheelRadiusMm: catalog.WheelRadiusMm(),
	}
	evaluated := b.SagForks()
	sags := q[SagKey]
	if completeSags != nil {
		sags = completeSags(sags, evaluated)
	}
	if b.ForkSagPct, err = parseForkSags(sags, evaluated); err != nil {
		return Bike{}, err
	}
	return b, nil
}

// parseBikeStem accepts either a catalog identity or legacy manual dimensions.
func parseBikeStem(q url.Values) (fit.StemOption, float64, float64, error) {
	if id := strings.TrimSpace(q.Get("stem")); id != "" {
		for _, key := range []string{"stem_length", "stem_angle"} {
			if strings.TrimSpace(q.Get(key)) != "" {
				return fit.StemOption{}, 0, 0, &InputError{Field: key, Err: fmt.Errorf("%s cannot be combined with stem", key)}
			}
		}
		option, ok := catalog.StemByID(id)
		if !ok {
			return fit.StemOption{}, 0, 0, &InputError{Field: "stem", Err: fmt.Errorf("unknown stem %q", id)}
		}
		return option, option.Part.LengthMm(), float64(option.Part.AngleDeg()), nil
	}
	stemLength, err := parseFloatOrDefault(q, "stem_length", catalog.DefaultStemLengthMm, "stem length")
	if err != nil {
		return fit.StemOption{}, 0, 0, err
	}
	stemAngle, err := parseFloatOrDefault(q, "stem_angle", float64(catalog.DefaultStemAngleDeg), "stem angle")
	if err != nil {
		return fit.StemOption{}, 0, 0, err
	}
	return fit.StemOption{}, stemLength, stemAngle, nil
}

// parseBikeFrameAndSize resolves frame and size, honoring manual-switch
// fallbacks driven by prev_frame and prev_size.
func parseBikeFrameAndSize(q url.Values) (frame catalog.Frame, size catalog.FrameSize, frameSwitched, sizeSwitched bool, err error) {
	frameID := strings.TrimSpace(q.Get("frame"))
	if frameID == "" {
		frameID = catalog.DefaultFrameID
	}
	frame, ok := catalog.FrameByID(frameID)
	if !ok {
		return frame, size, false, false, &InputError{Field: "frame", Err: fmt.Errorf("unknown frame %q", frameID)}
	}
	prevFrame := strings.TrimSpace(q.Get("prev_frame"))
	frameSwitched = prevFrame != "" && prevFrame != frame.ID

	rawSize := strings.TrimSpace(q.Get("size"))
	switch sz, found := frame.Size(rawSize); {
	case rawSize == "":
		size, _ = frame.Size(frame.DefaultSize)
	case found:
		size = sz
	case frameSwitched:
		size, _ = frame.Size(frame.DefaultSize)
	default:
		return frame, size, false, false, &InputError{Field: "size", Err: fmt.Errorf("frame %q has no size %q", frame.ID, rawSize)}
	}
	prevSize := strings.TrimSpace(q.Get("prev_size"))
	sizeSwitched = prevSize != "" && prevSize != size.Name
	return frame, size, frameSwitched, sizeSwitched, nil
}

// parseBikeFork resolves the fork, static A2C, and lower cup stack, recording
// ForkID and ForkOption on b.
func parseBikeFork(q url.Values, b *Bike, frameSwitched bool) (a2cMm, cupMm float64, err error) {
	frame := b.Frame
	rawFork := strings.TrimSpace(q.Get("fork"))
	prevFork := strings.TrimSpace(q.Get("prev_fork"))

	var opt catalog.ForkOption
	var isBasis bool
	var forkID string
	matches, ok := frame.LookupFork(rawFork)
	switch {
	case rawFork == "":
		opt = frame.ForkOptions()[0]
		forkID = opt.ID()
	case rawFork == BasisForkID:
		isBasis = true
		forkID = BasisForkID
	case ok && len(matches) == 1:
		opt = matches[0]
		forkID = opt.ID()
	case ok && len(matches) > 1:
		if frameSwitched {
			opt = frame.ForkOptions()[0]
			forkID = opt.ID()
		} else {
			return 0, 0, &InputError{Field: "fork", Err: fmt.Errorf("fork %q has multiple variants; select a specific variant such as %q", rawFork, matches[0].ID())}
		}
	case frameSwitched:
		opt = frame.ForkOptions()[0]
		forkID = opt.ID()
	default:
		return 0, 0, &InputError{Field: "fork", Err: fmt.Errorf("frame %q has no fork %q", frame.ID, rawFork)}
	}
	forkSwitched := !frameSwitched && prevFork != "" && prevFork != forkID

	b.ForkID = forkID
	if isBasis {
		b.ForkOption = catalog.ForkOption{}
		return frame.BasisFork.BasisA2cMm(), frame.BasisLowerCup.StackMm, nil
	}
	b.ForkOption = opt

	defaultCup := opt.LowerCup.StackMm
	b.typicalCup = strings.TrimSpace(q.Get("cup")) == ""

	switch {
	case frameSwitched:
		b.typicalCup = true
		a2cMm, cupMm = opt.Variant.StaticA2cMm, defaultCup
	case forkSwitched:
		a2cMm = opt.Variant.StaticA2cMm
		var prevCupStd parts.LowerCupStandard
		if prevFork == BasisForkID {
			prevCupStd = frame.BasisLowerCup.Standard
		} else if prevMatches, known := frame.LookupFork(prevFork); known {
			prevCupStd = prevMatches[0].LowerCup.Standard
		}
		// The basis's cup stack is locked to the chart, so leaving it always
		// restores the physical default, even when both share a standard.
		if prevFork == BasisForkID || prevCupStd != opt.LowerCup.Standard {
			b.typicalCup = true
			cupMm = defaultCup
		} else if cupMm, err = parseFloatOrDefault(q, "cup", defaultCup, "lower cup"); err != nil {
			return 0, 0, err
		}
	default:
		if a2cMm, err = parseFloatOrDefault(q, "fork_a2c", opt.Variant.StaticA2cMm, "fork static A2C"); err != nil {
			return 0, 0, err
		}
		if cupMm, err = parseFloatOrDefault(q, "cup", defaultCup, "lower cup"); err != nil {
			return 0, 0, err
		}
	}
	return a2cMm, cupMm, nil
}

// parseBikePostInsertion reads post_insert, defaulting to the midpoint of the
// frame/post bounds and clamping it into them after a manual switch.
func parseBikePostInsertion(q url.Values, frame parts.Frame, post catalog.Seatpost, clamp bool) (float64, error) {
	postDoF, err := parts.MateSeatpost(frame.SeatTube(), post.Part)
	if err != nil {
		return 0, &InputError{Field: "post", Err: err}
	}
	bounds := postDoF.AllowedInsertion()
	defaultInsert := (bounds.Min() + bounds.Max()) / 2.0
	insertionMm, err := parseFloatOrDefault(q, "post_insert", defaultInsert, "seatpost insertion")
	if err != nil {
		return 0, err
	}
	if clamp {
		insertionMm = min(max(insertionMm, bounds.Min()), bounds.Max())
	}
	return insertionMm, nil
}

// parseBikeOptionsAndView reads fork_options and view.
func parseBikeOptionsAndView(q url.Values) (allForks bool, view string, err error) {
	switch raw := strings.TrimSpace(q.Get("fork_options")); raw {
	case "", ForkOptionsSelected:
	case ForkOptionsAll:
		allForks = true
	default:
		return false, "", &InputError{Field: "fork_options", Err: fmt.Errorf("unknown fork options value %q", raw)}
	}
	switch raw := strings.TrimSpace(q.Get("view")); raw {
	case "", ViewBike:
		view = ViewBike
	case ViewSeat:
		view = ViewSeat
	case ViewStem:
		view = ViewStem
	default:
		return false, "", &InputError{Field: "view", Err: fmt.Errorf("unknown diagram view %q", raw)}
	}
	return allForks, view, nil
}

// SagForks lists the suspension forks b's query evaluates, in the frame's fork
// order: the selected fork, or every one the frame offers when build fitting
// tries them all.
func (b Bike) SagForks() []catalog.ForkOption {
	offered := []catalog.ForkOption{b.ForkOption}
	if b.AllForkOptions && b.GripTarget != nil {
		offered = b.Frame.ForkOptions()
	}
	return slices.DeleteFunc(offered, func(opt catalog.ForkOption) bool { return !opt.Fork.Travel.IsSuspension() })
}

// SagPct returns the selected fork's seated sag, 0 for a rigid or basis fork.
func (b Bike) SagPct() float64 {
	return b.ForkSagPct[b.ForkID]
}

// sagFor returns the sag opt is placed at, failing for a suspension fork that
// has none.
func (b Bike) sagFor(opt catalog.ForkOption) (float64, error) {
	if !opt.Fork.Travel.IsSuspension() {
		return 0, nil
	}
	pct, ok := b.ForkSagPct[opt.ID()]
	if !ok {
		return 0, sagError(opt.ID(), "suspension fork %q needs a seated sag", opt.ID())
	}
	return pct, nil
}

// IsBasisFork reports whether b selects the chart basis fork.
func (b Bike) IsBasisFork() bool {
	return b.ForkID == BasisForkID
}

// FramePart constructs b's validated bare parts.Frame (published chart
// chainstay for the basis fork, max chainstay for physical forks).
func (b Bike) FramePart() (parts.Frame, error) {
	if b.IsBasisFork() {
		return b.Frame.ChartFrame(b.Size)
	}
	return b.Frame.InstalledFrame(b.Size)
}

// LowerCup returns b's lower headset cup specification.
func (b Bike) LowerCup() parts.LowerCupSetup {
	if b.IsBasisFork() {
		return b.Frame.BasisLowerCup
	}
	return parts.LowerCupSetup{
		Standard: b.ForkOption.LowerCup.Standard,
		StackMm:  b.Params.LowerCupMm,
	}
}

// Wheels returns b's wheel setup.
func (b Bike) Wheels() assembly.WheelSetup {
	return assembly.WheelSetup{RadiusMm: b.Params.WheelRadiusMm}
}

// RearBounds returns the legal seatpost insertion and saddle rail offset ranges
// for b's selected frame, seatpost, and saddle without requiring a valid fork.
func (b Bike) RearBounds() (insertion, railOffset bounds.BoundedRange, err error) {
	frame, err := b.FramePart()
	if err != nil {
		return bounds.BoundedRange{}, bounds.BoundedRange{}, err
	}
	postDoF, err := parts.MateSeatpost(frame.SeatTube(), b.Post.Part)
	if err != nil {
		return bounds.BoundedRange{}, bounds.BoundedRange{}, err
	}
	clampDoF, err := parts.OpenRailClamp(b.Post.Part.RailClamp(bounds.Dynamic), catalog.DefaultSaddle().Part)
	if err != nil {
		return bounds.BoundedRange{}, bounds.BoundedRange{}, err
	}
	return postDoF.AllowedInsertion(), clampDoF.AllowedRailOffset(), nil
}

// Assemble constructs and validates b's complete clamped *assembly.Build.
func (b Bike) Assemble() (*assembly.Build, error) {
	frame, err := b.FramePart()
	if err != nil {
		return nil, err
	}
	var fs *assembly.Frameset
	if b.IsBasisFork() {
		fs, err = assembly.MateFrameset(frame, b.Frame.BasisLowerCup, catalog.UpperHeadsetStackMm(), b.Frame.BasisFork, b.Wheels())
	} else {
		sagPct, sagErr := b.sagFor(b.ForkOption)
		if sagErr != nil {
			return nil, sagErr
		}
		fk, fkErr := b.ForkOption.PhysicalForkWithA2c(b.Params.ForkA2cMm, sagPct)
		if fkErr != nil {
			return nil, fkErr
		}
		fs, err = assembly.MateFrameset(frame, b.LowerCup(), catalog.UpperHeadsetStackMm(), fk, b.Wheels())
	}
	if err != nil {
		return nil, err
	}
	rear, err := assembly.OpenRearCockpit(fs, b.Post.Part, catalog.DefaultSaddle().Part, b.Params.RailPitchDeg)
	if err != nil {
		return nil, err
	}
	seated, err := rear.Clamp(b.Params.PostInsertMm, b.Params.RailOffsetMm)
	if err != nil {
		return nil, err
	}
	stem := b.stem.Part
	if b.stem.ID == "" {
		stem, err = parts.NewStem(catalog.DefaultStemClampHeightMm(), b.Params.StemLengthMm, b.Params.StemAngleDeg)
		if err != nil {
			return nil, err
		}
	}
	return seated.AttachFront(b.Params.SpacersMm, stem, b.Bar.Part)
}

// FitTarget returns copies of the bike's BRP and HandGrip targets.
func (b Bike) FitTarget() assembly.FitTarget {
	var t assembly.FitTarget
	if b.BrpTarget != nil {
		p := *b.BrpTarget
		t.BRP = &p
	}
	if b.GripTarget != nil {
		p := *b.GripTarget
		t.HandGrip = &p
	}
	return t
}

// ForkOptions enumerates the frame's physical fork configurations offered to
// build fitting, listed forks first, each once at its seated sag with its own
// cup. The sag is 0 for a rigid fork and for one the query does not evaluate.
func (b Bike) ForkOptions() []BikeForkOption {
	var out []BikeForkOption
	for _, opt := range b.Frame.ForkOptions() {
		out = append(out, BikeForkOption{ForkOption: opt, SagPct: b.ForkSagPct[opt.ID()], LowerCup: opt.LowerCup})
	}
	return out
}

// WithPlacement returns a copy of b whose numeric parameters match p.Settings.
func (b Bike) WithPlacement(p assembly.Placement) Bike {
	b.typicalCup = b.typicalCup && b.Params.LowerCupMm == p.Settings.LowerCupMm
	b.defaultRailPitch = p.Settings.RailPitchDeg == catalog.DefaultSaddle().Part.LevelRailPitchDeg()
	b.Params = paramsFromSettings(p.Settings)
	return b
}

// StemID reports the selected catalog stem's identity, or empty for manual dimensions.
func (b Bike) StemID() string {
	return b.stem.ID
}

// ManualStemURL preserves the current stem dimensions for manual editing.
func (b Bike) ManualStemURL() string {
	b.stem = fit.StemOption{}
	return b.URL()
}

// WithRankedPlacement replays the hardware and settings of an enumerated build.
func (b Bike) WithRankedPlacement(build fit.Build) (Bike, error) {
	stem, err := resolveFittedStem(build)
	if err != nil {
		return Bike{}, err
	}
	b = b.WithPlacement(build.Placement())
	b.stem = stem
	if forkIndex, hasFork := build.ForkOption(); hasFork {
		options := b.ForkOptions()
		if forkIndex < 0 || forkIndex >= len(options) {
			return Bike{}, fmt.Errorf("unknown fitted fork index %d", forkIndex)
		}
		fork := options[forkIndex]
		b.ForkID, b.ForkOption = fork.ForkOption.ID(), fork.ForkOption
		b.typicalCup = b.Params.LowerCupMm == fork.LowerCup.StackMm
	}
	return b, nil
}

func resolveFittedStem(build fit.Build) (fit.StemOption, error) {
	stem := build.Stem()
	catalogStem, ok := catalog.StemByID(stem.ID)
	if !ok {
		return fit.StemOption{}, fmt.Errorf("unknown fitted stem %q", stem.ID)
	}
	if catalogStem.Part != stem.Part {
		return fit.StemOption{}, fmt.Errorf("fitted stem %q has different dimensions from its catalog entry", stem.ID)
	}
	return stem, nil
}

// WithView returns a copy of b with View replaced.
func (b Bike) WithView(view string) Bike {
	b.View = view
	return b
}

// WithBasisFork returns a copy of b using the basis fork, lower cup, and
// published chainstay.
func (b Bike) WithBasisFork() Bike {
	b.ForkID = BasisForkID
	b.typicalCup = false
	b.ForkOption = catalog.ForkOption{}
	b.Params.ForkA2cMm = b.Frame.BasisFork.BasisA2cMm()
	b.Params.LowerCupMm = b.Frame.BasisLowerCup.StackMm
	return b
}

// WithoutTargets returns a copy of b with both fit targets cleared.
func (b Bike) WithoutTargets() Bike {
	b.BrpTarget = nil
	b.defaultBRP = false
	b.GripTarget = nil
	return b
}

// queryValues encodes b into /bike query values, omitting prev_* keys.
func (b Bike) queryValues() url.Values {
	p := b.Params
	v := url.Values{}
	v.Set("frame", b.Frame.ID)
	v.Set("size", b.Size.Name)
	v.Set("fork", b.ForkID)
	v.Set("post", b.Post.ID)
	v.Set("fork_a2c", FormatFloat(p.ForkA2cMm))
	if !b.typicalCup {
		v.Set("cup", FormatFloat(p.LowerCupMm))
	}
	for _, opt := range b.SagForks() {
		if pct, ok := b.ForkSagPct[opt.ID()]; ok {
			v.Add(SagKey, SagValue(opt.ID(), pct))
		}
	}
	v.Set("spacers", FormatFloat(p.SpacersMm))
	if b.stem.ID != "" {
		v.Set("stem", b.stem.ID)
	} else {
		v.Set("stem_length", FormatFloat(p.StemLengthMm))
		v.Set("stem_angle", FormatFloat(float64(p.StemAngleDeg)))
	}
	v.Set("post_insert", FormatFloat(p.PostInsertMm))
	v.Set("rail_offset", FormatFloat(p.RailOffsetMm))
	if !b.defaultRailPitch {
		v.Set("rail_pitch", FormatFloat(float64(p.RailPitchDeg)))
	}
	v.Set("view", b.View)
	if b.BrpTarget == nil {
		v.Set("brp", "off")
	} else if !b.defaultBRP {
		v.Set("brp_x", FormatFloat(b.BrpTarget.X()))
		v.Set("brp_y", FormatFloat(b.BrpTarget.Y()))
	}
	if b.GripTarget != nil {
		v.Set("grip_x", FormatFloat(b.GripTarget.X()))
		v.Set("grip_y", FormatFloat(b.GripTarget.Y()))
	} else {
		v.Set("grip", "off")
	}
	SetGripOval(v, b.GripOval)
	if b.AllForkOptions {
		v.Set("fork_options", ForkOptionsAll)
	}
	return v
}

// URL encodes the bike as a lossless /bike URL. It never emits prev_* keys.
func (b Bike) URL() string {
	return "/bike?" + b.queryValues().Encode()
}

// BasisFrameset places b's size on its published chart frame with the chart's
// basis fork and lower cup, for the basis readouts and ΔPitch.
func (b Bike) BasisFrameset() (assembly.FramesetPlacement, error) {
	chartFrame, err := b.Frame.ChartFrame(b.Size)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	fs, err := assembly.MateFrameset(chartFrame, b.Frame.BasisLowerCup, catalog.UpperHeadsetStackMm(), b.Frame.BasisFork, b.Wheels())
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	return fs.Place(bounds.Dynamic), nil
}

// Evaluate assembles and places the bike and, when targets are set, fits its
// saddle and evaluates candidate cockpit builds.
func (b Bike) Evaluate(limit int) (BikeResult, error) {
	build, err := b.Assemble()
	if err != nil {
		return BikeResult{}, err
	}
	placement := build.Place(bounds.Dynamic)
	res := BikeResult{
		FrameID:        b.Frame.ID,
		Size:           b.Size.Name,
		ForkID:         b.ForkID,
		PostID:         b.Post.ID,
		StemID:         b.stem.ID,
		AssumedInputs:  b.placementAssumptions(),
		AllForkOptions: b.AllForkOptions,
		Placement:      placement,
	}
	if b.BrpTarget == nil && b.GripTarget == nil {
		return res, nil
	}
	target := b.FitTarget()
	saddle := build.Saddle()
	oval := b.GripOval
	rearDoF, err := assembly.OpenRearCockpit(build.SeatedFrameset().Frameset(), b.Post.Part, saddle, saddle.LevelRailPitchDeg())
	if err != nil {
		return BikeResult{}, err
	}

	var fittedRear *fit.RearSetup
	if target.BRP != nil {
		solved, err := fit.FitRear(rearDoF, *target.BRP)
		if err != nil {
			return BikeResult{}, err
		}
		fittedRear = &solved
		fittedBuild, err := solved.Seated().AttachFront(placement.Settings.SpacersMm, build.Stem(), build.Handlebar())
		if err != nil {
			return BikeResult{}, err
		}
		res.SaddleFit = newSaddleFit(solved, fittedBuild.Place(bounds.Dynamic))
		res.SaddleFit.assumptions = appendBRPTargetAssumptions(b.placementAssumptions(), b.defaultBRP && target.BRP != nil)
		if !b.defaultRailPitch {
			res.SaddleFit.assumptions = append(res.SaddleFit.assumptions, catalog.SaddlePitchAssumptions()...)
		}
	}

	submittedFit, err := fit.EvaluateSubmitted(build, target, oval, fittedRear)
	if err != nil {
		return BikeResult{}, err
	}
	res.Fit = &BikeFit{SubmittedFit: submittedFit, AssumedInputs: appendBRPTargetAssumptions(nil, b.defaultBRP && target.BRP != nil)}

	if target.HandGrip != nil {
		frontOpts := fit.FrontOptions{
			Stems:        catalog.StemOptions(),
			SpacerStepMm: catalog.SpacerStepMm,
			Handlebar:    b.Bar.Part,
		}

		var (
			offeredForks []BikeForkOption
			ranking      fit.Ranking
		)
		if !b.AllForkOptions {
			var rear fit.RearSetup
			if fittedRear != nil {
				rear = *fittedRear
			} else {
				rear, err = b.openRearSetup(rearDoF, nil)
				if err != nil {
					return BikeResult{}, err
				}
			}
			ranking, err = fit.FitFrontBuilds(rear, *target.HandGrip, oval, frontOpts, limit)
			if err != nil {
				return BikeResult{}, err
			}
		} else {
			offeredForks = b.ForkOptions()
			// Installed physical forks use the sliding-dropout max chainstay
			// even when the submitted bike is on the basis fork.
			installedFrame, err := b.Frame.InstalledFrame(b.Size)
			if err != nil {
				return BikeResult{}, err
			}
			ranking, err = b.fitAcrossForks(installedFrame, offeredForks, saddle, target, oval, frontOpts, limit)
			if err != nil {
				return BikeResult{}, err
			}
		}

		rows := make([]BikeBuild, len(ranking.Builds))
		for i, c := range ranking.Builds {
			row := BikeBuild{Build: c, ForkID: b.ForkID}
			var offeredCup *parts.LowerCupSetup
			if forkIndex, hasFork := c.ForkOption(); hasFork {
				if forkIndex < 0 || forkIndex >= len(offeredForks) {
					return BikeResult{}, fmt.Errorf("fork option index %d out of range [0, %d)", forkIndex, len(offeredForks))
				}
				row.ForkID = offeredForks[forkIndex].ForkOption.ID()
				offeredCup = &offeredForks[forkIndex].LowerCup
			}
			row.AssumedInputs = append(b.fittedAssumptions(offeredCup), catalog.StemAssumptions(c.StemID())...)
			rows[i] = row
		}
		res.Builds = &BikeBuildRanking{Evaluated: ranking.Evaluated, Builds: rows}
	}
	return res, nil
}

// openRearSetup levels the saddle for an automatic fit on rearDoF. A grip-only
// fit retains the submitted insertion and rail offset.
func (b Bike) openRearSetup(rearDoF *assembly.RearCockpitDoF, brpTarget *pose.Point) (fit.RearSetup, error) {
	if brpTarget != nil {
		return fit.FitRear(rearDoF, *brpTarget)
	}
	seated, err := rearDoF.Clamp(b.Params.PostInsertMm, b.Params.RailOffsetMm)
	if err != nil {
		return fit.RearSetup{}, err
	}
	return fit.FixedRear(seated), nil
}

func (b Bike) fitAcrossForks(
	installedFrame parts.Frame,
	offeredForks []BikeForkOption,
	saddle parts.Saddle,
	target assembly.FitTarget,
	oval fit.GripOval,
	frontOpts fit.FrontOptions,
	limit int,
) (fit.Ranking, error) {
	if limit < 1 {
		return fit.Ranking{}, fmt.Errorf("build fitting needs a positive build limit, got %d", limit)
	}
	best := make([]fit.Build, 0, min(limit, 16))
	evaluated := 0
	for fi, o := range offeredForks {
		sagPct, err := b.sagFor(o.ForkOption)
		if err != nil {
			return fit.Ranking{}, err
		}
		fk, err := o.ForkOption.PhysicalFork(sagPct)
		if err != nil {
			return fit.Ranking{}, err
		}
		fs, err := assembly.MateFrameset(installedFrame, o.LowerCup, catalog.UpperHeadsetStackMm(), fk, b.Wheels())
		if err != nil {
			return fit.Ranking{}, err
		}
		rearDoF, err := assembly.OpenRearCockpit(fs, b.Post.Part, saddle, saddle.LevelRailPitchDeg())
		if err != nil {
			return fit.Ranking{}, err
		}
		rear, err := b.openRearSetup(rearDoF, target.BRP)
		if err != nil {
			return fit.Ranking{}, err
		}
		sub, err := fit.FitFrontBuilds(rear, *target.HandGrip, oval, frontOpts, limit)
		if err != nil {
			return fit.Ranking{}, err
		}
		evaluated += sub.Evaluated
		for _, cand := range sub.Builds {
			best = fit.InsertRankedBuild(best, cand.WithForkOption(fi), limit)
		}
	}
	return fit.Ranking{Builds: best, Evaluated: evaluated}, nil
}
