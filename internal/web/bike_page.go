// HTTP handler, URL decoding, and template view construction for the
// single-bike inspector (/bike).

package web

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

// BikePage is a /bike URL: the query, and how the page shows it. The query's
// fields keep their dotted paths, and the view's are under view.*, so one URL
// carries both while the CLI and query files see only the query.
type BikePage struct {
	Query query.Bike
	View  BikeView
}

// BikeView holds how the page shows the query.
type BikeView struct {
	// Diagram is the diagram's framing: bike, seat, or stem. Unset, it is
	// bike.
	Diagram document.Optional[string] `json:"diagram"`
}

// bikePageView is the view section of a /bike URL, named as the URL names it.
type bikePageView struct {
	View BikeView `json:"view"`
}

const viewPrefix = "view."

// values encodes p as one dotted key per leaf.
func (p BikePage) values() url.Values {
	out := document.Flatten(p.Query)
	maps.Copy(out, document.Flatten(bikePageView{View: p.View}))
	return out
}

// URL is p's /bike URL.
func (p BikePage) URL() string { return bikeURL(p.values()) }

func bikeURL(values url.Values) string { return "/bike?" + values.Encode() }

// diagram returns the diagram framing p shows.
func (p BikePage) diagram() diagramView {
	if name, set := p.View.Diagram.Get(); set {
		return diagramView(name)
	}
	return diagramViewBike
}

// decodeBikePage reads a /bike URL query. It returns the page with each
// rejected field unset, or at its zero value when it is required, and every
// rejection.
func decodeBikePage(q url.Values) (BikePage, document.Errors) {
	queryValues, viewValues := url.Values{}, url.Values{}
	for key, values := range q {
		if strings.HasPrefix(key, viewPrefix) {
			viewValues[key] = values
		} else {
			queryValues[key] = values
		}
	}
	var page BikePage
	var errs document.Errors
	decode := func(values url.Values, dst any) {
		tree, err := document.Unflatten(values)
		if fieldErrs, ok := errors.AsType[document.Errors](err); ok {
			// Drop the keys with no place in the tree and read the rest.
			errs = append(errs, fieldErrs...)
			values = maps.Clone(values)
			for _, fieldErr := range fieldErrs {
				delete(values, fieldErr.Path)
			}
			tree, err = document.Unflatten(values)
		}
		if err != nil {
			panic(fmt.Sprintf("web: dotted query left unreadable after dropping its rejected keys: %v", err))
		}
		if fieldErrs, ok := errors.AsType[document.Errors](document.Decode(tree, dst)); ok {
			errs = append(errs, fieldErrs...)
		}
	}
	decode(queryValues, &page.Query)
	var view bikePageView
	decode(viewValues, &view)
	page.View = view.View
	if name, set := page.View.Diagram.Get(); set && !slices.Contains(diagramViews, diagramView(name)) {
		errs = append(errs, &document.FieldError{Path: viewPrefix + "diagram", Raw: name, Err: fmt.Errorf("unknown diagram view %q", name)})
		page.View.Diagram = document.Optional[string]{}
	}
	return page, errs
}

func handleBikeWorkbench(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/bike" {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	page, errs := decodeBikePage(q)
	resolved, err := page.Query.Resolve()
	if err != nil {
		resolveErrs, ok := errors.AsType[document.Errors](err)
		if !ok {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// A field the decoder rejected is resolved at its zero value, so its
		// resolution error repeats the rejection. A rejected coordinate leaves
		// its target unset, so the hands error that follows from the missing
		// target repeats it too.
		rejected := errs.Paths()
		targetRejected := slices.ContainsFunc(slices.Collect(maps.Keys(rejected)), func(path string) bool {
			return strings.HasPrefix(path, "target.brp.") || strings.HasPrefix(path, "target.grip.")
		})
		for _, fieldErr := range resolveErrs {
			followsFromTarget := targetRejected && (fieldErr.Path == "target.hands" || fieldErr.Path == "target.brp")
			if !rejected[fieldErr.Path] && !followsFromTarget {
				errs = append(errs, fieldErr)
			}
		}
	}
	if len(errs) > 0 {
		renderBikeError(w, q, page, resolved, errs.Err())
		return
	}
	result, err := resolved.Evaluate(query.RankedBuildLimit)
	if err != nil {
		renderBikeError(w, q, page, resolved, err)
		return
	}
	basis, err := resolved.BasisFrameset()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	view := buildBikeView(q, page, resolved, result, basis)
	if resolved.BrpTarget != nil || resolved.GripTarget != nil {
		view.Fitting, err = buildFittingView(page, resolved, result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	renderBikeTemplate(w, http.StatusOK, view)
}

// renderBikeError renders the controls with a 400 and no result. cause names
// the rejected fields when it is a document.Errors; each one echoes the text
// submitted for it.
func renderBikeError(w http.ResponseWriter, q url.Values, page BikePage, resolved query.ResolvedBike, cause error) {
	rejected, _ := errors.AsType[document.Errors](cause)
	view := controlsView(q, page, resolved, rejected)
	view.PageTitle = "Error — " + view.BikeName + " — bikegeo"
	view.ErrorMessage = cause.Error()
	renderBikeTemplate(w, http.StatusBadRequest, view)
}

const basisForkName = "Chart Basis Fork"

func makeForkOption(opt catalog.ForkOption, selected bool) selectOption {
	if !opt.Fork.Travel.IsSuspension() {
		return selectOption{
			Value:    opt.ID(),
			Label:    fmt.Sprintf("%s (Rigid, %s mm A2C / %s mm rake)", opt.Fork.Name, formatTrimmedFloat(opt.Variant.StaticA2cMm), formatTrimmedFloat(opt.Variant.RakeMm)),
			Selected: selected,
		}
	}
	return selectOption{
		Value:    opt.ID(),
		Label:    fmt.Sprintf("%s (%.0f mm travel, %s mm A2C / %s mm rake)", opt.Fork.Name, opt.Fork.Travel.Mm(), formatTrimmedFloat(opt.Variant.StaticA2cMm), formatTrimmedFloat(opt.Variant.RakeMm)),
		Selected: selected,
	}
}

func makeBasisForkOption(frame catalog.Frame, selected bool) selectOption {
	return selectOption{
		Value: query.BasisForkID,
		Label: fmt.Sprintf("%s (%.0f mm A2C / %.0f mm rake, %.0f mm cup)",
			basisForkName, frame.BasisFork.BasisA2cMm(), frame.BasisFork.RakeMm(), frame.BasisLowerCup.StackMm),
		Selected: selected,
	}
}

// formatTrimmedFloat formats v with at most two decimals and no trailing zeros.
func formatTrimmedFloat(v float64) string {
	s := strings.TrimSuffix(strings.TrimRight(strconv.FormatFloat(v, 'f', 2, 64), "0"), ".")
	if s == "" || s == "-0" || s == "-" {
		return "0"
	}
	return s
}

// forkCellName names a fork configuration in a ranked build row, appending
// ", N% sag" for suspension forks and "(<EffectiveA2C>/<Rake>)" at the end.
func forkCellName(modelName string, isSuspension bool, sagPct, effectiveA2cMm, rakeMm float64) string {
	dims := fmt.Sprintf("(%s/%s)", formatTrimmedFloat(effectiveA2cMm), formatTrimmedFloat(rakeMm))
	if !isSuspension {
		return fmt.Sprintf("%s %s", modelName, dims)
	}
	return fmt.Sprintf("%s, %.0f%% sag %s", modelName, sagPct, dims)
}

// forkInfo resolves a build's fork model name (without A2C/rake) and whether
// it is a suspension fork on b's frame.
func forkInfo(b query.ResolvedBike, id string) (modelName string, isSuspension bool) {
	if id == query.BasisForkID {
		return basisForkName, false
	}
	for _, opt := range b.Frame.ForkOptions() {
		if opt.ID() == id {
			return opt.Fork.Name, opt.Fork.Travel.IsSuspension()
		}
	}
	return id, false
}

// bikeFormValues are the /bike form's inputs.
type bikeFormValues struct {
	Diagram         string
	ForkA2c         formField
	Cup             formField
	SagInputs       []sagInput
	Spacers         formField
	PostInsert      formField
	RailOffset      formField
	RailPitch       formField
	BrpX            formField
	BrpY            formField
	GripX           formField
	GripY           formField
	GripOvalMinor   formField
	GripOvalMajor   formField
	GripOvalHeading formField
}

// bikeForm describes the inputs of a page's form. A field shows the text the
// request gave it, a rejected one its raw text, and an unset one is empty
// with its resolved value as the placeholder. A field keeps its text even
// when a field beside it is rejected, such as one coordinate of a
// half-entered target. q is the request's own query.
func bikeForm(q url.Values, page BikePage, resolved query.ResolvedBike, rejected document.Errors, forkOK bool) bikeFormValues {
	values := newFormValues(q, rejected, document.Flatten(resolved.Completed))
	field := func(path string, resettable bool) formField {
		f := values.field(path)
		if resettable && q.Get(path) != "" {
			without := maps.Clone(q)
			delete(without, path)
			f.ResetURL = bikeURL(without)
		}
		return f
	}
	return bikeFormValues{
		Diagram:         enteredValues(page, rejected).Get(viewPrefix + "diagram"),
		ForkA2c:         field("build.fork_a2c_mm", true),
		Cup:             field("build.lower_cup_mm", true),
		SagInputs:       bikeSagInputs(resolved, forkOK, values),
		Spacers:         field("build.spacers_mm", false),
		PostInsert:      field("build.post_insert_mm", true),
		RailOffset:      field("build.rail_offset_mm", true),
		RailPitch:       field("build.rail_pitch_deg", true),
		BrpX:            field("target.brp.x_mm", false),
		BrpY:            field("target.brp.y_mm", false),
		GripX:           field("target.grip.x_mm", false),
		GripY:           field("target.grip.y_mm", false),
		GripOvalMinor:   field("settings.grip_oval.semi_minor_mm", false),
		GripOvalMajor:   field("settings.grip_oval.semi_major_mm", false),
		GripOvalHeading: field("settings.grip_oval.major_axis_heading_deg", false),
	}
}

// enteredValues returns page's dotted values without its rejected fields, so
// a rejected field is unset.
func enteredValues(page BikePage, rejected document.Errors) url.Values {
	values := page.values()
	for _, fieldErr := range rejected {
		delete(values, fieldErr.Path)
	}
	return values
}

// selectedChoice is what a part choice's <select> shows: the value entered,
// or, for a rejected or missing choice, none, with the raw text echoed.
type selectedChoice struct {
	Value    string
	Rejected bool
	Raw      string
}

func choice(page url.Values, path string, rejected document.Errors) selectedChoice {
	for _, fieldErr := range rejected {
		if fieldErr.Path == path {
			return selectedChoice{Rejected: true, Raw: fieldErr.Raw}
		}
	}
	return selectedChoice{Value: page.Get(path)}
}

// leadingOption is a rejected choice's first, selected option. Its value is
// blank, so submitting the form unchanged leaves the choice missing rather
// than resubmitting the rejected text.
func (c selectedChoice) leadingOption() []selectOption {
	if !c.Rejected {
		return nil
	}
	label := "Choose one"
	if c.Raw != "" {
		label = "Invalid: " + c.Raw
	}
	return []selectOption{{Value: "", Label: label, Selected: true, Invalid: true}}
}

func buildBikeFrameOptions(c selectedChoice) []selectOption {
	frames := catalog.Frames()
	opts := append(make([]selectOption, 0, len(frames)+1), c.leadingOption()...)
	for _, f := range frames {
		opts = append(opts, selectOption{
			Value:    f.ID,
			Label:    fmt.Sprintf("%s %s (%d)", f.Manufacturer, f.Model, f.Year),
			Selected: f.ID == c.Value,
		})
	}
	return opts
}

func buildBikeSizeOptions(f catalog.Frame, c selectedChoice) []selectOption {
	opts := append(make([]selectOption, 0, len(f.Sizes)+1), c.leadingOption()...)
	for _, sz := range f.Sizes {
		opts = append(opts, selectOption{Value: sz.Name, Label: sz.Name, Selected: sz.Name == c.Value})
	}
	return opts
}

func buildStemOptions(c selectedChoice) []selectOption {
	stems := catalog.StemOptions()
	opts := append(make([]selectOption, 0, len(stems)+1), c.leadingOption()...)
	for _, stem := range stems {
		opts = append(opts, selectOption{
			Value:    stem.ID,
			Label:    fmt.Sprintf("%s mm, %+g°", formatTrimmedFloat(stem.Part.LengthMm()), float64(stem.Part.AngleDeg())),
			Selected: stem.ID == c.Value,
		})
	}
	return opts
}

func buildForkOptionModes(c selectedChoice, allLabel string) []selectOption {
	return append(c.leadingOption(),
		selectOption{Value: query.ForkOptionsSelected, Label: "Selected fork only", Selected: c.Value == query.ForkOptionsSelected},
		selectOption{Value: query.ForkOptionsAll, Label: allLabel, Selected: c.Value == query.ForkOptionsAll},
	)
}

// buildHandsModes lists the target.hands options. With noneAllowed, a leading
// blank option leaves the hands unset, which a bike without a grip target
// needs.
func buildHandsModes(c selectedChoice, noneAllowed bool) []selectOption {
	opts := c.leadingOption()
	if noneAllowed {
		opts = append(opts, selectOption{Value: "", Label: "None (no grip target)", Selected: !c.Rejected && c.Value == ""})
	}
	return append(opts,
		selectOption{Value: query.HandsCoupled, Label: "Coupled to saddle", Selected: c.Value == query.HandsCoupled},
		selectOption{Value: query.HandsFixed, Label: "Fixed", Selected: c.Value == query.HandsFixed},
	)
}

// controlsView fills the parts of bikeView the controls form needs: the
// selects, bounds, notes, links, and form values. It is shared by the build
// page and the error pages. resolved holds the parts that resolved; rejected
// names the fields that did not.
func controlsView(q url.Values, page BikePage, resolved query.ResolvedBike, rejected document.Errors) bikeView {
	paths := rejected.Paths()
	frameOK := !paths["frame"] && resolved.Frame.ID != ""
	sizeOK := frameOK && !paths["size"]
	forkOK := frameOK && !paths["build.fork"]
	postOK := !paths["build.seatpost"]
	entered := enteredValues(page, rejected)

	forkChoice := choice(entered, "build.fork", rejected)
	var listedForks, otherForks, basisForks []selectOption
	forkLeading := forkChoice.leadingOption()
	if frameOK {
		for _, opt := range resolved.Frame.ForkOptions() {
			so := makeForkOption(opt, opt.ID() == forkChoice.Value)
			if resolved.Frame.IsListedFork(opt.Fork.ID) {
				listedForks = append(listedForks, so)
			} else {
				otherForks = append(otherForks, so)
			}
		}
		basisForks = []selectOption{makeBasisForkOption(resolved.Frame, forkChoice.Value == query.BasisForkID)}
	}
	var sizeOptions []selectOption
	if frameOK {
		sizeOptions = buildBikeSizeOptions(resolved.Frame, choice(entered, "size", rejected))
	} else {
		sizeOptions = choice(entered, "size", rejected).leadingOption()
	}

	v := bikeView{
		Form:              bikeForm(q, page, resolved, rejected, forkOK),
		MaxSpacersMm:      parts.DefaultMaxSpacersMm,
		CompareURL:        query.CompareEntryURL(),
		BikeURL:           query.BikeEntryURL(),
		DefaultsURL:       BikePage{Query: query.StartBike(), View: page.View}.URL(),
		BikeName:          "Invalid bike",
		FrameOptions:      buildBikeFrameOptions(choice(entered, "frame", rejected)),
		SizeOptions:       sizeOptions,
		ForkLeading:       forkLeading,
		ListedForkOptions: listedForks,
		OtherForkOptions:  otherForks,
		BasisForkOptions:  basisForks,
		PostSelectOptions: buildPostSelectOptions(choice(entered, "build.seatpost", rejected)),
		StemOptions:       buildStemOptions(choice(entered, "build.stem", rejected)),
		ForkOptionModes:   buildForkOptionModes(choice(entered, "settings.fork_options", rejected), "All fork setups"),
		HandsModes:        buildHandsModes(choice(entered, "target.hands", rejected), true),
		Invalid:           paths,
		CupLabel:          "Lower Cup (mm)",
	}
	basis := maps.Clone(entered)
	basis.Set("build.fork", query.BasisForkID)
	basis.Del("build.fork_a2c_mm")
	basis.Del("build.lower_cup_mm")
	v.BasisForkURL = bikeURL(basis)
	targetKeys := []string{"target.brp.x_mm", "target.brp.y_mm", "target.grip.x_mm", "target.grip.y_mm", "target.hands"}
	if slices.ContainsFunc(targetKeys, entered.Has) {
		cleared := maps.Clone(entered)
		for _, key := range targetKeys {
			cleared.Del(key)
		}
		v.ClearTargetsURL = bikeURL(cleared)
	}
	if frameOK {
		f := resolved.Frame
		v.BasisFork = f.BasisFork
		v.BasisLowerCupMm = f.BasisLowerCup.StackMm
		v.ForkOptionModes = buildForkOptionModes(choice(entered, "settings.fork_options", rejected), fmt.Sprintf("All %d fork setups", len(f.ForkOptions())))
	}
	if sizeOK {
		v.BikeName = fmt.Sprintf("%s %s (%d, Size %s)", resolved.Frame.Manufacturer, resolved.Frame.Model, resolved.Frame.Year, resolved.Size.Name)
		v.PublishedWheelbaseMm = resolved.Size.PublishedWheelbaseMm
		v.SlidingDropoutsNote = slidingDropoutsNote(resolved, forkOK)
	}
	if forkOK {
		v.IsBasisFork = resolved.IsBasisFork()
		v.CupLabel = lowerCupLabel(resolved.LowerCup().Standard)
		if sizeOK {
			v.BasisForkNote = basisForkNote(resolved)
		}
	}
	if postOK {
		v.PostTotalLengthMm = resolved.Post.TotalLengthMm()
		v.PostSetbackMm = resolved.Post.SetbackMm()
		v.PostClampLengthMm = resolved.Post.RailClampLengthMm()
		if sizeOK && forkOK {
			if insBounds, railBounds, err := resolved.RearBounds(); err == nil {
				v.HasRearBounds = true
				v.MinPostInsertionMm, v.MaxPostInsertionMm = insBounds.Min(), insBounds.Max()
				v.MinRailOffsetMm, v.MaxRailOffsetMm = railBounds.Min(), railBounds.Max()
			}
		}
	}
	return v
}

// bikeSagInputs makes one input for each fork the query evaluates and for
// each rejected sag, so a rejected value can be corrected or cleared. A sag
// for a fork the query does not evaluate is unused and gets no input. forkOK
// reports whether the fork resolved, so the evaluated forks are known.
func bikeSagInputs(resolved query.ResolvedBike, forkOK bool, values formValues) []sagInput {
	var inputs []sagInput
	shown := map[string]bool{}
	add := func(id, label string) {
		path := bikeSagPath(id)
		if shown[path] {
			return
		}
		shown[path] = true
		inputs = append(inputs, sagInput{ForkID: id, Label: label, formField: values.field(path)})
	}
	if forkOK {
		for _, fork := range resolved.SagForks() {
			add(fork.ID(), sagInputLabel(fork))
		}
	}
	for _, path := range values.rejectedPaths() {
		if id, ok := strings.CutPrefix(path, "settings.sag_pct."); ok {
			add(id, id)
		}
	}
	return inputs
}

// bikeSagPath is the dotted path of a fork's sag in a /bike query.
func bikeSagPath(forkID string) string { return "settings.sag_pct." + forkID }

func basisForkNote(b query.ResolvedBike) string {
	if !b.IsBasisFork() {
		return ""
	}
	basisCup := b.Frame.BasisLowerCup
	physCup := b.Frame.InstalledDims(b.Size).DefaultLowerCup
	if basisCup.Standard == parts.LowerCupBareHeadTube {
		return fmt.Sprintf(
			"Chart Basis Fork: the published frame chart omits the lower headset cup (%s, %s mm), and these chart fields are locked. Physical fork pairings default to %s (%s mm) — switch to an installed fork to explore cup or sag changes.",
			lowerCupStandardName(basisCup.Standard), query.FormatFloat(basisCup.StackMm),
			lowerCupStandardName(physCup.Standard), query.FormatFloat(physCup.StackMm),
		)
	}
	return fmt.Sprintf(
		"Chart Basis Fork: chart A2C, lower cup (%s, %s mm), and 0%% sag are locked. Physical fork pairings default to %s (%s mm) — switch to an installed fork to explore cup or sag changes.",
		lowerCupStandardName(basisCup.Standard), query.FormatFloat(basisCup.StackMm),
		lowerCupStandardName(physCup.Standard), query.FormatFloat(physCup.StackMm),
	)
}

// slidingDropoutsNote explains which chainstay a sliding-dropout frame is
// evaluated at; empty for fixed dropouts. forkOK reports whether b's fork
// resolved.
func slidingDropoutsNote(b query.ResolvedBike, forkOK bool) string {
	maxCs := b.Frame.MaxChainstayMm
	if maxCs <= 0 {
		return ""
	}
	published := b.Size.ChartDims.ChainstayMm
	switch {
	case forkOK && b.IsBasisFork() && maxCs != published:
		return fmt.Sprintf("Chart Basis Fork uses published chainstay (%.0f mm); installed physical forks evaluate sliding dropouts at max chainstay (%.0f mm).", published, maxCs)
	case maxCs != published:
		return fmt.Sprintf("Sliding dropouts evaluated at max chainstay (%.0f mm; published chart %.0f mm).", maxCs, published)
	default:
		return fmt.Sprintf("Sliding dropouts evaluated at max chainstay (%.0f mm, matching published chart).", maxCs)
	}
}

// buildFittingView presents the saddle fitting, HandGrip target summary, and
// candidate cockpit builds of an evaluated bike.
func buildFittingView(page BikePage, parsed query.ResolvedBike, res query.BikeResult) (*bikeFittingView, error) {
	bike := res.Placement
	fv := &bikeFittingView{}
	levelPitch := catalog.DefaultSaddle().Part.LevelRailPitchDeg()
	if levelPitch != bike.Settings.RailPitchDeg {
		fv.FittedRailPitch = query.FormatFloat(float64(levelPitch))
	}
	if res.Fit != nil {
		statusClass, statusLabel := submittedFitStatusPresentation(res.Fit.Status())
		gripR, hasGrip := res.Fit.GripR()
		fv.Submitted = &submittedFitView{
			Status:      res.Fit.Status(),
			StatusClass: statusClass,
			StatusLabel: statusLabel,
			HasGrip:     hasGrip,
			GripR:       gripR,
		}
	}
	if res.SaddleFit != nil {
		fitPlacement := res.SaddleFit.Placement()
		fitted := fitPlacement.Settings
		brp := res.SaddleFit.BRPTarget()
		railLimit := bike.Bounds.SaddleRailOffset.Max
		miss := bike.Saddle.BRP.Origin().OffsetTo(brp)
		limitedBy, _ := res.SaddleFit.LimitedBy()
		fv.Saddle = &saddleFittingView{
			TargetX: cleanZero(brp.X(), 0.05), TargetY: cleanZero(brp.Y(), 0.05),
			MissX: cleanZero(miss.X(), 0.05), MissY: cleanZero(miss.Y(), 0.05), MissMm: miss.Norm(),
			InsertionMm:          fitted.PostInsertMm,
			PostInsertionWarning: postInsertionWarning(fitPlacement.Bounds.SeatpostInsertion),
			SaddleRailWarning:    saddleRailWarning(fitPlacement.Bounds.SaddleRailOffset),
			RailOffsetMm:         cleanZero(fitted.RailOffsetMm, 0.05),
			RailLimitMm:          railLimit,
			LimitedBy:            limitedBy,
		}
		for _, input := range res.SaddleFit.AssumedInputs() {
			if !slices.Contains(res.AssumedInputs, input) {
				fv.Saddle.AdditionalAssumedInputs = append(fv.Saddle.AdditionalAssumedInputs, input)
			}
		}
		applied, err := parsed.WithPlacement(fitPlacement)
		if err != nil {
			return nil, err
		}
		fv.ApplyURL = BikePage{Query: applied, View: page.View}.URL()
	}
	if res.Fit != nil {
		if entered, ok := res.Fit.EnteredGripTarget(); ok {
			coupled, _ := res.Fit.GripTarget()
			miss, _ := res.Fit.GripMiss()
			gripR, _ := res.Fit.GripR()
			// Ranked cockpit builds aim at the target coupled to the fitted saddle
			// (or the entered target unchanged when BRP fitting is off).
			fittedTarget := entered
			if res.SaddleFit != nil {
				fittedTarget = parsed.FitTarget().Hands.GripTarget(res.SaddleFit.Placement().Saddle.BRP.Origin())
			}
			fv.Cockpit = &cockpitFittingView{
				TargetX: cleanZero(entered.X(), 0.05), TargetY: cleanZero(entered.Y(), 0.05),
				GripR:         gripR,
				ShiftNote:     gripShiftNote(entered, coupled),
				FittedTargetX: cleanZero(fittedTarget.X(), 0.05), FittedTargetY: cleanZero(fittedTarget.Y(), 0.05),
				MissX: cleanZero(miss.X(), 0.05), MissY: cleanZero(miss.Y(), 0.05), MissMm: miss.Norm(),
			}
		}
	}
	if res.Builds != nil {
		var err error
		fv.Builds, err = makeBuildRankingView(page, parsed, *res.Builds)
		if err != nil {
			return nil, err
		}
	}
	return fv, nil
}

// makeBuildRankingView presents the candidate cockpit builds of an evaluated bike.
func makeBuildRankingView(page BikePage, parsed query.ResolvedBike, ranking query.BikeBuildRanking) (*buildRankingView, error) {
	hasBrp := parsed.BrpTarget != nil
	view := &buildRankingView{
		AllForks:     parsed.AllForkOptions,
		HasBrp:       hasBrp,
		PartsText:    buildPartsText(parsed.AllForkOptions),
		Evaluated:    ranking.Evaluated,
		StatusLegend: fitStatusLegend(parsed.GripOval),
		Rows:         make([]candidateBuildView, 0, len(ranking.Builds)),
	}
	for i, c := range ranking.Builds {
		placement := c.Placement()
		settings := placement.Settings
		applied, err := parsed.WithRankedPlacement(c.Build)
		if err != nil {
			return nil, err
		}
		forkName, isSusp := forkInfo(parsed, c.ForkID)
		forkLabel := forkCellName(forkName, isSusp, settings.SagPct, placement.Frameset.EffectiveA2cMm, placement.Frameset.ForkRakeMm)
		statusClass, statusLabel := fitStatusPresentation(c.Status())
		gripMiss := c.GripMiss()
		rowHasBrp := c.HasBRPTarget()
		var brpMissX, brpMissY float64
		if brpMiss, hasMiss := c.BRPMiss(); hasMiss {
			brpMissX = cleanZero(brpMiss.X(), 0.05)
			brpMissY = cleanZero(brpMiss.Y(), 0.05)
		}
		view.Rows = append(view.Rows, candidateBuildView{
			AssumedInputs:  c.AssumedInputs,
			Rank:           i + 1,
			Status:         c.Status(),
			StatusClass:    statusClass,
			StatusLabel:    statusLabel,
			ForkName:       forkLabel,
			StemLengthMm:   settings.StemLengthMm,
			SpacersMm:      settings.SpacersMm,
			StemAngleDeg:   pose.Deg(cleanZero(float64(settings.StemAngleDeg), 0.5)),
			GripMissMm:     gripMiss.Norm(),
			GripMissXMm:    cleanZero(gripMiss.X(), 0.05),
			GripMissYMm:    cleanZero(gripMiss.Y(), 0.05),
			GripR:          c.GripR(),
			HasBrp:         rowHasBrp,
			BrpMissXMm:     brpMissX,
			BrpMissYMm:     brpMissY,
			ApplyURL:       BikePage{Query: applied, View: page.View}.URL(),
			ApplyAriaLabel: fmt.Sprintf("Apply rank %d build: %.0f mm %+.0f° stem, %.0f mm spacers, %s", i+1, settings.StemLengthMm, cleanZero(float64(settings.StemAngleDeg), 0.5), settings.SpacersMm, forkLabel),
		})
	}
	return view, nil
}
