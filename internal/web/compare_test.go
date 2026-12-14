package web

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// frameSpec names a catalog frame trimmed to one size and one fork; a blank
// size or fork keeps them all.
type frameSpec struct{ frame, size, fork string }

// krampusXLFox34 ranks the Surly Krampus XL on the Fox 34 534x44: three sag rows.
var krampusXLFox34 = frameSpec{"surly-krampus", "XL", "fox34_120-534x44"}

// havokLEnve ranks the sliding-dropout Binary Havok L on its rigid ENVE fork at 490x44: one row.
var havokLEnve = frameSpec{"binary-havok", "L", "enve_mountain_boost-490x44"}

// comparePageFrames exercises exact fits, limited fits, and sliding dropout
// readouts with a small selection of catalog configurations.
var comparePageFrames = []frameSpec{
	{"surly-krampus", "XL", "fox34_120-534x44"},
	{"sklar-pbj", "L", "sid_d1_110"},
	{"seven-custom-rev2", "Custom", "sid_d1_100"},
	{"esker-hayduke", "S3", "enve_mountain_boost-492x52"},
	{"otso-fenrir-stainless", "XL", "enve_mountain_boost-490x44"},
	{"salsa-cutthroat", "60cm", "firestarter_deluxe_483"},
}

// trimmedFrames returns a compareFrames func ranking only specs' catalog
// frames, each trimmed to its size and fork, so a compare page ranks a few
// rows instead of the whole catalog.
func trimmedFrames(t *testing.T, specs ...frameSpec) func() []compare.Frame {
	t.Helper()
	catalogFrames := query.CatalogFrames()
	frames := make([]compare.Frame, 0, len(specs))
	for _, spec := range specs {
		i := slices.IndexFunc(catalogFrames, func(f compare.Frame) bool { return f.ID == spec.frame })
		if i < 0 {
			t.Fatalf("unknown frame %q", spec.frame)
		}
		f := catalogFrames[i]
		if spec.size != "" {
			f.Sizes = slices.DeleteFunc(f.Sizes, func(sz compare.Size) bool { return sz.Name != spec.size })
		}
		if spec.fork != "" {
			f.Forks = slices.DeleteFunc(f.Forks, func(fk compare.Fork) bool { return fk.ID != spec.fork })
		}
		if len(f.Sizes) == 0 || len(f.Forks) == 0 {
			t.Fatalf("frame %q has no size %q or fork %q", spec.frame, spec.size, spec.fork)
		}
		frames = append(frames, f)
	}
	return func() []compare.Frame { return frames }
}

// loadCompareDoc serves rawPath with /compare ranking specs' trimmed frames.
func loadCompareDoc(t *testing.T, rawPath string, specs ...frameSpec) (int, *goquery.Document) {
	t.Helper()
	if len(specs) == 0 {
		t.Fatalf("loadCompareDoc(%q) needs at least one frame", rawPath)
	}
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+withStart(rawPath), nil)
	rec := httptest.NewRecorder()
	newHandler(trimmedFrames(t, specs...)).ServeHTTP(rec, req)
	doc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("parse HTML for %s: %v", rawPath, err)
	}
	return rec.Code, doc
}

// assertCompareRowShowsBike checks rank's cells in both compare tables against
// the bike its inspect link opens, as query evaluates it.
func assertCompareRowShowsBike(t *testing.T, doc *goquery.Document, rank int) fit.Build {
	t.Helper()
	row := doc.Find(fmt.Sprintf(`tr[data-compare-rank="%d"]`, rank))
	href, ok := row.Find(`a[data-compare-inspect]`).Attr("href")
	if !ok {
		t.Fatalf("row %d has no inspect link", rank)
	}
	u, err := url.Parse(href)
	if err != nil {
		t.Fatalf("parse inspect link %q: %v", href, err)
	}
	bike := mustBike(t, u.RawQuery)
	res, err := bike.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	topBuild := res.Builds.Builds[0].Build
	p := res.Placement
	settings, fs := p.Settings, p.Frameset

	// The HandGrip target moves with the saddle's BRP miss.
	target := bike.FitTarget()
	saddle, hands := p.Saddle.BRP.Origin(), p.Handlebar.HandGrip.Origin()
	gripX := target.HandGrip.X() + saddle.X() - target.BRP.X() - hands.X()
	gripY := target.HandGrip.Y() + saddle.Y() - target.BRP.Y() - hands.Y()
	brpX, brpY := target.BRP.X()-saddle.X(), target.BRP.Y()-saddle.Y()
	missText := func(x, y float64) string {
		return fmt.Sprintf("(%+.1f, %+.1f) mm", cleanZero(x, 0.05), cleanZero(y, 0.05))
	}

	sliding := ""
	if bike.Frame.MaxChainstayMm > 0 {
		sliding = "*"
	}
	fork := bike.ForkOption.Fork
	railText := fmt.Sprintf("%+.1f mm", cleanZero(settings.RailOffsetMm, 0.05))
	_, statusLabel := fitStatusPresentation(topBuild.Status())
	check := func(sel, want string) {
		t.Helper()
		if got := strings.TrimSpace(doc.Find(sel).Text()); got != want {
			t.Errorf("row %d %s = %q, want %q", rank, sel, got, want)
		}
	}
	cell := func(name string) string {
		return fmt.Sprintf(`tr[data-compare-rank="%d"] [data-compare-cell="%s"]`, rank, name)
	}
	for name, want := range map[string]string{
		"frame":       bike.Frame.Manufacturer + " " + bike.Frame.Model + sliding,
		"size":        bike.Size.Name,
		"fork":        forkCellName(fork.Name, fork.Travel.IsSuspension(), settings.SagPct, fs.EffectiveA2cMm, fs.ForkRakeMm),
		"status":      statusLabel,
		"oval-r":      fmt.Sprintf("%.2f", topBuild.GripR()),
		"grip-fit":    formatPlacedOffset(gripX, gripY),
		"stem":        fmt.Sprintf("%.0f mm, %+.0f°", settings.StemLengthMm, cleanZero(float64(settings.StemAngleDeg), 0.5)),
		"spacers":     fmt.Sprintf("%.0f mm", settings.SpacersMm),
		"post-insert": fmt.Sprintf("%.1f mm", settings.PostInsertMm) + postInsertionWarning(p.Bounds.SeatpostInsertion),
	} {
		check(cell(name), want)
	}
	rearLimited := topBuild.Status() == fit.StatusRearLimit
	check(cell("rail")+" .fit-primary", formatRailPosition(settings.RailOffsetMm, p.Bounds.SaddleRailOffset.Max))
	check(cell("rail")+" .fit-note:not(.saddle-rail-warning)", railText)
	check(cell("brp-fit")+" .fit-primary", formatBrpPlacedOffset(brpX, brpY, rearLimited))
	check(cell("brp-fit")+" .fit-note", brpFitNote(p, brpX, brpY, rearLimited))
	for name, want := range map[string]string{
		"grip-fit": fmt.Sprintf("Oval R %.2f · target − placed %s (%.1f mm)", topBuild.GripR(), missText(gripX, gripY), math.Hypot(gripX, gripY)),
		"brp-fit":  "target − placed " + formatBrpMissVector(brpX, brpY, rearLimited),
		"rail":     fmt.Sprintf("Rail offset %s (range ±%.1f mm)", railText, p.Bounds.SaddleRailOffset.Max),
	} {
		if got, _ := doc.Find(cell(name)).Attr("title"); got != want {
			t.Errorf("row %d %s title = %q, want %q", rank, name, got, want)
		}
	}
	if got, _ := row.Find(`[data-fit-status]`).Attr("data-fit-status"); got != string(topBuild.Status()) {
		t.Errorf("row %d status attr = %q, want %q", rank, got, topBuild.Status())
	}

	for name, want := range map[string]string{
		"reach":     fmt.Sprintf("%.1f", fs.LeveledReachMm()),
		"stack":     fmt.Sprintf("%.1f", fs.LeveledStackMm()),
		"ett":       fmt.Sprintf("%.1f", fs.EttMm()),
		"hta":       fmt.Sprintf("%.1f°", fs.LeveledHeadTubeAngleDeg()),
		"sta":       fmt.Sprintf("%.1f°", fs.LeveledSeatTubeAngleDeg()),
		"chainstay": fmt.Sprintf("%.1f", fs.BB.Origin().DistanceTo(fs.RearAxle.Origin())) + sliding,
		"wheelbase": fmt.Sprintf("%.1f", fs.WheelbaseMm()),
		"rc-wb":     fmt.Sprintf("%.1f%%", fs.RcWbRatioPct()),
		"bb-drop":   fmt.Sprintf("%.1f", fs.LeveledBbDropMm()),
		"trail":     fmt.Sprintf("%.1f", fs.TrailMm()),
	} {
		check(fmt.Sprintf(`tr[data-geometry-rank="%d"] [data-geometry-cell="%s"]`, rank, name), want)
	}
	return topBuild
}

// TestCompareDefaultPage renders the default comparison over six frames.
func TestCompareDefaultPage(t *testing.T) {
	status, doc := loadCompareDoc(t, "/compare", comparePageFrames...)
	if status != http.StatusOK {
		t.Fatalf("GET /compare status = %d, want 200", status)
	}
	if got := strings.TrimSpace(doc.Find("title").Text()); got != "Compare 6 Frames — bikegeo" {
		t.Errorf("title = %q, want Compare 6 Frames — bikegeo", got)
	}
	if got := strings.TrimSpace(doc.Find(".badge").First().Text()); got != "All 6 frames" {
		t.Errorf("header badge = %q, want All 6 frames", got)
	}
	if doc.Find(`[data-compare-mode="all"]`).Length() != 1 {
		t.Error("expected [data-compare-mode=all]")
	}
	if got := doc.Find(`[data-compare-mode="all"]`).Text(); !strings.Contains(got, "all 6 catalog frames") {
		t.Errorf("compare-mode note = %q, want substring %q", got, "all 6 catalog frames")
	}
	if n := doc.Find(`[data-note="bar-options-speed"]`).Length(); n != 0 {
		t.Errorf("got %d bar-options-speed notes, want 0", n)
	}
	notesDrawer := doc.Find(`[data-notes-drawer]`)
	if notesDrawer.Length() != 1 {
		t.Fatalf("got %d [data-notes-drawer], want 1", notesDrawer.Length())
	}
	if _, open := notesDrawer.Attr("open"); open {
		t.Error("[data-notes-drawer] should be closed by default")
	}
	if summary := strings.TrimSpace(notesDrawer.Find("summary").Text()); summary != "Parameter & model notes" {
		t.Errorf("notes drawer summary = %q, want Parameter & model notes", summary)
	}
	if n := doc.Find(`[data-note="redshift-mixed-state"]`).Length(); n != 0 {
		t.Errorf("got %d redshift-mixed-state notes, want 0: the default target is already dynamic", n)
	}
	if n := doc.Find(`.status-strip-badges .status-badge`).Length(); n != 3 {
		t.Errorf("got %d status strip badges, want 3", n)
	}
	statusDefs := doc.Find(`[data-status-definitions]`)
	if statusDefs.Length() != 1 {
		t.Fatalf("got %d [data-status-definitions], want 1", statusDefs.Length())
	}
	if _, open := statusDefs.Attr("open"); open {
		t.Error("[data-status-definitions] should be closed by default")
	}
	if n := statusDefs.Find(`[data-fit-status-legend] dt`).Length(); n != 3 {
		t.Errorf("got %d status legend items, want 3", n)
	}
	if n := doc.Find(`[data-score-breakdown], [data-compare-table="breakdown"]`).Length(); n != 0 {
		t.Errorf("got %d legacy score breakdown blocks, want 0", n)
	}
	if href, _ := doc.Find(`a#preset-defaults`).Attr("href"); href != query.CompareEntryURL() {
		t.Errorf("a#preset-defaults href = %q, want %q", href, query.CompareEntryURL())
	}

	parsed, err := query.StartCompare().Resolve()
	if err != nil {
		t.Fatal(err)
	}
	parsed.Request.Frames = trimmedFrames(t, comparePageFrames...)()
	ranking, err := compare.Rank(parsed.Request)
	if err != nil {
		t.Fatal(err)
	}
	configsText := doc.Find(`[data-summary="configs"]`).Text()
	for _, want := range []string{"6", strconv.Itoa(ranking.Evaluated) + " builds evaluated"} {
		if !strings.Contains(configsText, want) {
			t.Errorf("configs summary %q missing %q", configsText, want)
		}
	}
	if targetsText := doc.Find(`[data-summary="targets"]`).Text(); !strings.Contains(targetsText, "BRP (-216.3, 722.4) mm") || !strings.Contains(targetsText, "HandGrip (453.8, 743.0) mm") {
		t.Errorf("targets summary = %q", targetsText)
	}
	if postSel := strings.TrimSpace(doc.Find(`#ctrl-post option[selected]`).Text()); !strings.Contains(postSel, "Redshift ShockStop PRO") {
		t.Errorf("selected post option %q missing Redshift ShockStop PRO", postSel)
	}
	if barText := doc.Find(`[data-summary="bar"]`).Text(); !strings.Contains(barText, "Persuader") {
		t.Errorf("bar summary %q missing Persuader", barText)
	}

	for _, tableName := range []string{"fit", "geometry"} {
		sel := fmt.Sprintf(`table[data-table="%s"] tbody tr`, tableName)
		if n := doc.Find(sel).Length(); n != 6 {
			t.Errorf("%s row count = %d, want 6", sel, n)
		}
	}

	// Every row shows, in both tables, the bike its inspect link opens, and the
	// rows are in build rank order.
	var above fit.Build
	for rank := 1; rank <= len(comparePageFrames); rank++ {
		build := assertCompareRowShowsBike(t, doc, rank)
		if rank > 1 && fit.CompareBuilds(above, build) > 0 {
			t.Errorf("rows %d and %d out of rank order: %+v before %+v", rank-1, rank, above, build)
		}
		above = build
	}

	// Each rank names the same frame in both tables, and every requested frame
	// appears once.
	var rankedFrames, requestedFrames []string
	for i, spec := range comparePageFrames {
		rank := i + 1
		id, _ := doc.Find(fmt.Sprintf(`tr[data-compare-rank="%d"]`, rank)).Attr("data-frame-id")
		if got, _ := doc.Find(fmt.Sprintf(`tr[data-geometry-rank="%d"]`, rank)).Attr("data-frame-id"); got != id {
			t.Errorf("data-geometry-rank %d frame = %q, want %q", rank, got, id)
		}
		rankedFrames = append(rankedFrames, id)
		requestedFrames = append(requestedFrames, spec.frame)
	}
	slices.Sort(rankedFrames)
	slices.Sort(requestedFrames)
	if !slices.Equal(rankedFrames, requestedFrames) {
		t.Errorf("ranked frames = %v, want %v", rankedFrames, requestedFrames)
	}

	slidingNote := doc.Find(`[data-note="sliding-dropouts"]`).Text()
	for _, name := range []string{"Esker Hayduke", "Sklar PBJ"} {
		if !strings.Contains(slidingNote, name) {
			t.Errorf("sliding-dropouts note %q missing %q", slidingNote, name)
		}
	}
	if strings.Contains(slidingNote, "Otso Fenrir Stainless") {
		t.Errorf("sliding-dropouts note %q must not include Otso Fenrir Stainless", slidingNote)
	}
}

// TestCompareFormHasOnlyCompareKeys checks that every control on / submits a
// key the compare query accepts: no custom selections, bar roll, or rail
// pitch.
func TestCompareFormHasOnlyCompareKeys(t *testing.T) {
	status, doc := loadCompareDoc(t, "/compare", krampusXLFox34)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	allowed := querytest.CompareValues(url.Values{"limit.rows_per_frame": {"1"}, "limit.rows": {"0"}})
	doc.Find(`form.controls [name]`).Each(func(_ int, el *goquery.Selection) {
		name, _ := el.Attr("name")
		if !allowed.Has(name) {
			t.Errorf("form control name=%q is not a compare query key", name)
		}
	})
	for _, sel := range []string{`[data-selection-row]`, `#ctrl-add-frame`, `#preset-all-frames`, `#ctrl-bar-roll`, `#ctrl-rail-pitch`, `[data-summary="posture"]`} {
		if n := doc.Find(sel).Length(); n != 0 {
			t.Errorf("got %d %s, want 0", n, sel)
		}
	}
	for _, raw := range []string{"/compare?frame=surly-krampus", "/compare?frame=x&size=L&fork=y&sag=z", "/compare?bar_roll=10", "/compare?rail_pitch=-2"} {
		status, doc := loadCompareDoc(t, raw, krampusXLFox34)
		if status != http.StatusBadRequest {
			t.Errorf("%s status = %d, want 400", raw, status)
		}
		if got := doc.Find(`#form-error`).Text(); !strings.Contains(got, "unknown key") {
			t.Errorf("%s error = %q, want unknown key", raw, got)
		}
	}
}

func TestCompareTopLimits(t *testing.T) {
	status, doc := loadCompareDoc(t, "/compare", krampusXLFox34)
	if status != http.StatusOK {
		t.Fatalf("default status = %d, want 200", status)
	}
	if n := doc.Find(`table[data-table="fit"] tbody tr`).Length(); n != 1 {
		t.Errorf("default rows = %d, want 1 (best per frame)", n)
	}
	if val, _ := doc.Find(`#ctrl-top-per-frame`).Attr("value"); val != "" {
		t.Errorf("default #ctrl-top-per-frame value = %q, want empty", val)
	}

	status, doc = loadCompareDoc(t, "/compare?limit.rows_per_frame=0", krampusXLFox34)
	if status != http.StatusOK {
		t.Fatalf("limit.rows_per_frame=0 status = %d, want 200", status)
	}
	if n := doc.Find(`table[data-table="fit"] tbody tr`).Length(); n != 1 {
		t.Errorf("limit.rows_per_frame=0 rows = %d, want 1 (one row at the entry sag)", n)
	}

	status, limDoc := loadCompareDoc(t, "/compare?limit.rows_per_frame=1&limit.rows=3", comparePageFrames...)
	if status != http.StatusOK {
		t.Fatalf("limits status = %d, want 200", status)
	}
	if limDoc.Find(`table[data-table="fit"] tbody tr`).Length() != 3 {
		t.Errorf("top=3 rows = %d, want 3", limDoc.Find(`table[data-table="fit"] tbody tr`).Length())
	}
	if val, _ := limDoc.Find(`#ctrl-top-per-frame`).Attr("value"); val != "1" {
		t.Errorf("#ctrl-top-per-frame = %q, want 1", val)
	}
	if val, _ := limDoc.Find(`#ctrl-top`).Attr("value"); val != "3" {
		t.Errorf("#ctrl-top = %q, want 3", val)
	}
}

func TestCompareErrorPagesAndRecoveryQ76(t *testing.T) {
	assertCommonError := func(t *testing.T, raw string) *goquery.Document {
		t.Helper()
		status, doc := loadCompareDoc(t, raw, krampusXLFox34)
		if status != http.StatusBadRequest {
			t.Fatalf("%s status = %d, want 400", raw, status)
		}
		if n := doc.Find(`[data-compare-table]`).Length(); n != 0 {
			t.Errorf("%s rendered %d compare tables, want 0", raw, n)
		}
		if n := doc.Find(`.telemetry-strip`).Length(); n != 0 {
			t.Errorf("%s rendered %d telemetry strips, want 0", raw, n)
		}
		if doc.Find(`#form-error[role="alert"]`).Length() != 1 {
			t.Errorf("%s missing #form-error[role=alert]", raw)
		}
		if doc.Find(fmt.Sprintf(`a[data-preset="error-reset"][href=%q]`, query.CompareEntryURL())).Length() != 1 {
			t.Errorf("%s missing error-reset link", raw)
		}
		if doc.Find(fmt.Sprintf("a#preset-defaults[href=%q]", query.CompareEntryURL())).Length() != 1 {
			t.Errorf("%s missing #preset-defaults link", raw)
		}
		return doc
	}

	for _, raw := range []string{"/compare?target.brp.x_mm=&target.brp.y_mm="} {
		doc := assertCommonError(t, raw)
		for _, id := range []string{"#ctrl-brp-x", "#ctrl-brp-y"} {
			if val, _ := doc.Find(id).Attr("value"); val != "" {
				t.Errorf("%s %s value = %q, want empty", raw, id, val)
			}
			if inv, _ := doc.Find(id).Attr("aria-invalid"); inv != "true" {
				t.Errorf("%s %s aria-invalid = %q, want true", raw, id, inv)
			}
		}
	}

	for _, raw := range []string{"/compare?target.grip.x_mm=&target.grip.y_mm="} {
		doc := assertCommonError(t, raw)
		for _, id := range []string{"#ctrl-grip-x", "#ctrl-grip-y"} {
			if val, _ := doc.Find(id).Attr("value"); val != "" {
				t.Errorf("%s %s value = %q, want empty", raw, id, val)
			}
			if inv, _ := doc.Find(id).Attr("aria-invalid"); inv != "true" {
				t.Errorf("%s %s aria-invalid = %q, want true", raw, id, inv)
			}
		}
	}

	doc := assertCommonError(t, "/compare?target.brp.x_mm=-219&target.brp.y_mm=")
	if val, _ := doc.Find(`#ctrl-brp-x`).Attr("value"); val != "-219" {
		t.Errorf("target.brp.x_mm = %q, want -219", val)
	}
	if inv, _ := doc.Find(`#ctrl-brp-x`).Attr("aria-invalid"); inv == "true" {
		t.Error("target.brp.x_mm is marked invalid, want only target.brp.y_mm")
	}
	if val, _ := doc.Find(`#ctrl-brp-y`).Attr("value"); val != "" {
		t.Errorf("target.brp.y_mm = %q, want empty", val)
	}
	if inv, _ := doc.Find(`#ctrl-brp-y`).Attr("aria-invalid"); inv != "true" {
		t.Errorf("target.brp.y_mm aria-invalid = %q, want true", inv)
	}

	// Every rejected field is marked at once, and the old keys are named.
	doc = assertCommonError(t, "/compare?target.grip.x_mm=abc&limit.rows=-&brp_x=1")
	for _, id := range []string{"#ctrl-grip-x", "#ctrl-top"} {
		if inv, _ := doc.Find(id).Attr("aria-invalid"); inv != "true" {
			t.Errorf("%s aria-invalid = %q, want true", id, inv)
		}
	}
	if got := doc.Find(`#form-error`).Text(); !strings.Contains(got, "brp_x: unknown key") {
		t.Errorf("error %q does not name the old key brp_x", got)
	}

	// Invalid global select
	for _, tc := range []struct {
		raw  string
		sel  string
		want string
	}{
		{"/compare?build.seatpost=nope", `#ctrl-post`, "Invalid: nope"},
	} {
		doc = assertCommonError(t, tc.raw)
		s := doc.Find(tc.sel)
		if inv, _ := s.Attr("aria-invalid"); inv != "true" {
			t.Errorf("%s %s aria-invalid = %q, want true", tc.raw, tc.sel, inv)
		}
		if txt := strings.TrimSpace(s.Find(`option[selected]`).Text()); txt != tc.want {
			t.Errorf("%s %s selected text = %q, want %q", tc.raw, tc.sel, txt, tc.want)
		}
	}

	// Invalid numeric inputs
	for _, tc := range []struct {
		raw string
		sel string
		val string
	}{
		{"/compare?limit.rows=-1", `#ctrl-top`, "-1"},
		{"/compare?limit.rows_per_frame=abc", `#ctrl-top-per-frame`, "abc"},
		{"/compare?settings.grip_oval.semi_minor_mm=abc", `#ctrl-grip-oval-minor`, "abc"},
		{"/compare?settings.sag_pct.fox34_120-534x44=101", `input[name="settings.sag_pct.fox34_120-534x44"]`, "101"},
	} {
		doc = assertCommonError(t, tc.raw)
		inp := doc.Find(tc.sel)
		if inv, _ := inp.Attr("aria-invalid"); inv != "true" {
			t.Errorf("%s %s aria-invalid = %q, want true", tc.raw, tc.sel, inv)
		}
		if got, _ := inp.Attr("value"); got != tc.val {
			t.Errorf("%s %s value = %q, want %q", tc.raw, tc.sel, got, tc.val)
		}
	}

	// Unknown key
	doc = assertCommonError(t, "/compare?bar_option=all")
	if !strings.Contains(doc.Find(`#form-error`).Text(), "bar_option") {
		t.Errorf("unknown key error %q missing bar_option", doc.Find(`#form-error`).Text())
	}

}

// compareQueryPaths returns the dotted path of every value a compare query
// holds, with the sag map's key replaced by each suspension fork's ID.
func compareQueryPaths(t *testing.T) []string {
	t.Helper()
	forks := query.SuspensionForks()
	if len(forks) == 0 {
		t.Fatal("catalog has no suspension forks")
	}
	var paths []string
	for _, field := range document.Fields(query.Compare{}) {
		switch {
		case field.Kind == document.KindSection:
		case field.Keyed:
			for _, fork := range forks {
				paths = append(paths, strings.Replace(field.Path, document.KeyPlaceholder, fork.ID(), 1))
			}
		default:
			paths = append(paths, field.Path)
		}
	}
	if len(paths) == 0 {
		t.Fatal("query.Compare has no fields")
	}
	return paths
}

// TestCompareFormHasEveryQueryField checks that the /compare form has an input
// for every field of a compare query, and that the error page for a rejected
// value echoes its raw text and marks it invalid.
func TestCompareFormHasEveryQueryField(t *testing.T) {
	status, doc := loadCompareDoc(t, "/compare", krampusXLFox34)
	if status != http.StatusOK {
		t.Fatalf("GET /compare status = %d, want 200", status)
	}
	for _, path := range compareQueryPaths(t) {
		if n := doc.Find(fmt.Sprintf(`form [name=%q]`, path)).Length(); n != 1 {
			t.Errorf("form has %d inputs named %s, want 1", n, path)
		}
		t.Run(path, func(t *testing.T) {
			const rejected = "nope"
			raw := "/compare?" + url.Values{path: {rejected}}.Encode()
			status, doc := loadCompareDoc(t, raw, krampusXLFox34)
			if status != http.StatusBadRequest {
				t.Fatalf("%s status = %d, want 400", raw, status)
			}
			input := doc.Find(fmt.Sprintf(`form [name=%q]`, path))
			if input.Length() != 1 {
				t.Fatalf("error page has %d inputs named %s, want 1", input.Length(), path)
			}
			if invalid, _ := input.Attr("aria-invalid"); invalid != "true" {
				t.Errorf("aria-invalid = %q, want true", invalid)
			}
			echoed := input.AttrOr("value", "")
			if goquery.NodeName(input) == "select" {
				echoed = input.Find("option[selected]").Text()
			}
			if !strings.Contains(echoed, rejected) {
				t.Errorf("input shows %q, want the rejected text %q", echoed, rejected)
			}
		})
	}
}

// TestCompareShowsStartingTargets checks that the targets the /compare notes
// call the starting query's are the starting query's.
func TestCompareShowsStartingTargets(t *testing.T) {
	_, doc := loadCompareDoc(t, "/compare", krampusXLFox34)
	start := query.StartCompare().Target
	for name, want := range map[string]query.TargetPoint{"brp": start.BRP, "grip": start.Grip} {
		text := doc.Find(fmt.Sprintf(`[data-start-target=%q]`, name)).Text()
		var got query.TargetPoint
		if _, err := fmt.Sscanf(text, "(%g, %g)", &got.XMm, &got.YMm); err != nil {
			t.Fatalf("starting %s target %q: %v", name, text, err)
		}
		if got != want {
			t.Errorf("starting %s target = %+v, want the starting query's %+v", name, got, want)
		}
	}
}

func TestCompareToBikeLosslessEndToEnd(t *testing.T) {
	scenarios := []struct {
		raw   string
		frame frameSpec
	}{
		{"", krampusXLFox34},
		{"", havokLEnve},
		{"build.seatpost=setback_25&target.brp.x_mm=-210&target.brp.y_mm=720&target.grip.x_mm=470&target.grip.y_mm=730", krampusXLFox34},
	}

	for _, sc := range scenarios {
		raw := sc.raw
		t.Run(fmt.Sprintf("%s/%s", sc.frame.frame, raw), func(t *testing.T) {
			status, cmpDoc := loadCompareDoc(t, "/compare?"+raw, sc.frame)
			if status != http.StatusOK {
				t.Fatalf("GET /compare?%s status = %d, want 200", raw, status)
			}
			row1 := cmpDoc.Find(`tr[data-compare-rank="1"]`)
			inspectHref, ok := row1.Find(`a[data-compare-inspect]`).Attr("href")
			if !ok || inspectHref == "" {
				t.Fatalf("missing inspect link")
			}

			bikeDoc := loadBikeDoc(t, inspectHref)

			// Submitted placement on /bike matches the winning build's settings from
			// the inspect URL, not just the recomputed candidate builds table.
			inspectURL, err := url.Parse(inspectHref)
			if err != nil {
				t.Fatalf("parse inspectHref %q: %v", inspectHref, err)
			}
			inspectBike := mustBike(t, inspectURL.RawQuery)
			inspectPlacement := mustPlace(t, inspectBike)
			for inputSelector, wantVal := range map[string]float64{
				`input[name="build.post_insert_mm"]`: inspectPlacement.Settings.PostInsertMm,
				`input[name="build.rail_offset_mm"]`: inspectPlacement.Settings.RailOffsetMm,
				`input[name="build.rail_pitch_deg"]`: float64(inspectPlacement.Settings.RailPitchDeg),
				`input[name="build.spacers_mm"]`:     inspectPlacement.Settings.SpacersMm,
			} {
				// A field the link leaves unset shows its resolved value as
				// the placeholder.
				input := bikeDoc.Find(inputSelector)
				rawVal := input.AttrOr("value", "")
				if rawVal == "" {
					rawVal = input.AttrOr("placeholder", "")
				}
				gotVal, parseErr := strconv.ParseFloat(rawVal, 64)
				if parseErr != nil || !near(gotVal, wantVal, 1e-6) {
					t.Errorf("inspected %s value = %q, want %v", inputSelector, rawVal, wantVal)
				}
			}
			if got := selectedValue(bikeDoc, "build.stem"); got != inspectBike.Stem.ID {
				t.Errorf("inspected stem = %q, want %q", got, inspectBike.Stem.ID)
			}

			cmpStatus, _ := row1.Find(`[data-fit-status]`).Attr("data-fit-status")
			cmpOvalR := strings.TrimSpace(row1.Find(`[data-compare-cell="oval-r"]`).Text())
			if cmpStatus == string(fit.StatusReached) {
				for _, targetKind := range []string{"brp", "grip"} {
					if st, _ := bikeDoc.Find(fmt.Sprintf(`[data-target=%q]`, targetKind)).Attr("data-target-status"); st != "pass" {
						t.Errorf("inspected reached row [data-target=%q] status = %q, want pass", targetKind, st)
					}
				}
			}

			// Candidate builds row #1 on /bike matches /compare row #1.
			build1 := bikeDoc.Find(`tr[data-build-rank="1"]`)
			if build1.Length() != 1 {
				t.Fatalf("missing tr[data-build-rank=1] on /bike")
			}
			if got, _ := build1.Find(`[data-fit-status]`).Attr("data-fit-status"); got != cmpStatus {
				t.Errorf("build #1 status = %q, want %q", got, cmpStatus)
			}
			if got := strings.TrimSpace(build1.Find(`[data-build-cell="oval-r"]`).Text()); got != cmpOvalR {
				t.Errorf("build #1 oval-r = %q, want %q", got, cmpOvalR)
			}
			if got := strings.TrimSpace(build1.Find(`[data-build-cell="stem"]`).Text()); got != strings.TrimSpace(row1.Find(`[data-compare-cell="stem"]`).Text()) {
				t.Errorf("build #1 stem = %q, want %q", got, row1.Find(`[data-compare-cell="stem"]`).Text())
			}
			if got := strings.TrimSpace(build1.Find(`[data-build-cell="spacers"]`).Text()); got != strings.TrimSpace(row1.Find(`[data-compare-cell="spacers"]`).Text()) {
				t.Errorf("build #1 spacers = %q, want %q", got, row1.Find(`[data-compare-cell="spacers"]`).Text())
			}
		})
	}
}

func TestCompareHTMLAccessibilityAndNoJS(t *testing.T) {
	for _, tc := range []struct {
		rawPath    string
		wantStatus int
	}{
		{"/compare", http.StatusOK},
		{"/compare?target.brp.x_mm=", http.StatusBadRequest},
	} {
		t.Run(tc.rawPath, func(t *testing.T) {
			status, doc := loadCompareDoc(t, tc.rawPath, comparePageFrames...)
			if status != tc.wantStatus {
				t.Fatalf("status = %d, want %d", status, tc.wantStatus)
			}
			if n := doc.Find(`form.controls[method="get"][action="/compare"]`).Length(); n != 1 {
				t.Errorf("found %d GET forms targeting /compare, want 1", n)
			}
			if n := doc.Find("script").Length(); n != 0 {
				t.Errorf("found %d <script> tags, want 0", n)
			}
			if n := doc.Find("[style]").Length(); n != 0 {
				t.Errorf("found %d [style] attributes, want 0", n)
			}
			for _, attr := range []string{"onclick", "onchange", "onsubmit"} {
				if n := doc.Find(fmt.Sprintf("[%s]", attr)).Length(); n != 0 {
					t.Errorf("found %d [%s] attributes, want 0", n, attr)
				}
			}
			doc.Find("form.controls fieldset").Each(func(i int, fs *goquery.Selection) {
				leg := fs.ChildrenFiltered("legend")
				if leg.Length() != 1 || strings.TrimSpace(leg.Text()) == "" {
					t.Errorf("fieldset %d missing non-empty direct <legend>", i)
				}
			})
			doc.Find("[aria-describedby]").Each(func(i int, el *goquery.Selection) {
				rawIDs, _ := el.Attr("aria-describedby")
				for id := range strings.FieldsSeq(rawIDs) {
					if doc.Find("#"+id).Length() == 0 {
						t.Errorf("element %d references missing aria-describedby #%s", i, id)
					}
				}
			})
			doc.Find("table.data-table").Each(func(i int, tbl *goquery.Selection) {
				capSel := tbl.Find("caption")
				if capSel.Length() != 1 || strings.TrimSpace(capSel.Text()) == "" {
					t.Errorf("table %d missing non-empty <caption>", i)
				}
				tbl.Find("thead th").Each(func(j int, th *goquery.Selection) {
					if scope, _ := th.Attr("scope"); scope != "col" {
						t.Errorf("table %d th %d scope = %q, want col", i, j, scope)
					}
					if strings.TrimSpace(th.Text()) == "" {
						t.Errorf("table %d th %d is empty", i, j)
					}
				})
			})
			doc.Find(".table-scroll").Each(func(i int, sc *goquery.Selection) {
				if ti, _ := sc.Attr("tabindex"); ti != "0" {
					t.Errorf(".table-scroll %d tabindex = %q, want 0", i, ti)
				}
				if role, _ := sc.Attr("role"); role != "region" {
					t.Errorf(".table-scroll %d role = %q, want region", i, role)
				}
				lb, _ := sc.Attr("aria-labelledby")
				lbl, _ := sc.Attr("aria-label")
				if strings.TrimSpace(lb) == "" && strings.TrimSpace(lbl) == "" {
					t.Errorf(".table-scroll %d missing aria-labelledby or aria-label", i)
				}
			})
			if n := doc.Find("details summary").Find("h1, h2, h3, h4, h5, h6").Length(); n != 0 {
				t.Errorf("found %d heading(s) inside details summary, want 0", n)
			}
		})
	}
}

func TestFormatPlacedOffset(t *testing.T) {
	for _, tc := range []struct {
		missX, missY float64
		want         string
	}{
		{0, 0, "On target"},
		{0.04, -0.04, "On target"},
		{-5.3, 0, "5.3 mm fwd"},
		{4.2, 0, "4.2 mm back"},
		{0, -2.0, "2.0 mm high"},
		{0, 6.5, "6.5 mm low"},
		{-10.0, -2.0, "10.0 mm fwd, 2.0 mm high"},
		{8.8, -3.6, "8.8 mm back, 3.6 mm high"},
		{27.1, 13.9, "27.1 mm back, 13.9 mm low"},
		{-1.5, 3.2, "1.5 mm fwd, 3.2 mm low"},
	} {
		if got := formatPlacedOffset(tc.missX, tc.missY); got != tc.want {
			t.Errorf("formatPlacedOffset(%v, %v) = %q, want %q", tc.missX, tc.missY, got, tc.want)
		}
	}
}

func TestBrpFitNote(t *testing.T) {
	for _, tc := range []struct {
		name         string
		railOffset   float64
		insertion    float64
		missX, missY float64
		rearLimited  bool
		want         string
	}{
		{"on target", 0, 165, 0, 0, false, ""},
		{"sub-threshold noise when not limited", 15, 165, -0.02, 0.01, false, ""},
		{"sub-threshold miss when rear limited", -15, 165, -0.03, 0, true, "rail maxed back"},
		{"rail maxed back", -15, 165, -5.3, 0, true, "rail maxed back"},
		{"rail maxed fwd", 15, 165, 5.3, 0, true, "rail maxed fwd"},
		{"post maxed out", 3, 100, 0, 6.0, true, "post maxed out"},
		{"post bottomed out", 3, 250, 0, -4.0, true, "post bottomed out"},
		{"rail and post combined", -15, 100, -4.0, 6.0, true, "rail maxed back, post maxed out"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			placement := assembly.Placement{
				Bounds: assembly.BuildBounds{
					SeatpostInsertion: bounds.BoundStatus{Value: tc.insertion, Min: 100, Max: 250},
					SaddleRailOffset:  bounds.BoundStatus{Value: tc.railOffset, Min: -15, Max: 15},
				},
			}
			got := brpFitNote(placement, tc.missX, tc.missY, tc.rearLimited)
			if got != tc.want {
				t.Errorf("brpFitNote = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCompareSubTenthRearLimitNeverSaysOnTarget(t *testing.T) {
	spec := frameSpec{"otso-fenrir-stainless", "L", "lithic_carbon_mountain-495x44"}
	// Place the saddle at its rearward rail stop (-10 mm on setback_0) and set the
	// BRP target 0.03 mm further rearward at the exact same height.
	atStop := mustPlace(t, mustBike(t, "frame=otso-fenrir-stainless&size=L&build.fork=lithic_carbon_mountain-495x44&build.seatpost=setback_0&build.post_insert_mm=180&build.rail_offset_mm=-10&build.rail_pitch_deg=5"))
	stopBrp := atStop.Saddle.BRP.Origin()
	targetQuery := fmt.Sprintf("build.seatpost=setback_0&target.brp.x_mm=%.6f&target.brp.y_mm=%.6f", stopBrp.X()-0.03, stopBrp.Y())

	status, doc := loadCompareDoc(t, "/compare?"+targetQuery, spec)
	if status != http.StatusOK {
		t.Fatalf("GET /compare status = %d, want 200", status)
	}
	row := doc.Find(`tr[data-compare-rank="1"]`)
	if got, _ := row.Find(`[data-fit-status]`).Attr("data-fit-status"); got != string(fit.StatusRearLimit) {
		t.Fatalf("status = %q, want %q", got, fit.StatusRearLimit)
	}
	brpCell := row.Find(`[data-compare-cell="brp-fit"]`)
	if got := strings.TrimSpace(brpCell.Find(`.fit-primary`).Text()); got != "< 0.1 mm fwd" {
		t.Errorf("brp-fit primary = %q, want %q", got, "< 0.1 mm fwd")
	}
	if got := strings.TrimSpace(brpCell.Find(`.fit-note`).Text()); got != "rail maxed back" {
		t.Errorf("brp-fit note = %q, want %q", got, "rail maxed back")
	}
	if title, _ := brpCell.Attr("title"); !strings.Contains(title, "-0.03") {
		t.Errorf("brp-fit title = %q, want sub-tenth miss -0.03", title)
	}
}

func TestCompareBinaryHavokRailLimitCouplesGrip(t *testing.T) {
	status, doc := loadCompareDoc(t, "/compare?target.brp.x_mm=-212.5&target.brp.y_mm=713.71&target.grip.x_mm=453.8&target.grip.y_mm=743", frameSpec{"binary-havok", "L", "sid_d1_100"})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	fit1 := doc.Find(`tr[data-compare-rank="1"]`)
	brp := fit1.Find(`[data-compare-cell="brp-fit"]`)
	if got := strings.TrimSpace(brp.Find(`.fit-note`).Text()); got != "rail maxed back" {
		t.Errorf("brp-fit note = %q, want rail maxed back", got)
	}
	// The saddle stops short of its BRP target at exact target height, and the
	// HandGrip target moves with it. Check the grip readouts against the inspected bike.
	href, _ := fit1.Find(`a[data-compare-inspect]`).Attr("href")
	u, err := url.Parse(href)
	if err != nil {
		t.Fatalf("parse inspect link %q: %v", href, err)
	}
	res, err := mustBike(t, u.RawQuery).Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	saddle, hands := res.Placement.Saddle.BRP.Origin(), res.Placement.Handlebar.HandGrip.Origin()
	missX := 453.8 + saddle.X() - (-212.5) - hands.X()
	missY := 743 + saddle.Y() - 713.71 - hands.Y()
	brpMissX, brpMissY := -212.5-saddle.X(), 713.71-saddle.Y()
	if brpMissX >= -10 || math.Abs(brpMissY) > 1e-6 {
		t.Errorf("BRP miss = (%.4f, %.4f) mm, want X beyond -10 mm and exact Y", brpMissX, brpMissY)
	}
	if got, want := strings.TrimSpace(brp.Find(`.fit-primary`).Text()), formatPlacedOffset(brpMissX, brpMissY); got != want {
		t.Errorf("brp-fit primary = %q, want %q", got, want)
	}
	wantTitle := fmt.Sprintf("target − placed (%+.1f, %+.1f) mm", brpMissX, brpMissY)
	if got, _ := brp.Attr("title"); got != wantTitle {
		t.Errorf("brp-fit title = %q, want %q", got, wantTitle)
	}
	grip := fit1.Find(`[data-compare-cell="grip-fit"]`)
	if got, want := strings.TrimSpace(grip.Text()), formatPlacedOffset(missX, missY); got != want {
		t.Errorf("grip-fit = %q, want %q", got, want)
	}
	want := fmt.Sprintf("Oval R %.2f · target − placed (%+.1f, %+.1f) mm (%.1f mm)", res.Builds.Builds[0].GripR(), missX, missY, math.Hypot(missX, missY))
	if got, _ := grip.Attr("title"); got != want {
		t.Errorf("grip-fit title = %q, want %q", got, want)
	}
}

func TestFormatRailPosition(t *testing.T) {
	for _, tc := range []struct {
		offset, limit float64
		want          string
	}{
		{0, 15, "Centered"},
		{5.0, 15, "Centered"},
		{-5.0, 15, "Centered"},
		{5.1, 15, "Shifted fwd"},
		{14.9, 15, "Shifted fwd"},
		{-5.1, 15, "Shifted back"},
		{-14.9, 15, "Shifted back"},
		{15.0, 15, "Max fwd"},
		{-15.0, 15, "Max back"},
	} {
		if got := formatRailPosition(tc.offset, tc.limit); got != tc.want {
			t.Errorf("formatRailPosition(%v, %v) = %q, want %q", tc.offset, tc.limit, got, tc.want)
		}
	}
}

func TestCompareAndInspectorWarnForExactSaddleFit(t *testing.T) {
	spec := frameSpec{"otso-fenrir-stainless", "L", "enve_mountain_boost-490x44"}
	const post = "build.seatpost=setback_0"
	bikeQuery := fmt.Sprintf("frame=%s&size=%s&build.fork=%s&%s", spec.frame, spec.size, spec.fork, post)
	placed := mustPlace(t, mustBike(t, bikeQuery+"&build.post_insert_mm=130&target.brp.x_mm=&target.brp.y_mm=&target.grip.x_mm=&target.grip.y_mm="))
	brp := placed.Saddle.BRP.Origin()
	target := fmt.Sprintf("target.brp.x_mm=%.10f&target.brp.y_mm=%.10f", brp.X(), brp.Y())
	compareTarget := fmt.Sprintf("target.brp.x_mm=%.10f&target.brp.y_mm=%.10f", brp.X(), brp.Y())

	status, comparison := loadCompareDoc(t, "/compare?build.seatpost=setback_0&"+compareTarget, spec)
	if status != http.StatusOK {
		t.Fatalf("GET /compare status = %d", status)
	}
	fit := comparison.Find(`[data-compare-rank="1"]`)
	if got := fit.Find(`[data-compare-cell="brp-fit"] .fit-primary`).Text(); got != "On target" {
		t.Errorf("comparison BRP fit = %q, want On target", got)
	}
	const want = "Check seatpost insertion · 30.0 mm to minimum insertion (limits approximate, ±5 mm)"
	if got := fit.Find(`[data-note="post-insertion-warning"]`).Text(); got != want {
		t.Errorf("comparison warning = %q, want %q", got, want)
	}
	if n := comparison.Find(`[data-breakdown-attr="Seatpost insertion"]`).Length(); n != 0 {
		t.Errorf("comparison has %d insertion score cells", n)
	}

	bike := loadBikeDoc(t, "/bike?"+bikeQuery+"&build.post_insert_mm=180&target.grip.x_mm=&target.grip.y_mm=&"+target)
	if got := bike.Find(`[data-note="fitted-post-insertion-warning"]`).Text(); got != want {
		t.Errorf("inspector fitted warning = %q, want %q", got, want)
	}
	if n := bike.Find(`[data-note="post-insertion-warning"]`).Length(); n != 0 {
		t.Errorf("unexpected warning for the selected insertion")
	}
}

func TestPostInsertionWarningWithNoRemainingTravel(t *testing.T) {
	got := postInsertionWarning(bounds.BoundStatus{Value: 100, Min: 100, Max: 100})
	const want = "Check seatpost insertion · 0.0 mm to minimum insertion, 0.0 mm to maximum insertion (limits approximate, ±5 mm)"
	if got != want {
		t.Errorf("warning = %q, want %q", got, want)
	}
}

func TestCompareAndInspectorSaddleRailWarning(t *testing.T) {
	spec := frameSpec{"otso-fenrir-stainless", "L", "enve_mountain_boost-490x44"}
	const post = "build.seatpost=setback_0"
	bikeQuery := fmt.Sprintf("frame=%s&size=%s&build.fork=%s&%s&build.post_insert_mm=180", spec.frame, spec.size, spec.fork, post)
	placed := mustPlace(t, mustBike(t, bikeQuery+"&build.rail_offset_mm=-7&target.brp.x_mm=&target.brp.y_mm=&target.grip.x_mm=&target.grip.y_mm="))
	brp := placed.Saddle.BRP.Origin()
	target := fmt.Sprintf("target.brp.x_mm=%.10f&target.brp.y_mm=%.10f", brp.X(), brp.Y())
	compareTarget := fmt.Sprintf("target.brp.x_mm=%.10f&target.brp.y_mm=%.10f", brp.X(), brp.Y())

	const want = "Check saddle rail slide · 3.0 mm to rearward stop"
	status, comparison := loadCompareDoc(t, "/compare?build.seatpost=setback_0&"+compareTarget, spec)
	if status != http.StatusOK {
		t.Fatalf("GET /compare status = %d", status)
	}
	fit := comparison.Find(`[data-compare-rank="1"]`)
	if got := fit.Find(`[data-compare-cell="rail"] [data-note="saddle-rail-warning"]`).Text(); got != want {
		t.Errorf("comparison warning = %q, want %q", got, want)
	}

	bike := loadBikeDoc(t, "/bike?"+bikeQuery+"&build.rail_offset_mm=0&target.grip.x_mm=&target.grip.y_mm=&"+target)
	if got := bike.Find(`[data-note="fitted-saddle-rail-warning"]`).Text(); got != want {
		t.Errorf("inspector fitted warning = %q, want %q", got, want)
	}
	if n := bike.Find(`[data-note="saddle-rail-warning"]`).Length(); n != 0 {
		t.Errorf("unexpected warning for the selected rail offset")
	}
}

// TestCompareRowPlacesForkAtSetSag checks a /compare row shows its fork at the
// dynamic length the query's sag gives, and that its inspect link opens the
// same bike.
func TestCompareRowPlacesForkAtSetSag(t *testing.T) {
	for _, tc := range []struct {
		fork    string
		sagPct  string
		forkDim string
	}{
		{"sid_d1_100", "15", "(489.5/44)"},
		{"sid_d1_100", "20", "(484.5/44)"},
		{"sid_d1_110", "15", "(498/44)"},
		{"sid_d1_110", "20", "(492.5/44)"},
		{"sid_d1_120", "20", "(500.5/44)"},
	} {
		sag := "settings.sag_pct." + tc.fork + "=" + tc.sagPct
		status, doc := loadCompareDoc(t, "/compare?"+sag, frameSpec{"otso-fenrir-stainless", "L", tc.fork})
		if status != http.StatusOK {
			t.Fatalf("%s: GET /compare status = %d", sag, status)
		}
		assertCompareRowShowsBike(t, doc, 1)
		got := strings.TrimSpace(doc.Find(`tr[data-compare-rank="1"] [data-compare-cell="fork"]`).Text())
		if !strings.HasSuffix(got, tc.forkDim) {
			t.Errorf("%s: fork cell = %q, want it to end with %s", sag, got, tc.forkDim)
		}
	}
}
