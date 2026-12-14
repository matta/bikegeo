// HTTP handler, form state echoing, and template view construction for the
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

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

// frameSelectOption is one entry of the frame <select>.
type frameSelectOption struct {
	ID    string
	Label string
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
	sagPct := opt.Fork.EffectiveSeatedSagPct()
	fk, err := opt.PhysicalFork(sagPct)
	if err != nil {
		panic(fmt.Sprintf("web: catalog fork %s at %v%% sag: %v", opt.ID(), sagPct, err))
	}
	dynamicA2cMm := fk.AxleInFork(bounds.Dynamic).X()
	return selectOption{
		Value:    opt.ID(),
		Label:    fmt.Sprintf("%s (%.0f mm travel, %s%% sag, %s mm dynamic A2C / %s mm rake)", opt.Fork.Name, opt.Fork.Travel.Mm(), formatTrimmedFloat(sagPct), formatTrimmedFloat(dynamicA2cMm), formatTrimmedFloat(opt.Variant.RakeMm)),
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
func forkInfo(b query.Bike, id string) (modelName string, isSuspension bool) {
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

type bikeFormValues struct {
	View            string
	Frame           string
	Size            string
	Fork            string
	Post            string
	PrevFrame       string
	PrevSize        string
	PrevFork        string
	PrevPost        string
	ForkA2c         string
	Cup             string
	Sag             string
	Spacers         string
	StemID          string
	ManualStemURL   string
	StemLength      string
	StemAngle       string
	PostInsert      string
	RailOffset      string
	RailPitch       string
	BrpX            string
	BrpY            string
	GripX           string
	GripY           string
	GripOvalMinor   string
	GripOvalMajor   string
	GripOvalHeading string
	ForkOptions     string
}

// selectedIDs names the option each <select> marks selected; an empty ID
// means the submitted value was rejected and no option is selected.
type selectedIDs struct {
	Frame, Size, Fork, Post string
}

// formFromBike returns the form values describing a parsed bike.
func formFromBike(b query.Bike) bikeFormValues {
	p := b.Params
	form := bikeFormValues{
		View:        b.View,
		Frame:       b.Frame.ID,
		Size:        b.Size.Name,
		Fork:        b.ForkID,
		Post:        b.Post.ID,
		PrevFrame:   b.Frame.ID,
		PrevSize:    b.Size.Name,
		PrevFork:    b.ForkID,
		PrevPost:    b.Post.ID,
		ForkA2c:     formatFormFloat(p.ForkA2cMm),
		Cup:         formatFormFloat(p.LowerCupMm),
		Sag:         formatFormFloat(p.SagPct),
		Spacers:     formatFormFloat(p.SpacersMm),
		StemID:      b.StemID(),
		StemLength:  formatFormFloat(p.StemLengthMm),
		StemAngle:   formatFormFloat(float64(p.StemAngleDeg)),
		PostInsert:  formatFormFloat(p.PostInsertMm),
		RailOffset:  formatFormFloat(p.RailOffsetMm),
		RailPitch:   formatFormFloat(float64(p.RailPitchDeg)),
		ForkOptions: query.ForkOptionsSelected,

		GripOvalMinor:   formatFormFloat(b.GripOval.SemiMinorMm()),
		GripOvalMajor:   formatFormFloat(b.GripOval.SemiMajorMm()),
		GripOvalHeading: formatFormFloat(float64(b.GripOval.MajorAxisHeadingDeg())),
	}
	if form.StemID != "" {
		form.ManualStemURL = b.ManualStemURL()
	}
	if b.BrpTarget != nil {
		form.BrpX, form.BrpY = formatFormFloat(b.BrpTarget.X()), formatFormFloat(b.BrpTarget.Y())
	}
	if b.GripTarget != nil {
		form.GripX, form.GripY = formatFormFloat(b.GripTarget.X()), formatFormFloat(b.GripTarget.Y())
	}
	if b.AllForkOptions {
		form.ForkOptions = query.ForkOptionsAll
	}
	return form
}

// echoForm returns the form values of an error page: the exact text submitted
// in q where there is any, otherwise the values of base. A locked basis
// fork echoes its chart values.
func echoForm(q url.Values, base query.Bike, sel selectedIDs) bikeFormValues {
	form := formFromBike(base)
	raw := func(key string) string { return strings.TrimSpace(q.Get(key)) }
	override := func(dst *string, key string) {
		if v := raw(key); v != "" {
			*dst = v
		}
	}
	// The prev_* values stay base's resolved selections: they match the
	// dependent size and fork options the page renders, so choosing another
	// frame after a rejected one is seen as a switch and recovers.
	override(&form.View, "view")
	if base.ForkID != query.BasisForkID || sel.Fork == "" {
		override(&form.ForkA2c, "fork_a2c")
		override(&form.Cup, "cup")
		override(&form.Sag, "sag")
	}
	override(&form.Spacers, "spacers")
	override(&form.StemLength, "stem_length")
	override(&form.StemAngle, "stem_angle")
	override(&form.PostInsert, "post_insert")
	override(&form.RailOffset, "rail_offset")
	override(&form.RailPitch, "rail_pitch")
	override(&form.ForkOptions, "fork_options")
	// A target pair echoes what was typed whenever either box was submitted, so
	// a half-entered or cleared target shows exactly that.
	if q.Has("brp_x") || q.Has("brp_y") {
		form.BrpX, form.BrpY = raw("brp_x"), raw("brp_y")
	}
	if q.Has("grip_x") || q.Has("grip_y") {
		form.GripX, form.GripY = raw("grip_x"), raw("grip_y")
	}
	for key, dst := range map[string]*string{
		"grip_oval_minor":   &form.GripOvalMinor,
		"grip_oval_major":   &form.GripOvalMajor,
		"grip_oval_heading": &form.GripOvalHeading,
	} {
		if q.Has(key) {
			*dst = raw(key)
		}
	}
	return form
}

func buildBikeFrameOptions(selectedID, invalidRaw string, invalid bool) []selectOption {
	frames := catalog.Frames()
	opts := make([]selectOption, 0, len(frames)+1)
	if invalid && invalidRaw != "" {
		opts = append(opts, selectOption{Value: invalidRaw, Label: "Invalid: " + invalidRaw, Selected: true, Invalid: true})
	}
	for _, f := range frames {
		opts = append(opts, selectOption{
			Value:    f.ID,
			Label:    fmt.Sprintf("%s %s (%d)", f.Manufacturer, f.Model, f.Year),
			Selected: !invalid && f.ID == selectedID,
		})
	}
	return opts
}

func buildBikeSizeOptions(f catalog.Frame, selectedSize, invalidRaw string, invalid bool) []selectOption {
	opts := make([]selectOption, 0, len(f.Sizes)+1)
	if invalid && invalidRaw != "" {
		opts = append(opts, selectOption{Value: invalidRaw, Label: "Invalid: " + invalidRaw, Selected: true, Invalid: true})
	}
	for _, sz := range f.Sizes {
		opts = append(opts, selectOption{
			Value:    sz.Name,
			Label:    sz.Name,
			Selected: !invalid && sz.Name == selectedSize,
		})
	}
	return opts
}

func buildBikeModeOptions(allSelected bool, selectedLabel, allLabel, invalidRaw string, invalid bool) []selectOption {
	opts := make([]selectOption, 0, 3)
	if invalid && invalidRaw != "" {
		opts = append(opts, selectOption{Value: invalidRaw, Label: "Invalid: " + invalidRaw, Selected: true, Invalid: true})
	}
	opts = append(opts,
		selectOption{Value: query.ForkOptionsSelected, Label: selectedLabel, Selected: !invalid && !allSelected},
		selectOption{Value: query.ForkOptionsAll, Label: allLabel, Selected: !invalid && allSelected},
	)
	return opts
}

// controlsView fills the parts of bikeView the controls form needs: the
// selects, bounds, notes, and form values. It is shared by the build page and
// the error pages.
func controlsView(b query.Bike, form bikeFormValues, sel selectedIDs, invalidField, invalidRaw string) bikeView {
	frameForkOptions := b.Frame.ForkOptions()
	var forkLeading, listedForks, otherForks []selectOption
	forkInvalid := invalidField == "fork" && invalidRaw != ""
	if forkInvalid {
		forkLeading = append(forkLeading, selectOption{Value: invalidRaw, Label: "Invalid: " + invalidRaw, Selected: true, Invalid: true})
	}
	for _, opt := range frameForkOptions {
		so := makeForkOption(opt, !forkInvalid && opt.ID() == sel.Fork)
		if b.Frame.IsListedFork(opt.Fork.ID) {
			listedForks = append(listedForks, so)
		} else {
			otherForks = append(otherForks, so)
		}
	}
	postInvalid := invalidField == "post" && invalidRaw != ""
	postSelected := sel.Post
	if postInvalid {
		postSelected = invalidRaw
	}
	forkA2cRO, cupRO, sagRO, cupLabel := forkFieldViewState(b, sel.Fork, form.Sag)
	var minPostIns, maxPostIns, minRail, maxRail float64
	if insBounds, railBounds, err := b.RearBounds(); err == nil {
		minPostIns, maxPostIns = insBounds.Min(), insBounds.Max()
		minRail, maxRail = railBounds.Min(), railBounds.Max()
	}
	brp, grip := catalog.DefaultBrpTarget(), catalog.DefaultGripTarget()
	v := bikeView{
		Form:                 form,
		MinRailOffsetMm:      minRail,
		MaxRailOffsetMm:      maxRail,
		ExampleBrpX:          formatFormFloat(brp.X()),
		ExampleBrpY:          formatFormFloat(brp.Y()),
		ExampleGripX:         formatFormFloat(grip.X()),
		ExampleGripY:         formatFormFloat(grip.Y()),
		MaxSpacersMm:         parts.DefaultMaxSpacersMm,
		CompareURL:           query.CompareEntryURL(),
		BikeURL:              query.BikeEntryURL(),
		MinPostInsertionMm:   minPostIns,
		MaxPostInsertionMm:   maxPostIns,
		PostTotalLengthMm:    b.Post.TotalLengthMm(),
		PostSetbackMm:        b.Post.SetbackMm(),
		PostClampLengthMm:    b.Post.RailClampLengthMm(),
		BikeName:             fmt.Sprintf("%s %s (%d, Size %s)", b.Frame.Manufacturer, b.Frame.Model, b.Frame.Year, b.Size.Name),
		FrameOptions:         buildBikeFrameOptions(sel.Frame, invalidRaw, invalidField == "frame" && invalidRaw != ""),
		SizeOptions:          buildBikeSizeOptions(b.Frame, sel.Size, invalidRaw, invalidField == "size" && invalidRaw != ""),
		ForkLeading:          forkLeading,
		ListedForkOptions:    listedForks,
		OtherForkOptions:     otherForks,
		BasisForkOptions:     []selectOption{makeBasisForkOption(b.Frame, !forkInvalid && sel.Fork == query.BasisForkID)},
		PostSelectOptions:    buildPostSelectOptions(postSelected, postInvalid),
		ForkOptionModes:      buildBikeModeOptions(form.ForkOptions == query.ForkOptionsAll, "Selected fork only", fmt.Sprintf("All %d fork setups", len(b.ForkOptions())), invalidRaw, invalidField == "fork_options" && invalidRaw != ""),
		CupLabel:             cupLabel,
		ForkA2cReadOnly:      forkA2cRO,
		CupReadOnly:          cupRO,
		SagReadOnly:          sagRO,
		BasisForkNote:        basisForkNote(b, sel.Fork),
		SlidingDropoutsNote:  slidingDropoutsNote(b),
		BasisFork:            b.Frame.BasisFork,
		BasisLowerCupMm:      b.Frame.BasisLowerCup.StackMm,
		PublishedWheelbaseMm: b.Size.PublishedWheelbaseMm,
	}
	return v
}

// forkFieldViewState says which fork inputs are read-only and how the lower
// cup is labelled. selectedForkID is empty when the submitted fork was rejected.
func forkFieldViewState(b query.Bike, selectedForkID, sagValue string) (forkA2cRO, cupRO, sagRO bool, cupLabel string) {
	isBasis := selectedForkID == query.BasisForkID
	forkA2cRO = isBasis
	cupRO = isBasis
	// On a known rigid fork, keep sag read-only only when the displayed value is
	// already valid zero; if an invalid or non-zero sag was submitted, leave the
	// input editable so the user can reset it to 0 without losing other settings.
	rigid := !isBasis && !b.ForkOption.Fork.Travel.IsSuspension()
	sagRO = isBasis || (selectedForkID != "" && rigid && isZeroFormFloat(sagValue))
	cupLabel = lowerCupLabel(b.LowerCup().Standard)
	return forkA2cRO, cupRO, sagRO, cupLabel
}

func basisForkNote(b query.Bike, selectedForkID string) string {
	if selectedForkID != query.BasisForkID {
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
// evaluated at; empty for fixed dropouts.
func slidingDropoutsNote(b query.Bike) string {
	maxCs := b.Frame.MaxChainstayMm
	if maxCs <= 0 {
		return ""
	}
	published := b.Size.ChartDims.ChainstayMm
	switch {
	case b.ForkID == query.BasisForkID && maxCs != published:
		return fmt.Sprintf("Chart Basis Fork uses published chainstay (%.0f mm); installed physical forks evaluate sliding dropouts at max chainstay (%.0f mm).", published, maxCs)
	case maxCs != published:
		return fmt.Sprintf("Sliding dropouts evaluated at max chainstay (%.0f mm; published chart %.0f mm).", maxCs, published)
	default:
		return fmt.Sprintf("Sliding dropouts evaluated at max chainstay (%.0f mm, matching published chart).", maxCs)
	}
}

func handleBikeWorkbench(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/bike" {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()

	parsed, err := query.ParseBike(q)
	if err != nil {
		field := ""
		if inputErr, ok := errors.AsType[*query.InputError](err); ok {
			field = inputErr.Field
		}
		renderBikeError(w, q, sanitizedBike(q), field, err.Error())
		return
	}
	result, err := parsed.Evaluate(query.RankedBuildLimit)
	if err != nil {
		renderBikeError(w, q, parsed, bikeInputField(err), err.Error())
		return
	}
	basis, err := parsed.BasisFrameset()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	view := buildBikeView(parsed, result, basis)
	if parsed.BrpTarget != nil || parsed.GripTarget != nil {
		view.Fitting, err = buildFittingView(parsed, result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	renderBikeTemplate(w, http.StatusOK, view)
}

// sanitizedBike returns a valid bike resolved from q with every rejected
// parameter dropped, so an error page can still show the frame, size, fork,
// and bounds the form needs.
func sanitizedBike(q url.Values) query.Bike {
	clean := make(url.Values, len(q))
	for k, v := range q {
		clean[k] = slices.Clone(v)
	}
	for range 64 {
		b, err := query.ParseBike(clean)
		if err == nil {
			return b
		}
		var inputErr *query.InputError
		if !errors.As(err, &inputErr) {
			break
		}
		switch inputErr.Field {
		case "brp", "brp_x", "brp_y":
			delete(clean, "brp")
			delete(clean, "brp_x")
			delete(clean, "brp_y")
		case "grip", "grip_x", "grip_y":
			delete(clean, "grip")
			delete(clean, "grip_x")
			delete(clean, "grip_y")
		case "grip_oval_minor", "grip_oval_major", "grip_oval_heading":
			// The oval is required, so restore the entry value instead of
			// deleting. A rejected value takes all three, since the two
			// semi-axes must agree.
			entry := query.EntryValues()
			if strings.TrimSpace(clean.Get(inputErr.Field)) == "" {
				clean.Set(inputErr.Field, entry.Get(inputErr.Field))
			} else {
				maps.Copy(clean, entry)
			}
		default:
			if _, ok := clean[inputErr.Field]; !ok {
				return query.DefaultBike()
			}
			delete(clean, inputErr.Field)
		}
	}
	return query.DefaultBike()
}

// presetBase returns the build the Chart Basis Fork preset applies the chart
// fork to on an error page: base's frame, size, bar, post, targets, grip oval,
// and bar and fork options, with every other input at its default, so the link is valid.
func presetBase(base query.Bike) query.Bike {
	vals := url.Values{
		"frame": {base.Frame.ID},
		"size":  {base.Size.Name},
		"post":  {base.Post.ID},
	}
	query.SetGripOval(vals, base.GripOval)
	if base.BrpTarget != nil {
		vals.Set("brp_x", query.FormatFloat(base.BrpTarget.X()))
		vals.Set("brp_y", query.FormatFloat(base.BrpTarget.Y()))
	} else {
		vals.Set("brp", "off")
	}
	if base.GripTarget != nil {
		vals.Set("grip_x", query.FormatFloat(base.GripTarget.X()))
		vals.Set("grip_y", query.FormatFloat(base.GripTarget.Y()))
	} else {
		vals.Set("grip", "off")
	}
	if base.AllForkOptions {
		vals.Set("fork_options", query.ForkOptionsAll)
	}
	b, err := query.ParseBike(vals)
	if err != nil {
		return query.DefaultBike()
	}
	return b
}

// renderBikeError renders the editable controls with a 400. base supplies the
// resolved frame, size, fork, and bounds; q supplies the text to echo; invalid
// names the rejected query key.
func renderBikeError(w http.ResponseWriter, q url.Values, base query.Bike, invalid, msg string) {
	sel := selectedIDs{Frame: base.Frame.ID, Size: base.Size.Name, Fork: base.ForkID, Post: base.Post.ID}
	switch invalid {
	case "frame":
		sel.Frame = ""
	case "size":
		sel.Size = ""
	case "fork":
		sel.Fork = ""
	case "post":
		sel.Post = ""
	}
	view := controlsView(base, echoForm(q, base, sel), sel, invalid, strings.TrimSpace(q.Get(invalid)))
	view.PageTitle = "Error — " + view.BikeName + " — bikegeo"
	view.ErrorMessage = msg
	view.InvalidField = invalid
	view.DefaultsURL = query.DefaultBike().WithView(base.View).URL()
	view.BasisForkURL = presetBase(base).WithView(base.View).WithBasisFork().URL()
	renderBikeTemplate(w, http.StatusBadRequest, view)
}

// buildFittingView presents the saddle fitting, HandGrip target summary, and
// candidate cockpit builds of an evaluated bike.
func buildFittingView(parsed query.Bike, res query.BikeResult) (*bikeFittingView, error) {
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
		fv.ApplyURL = parsed.WithPlacement(fitPlacement).URL()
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
				fittedTarget, _ = parsed.FitTarget().CoupledHandGrip(res.SaddleFit.Placement().Saddle.BRP.Origin())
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
		fv.Builds, err = makeBuildRankingView(parsed, *res.Builds)
		if err != nil {
			return nil, err
		}
	}
	return fv, nil
}

// makeBuildRankingView presents the candidate cockpit builds of an evaluated bike.
func makeBuildRankingView(parsed query.Bike, ranking query.BikeBuildRanking) (*buildRankingView, error) {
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
			ApplyURL:       applied.URL(),
			ApplyAriaLabel: fmt.Sprintf("Apply rank %d build: %.0f mm %+.0f° stem, %.0f mm spacers, %s", i+1, settings.StemLengthMm, cleanZero(float64(settings.StemAngleDeg), 0.5), settings.SpacersMm, forkLabel),
		})
	}
	return view, nil
}
