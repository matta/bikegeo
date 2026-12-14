// Tests that the workbench requires the grip oval setting and carries it on
// every link and form it renders.

package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// gripOvalPaths are the grip oval's dotted paths in a bike or compare query.
var gripOvalPaths = []string{"settings.grip_oval.semi_minor_mm", "settings.grip_oval.semi_major_mm", "settings.grip_oval.major_axis_heading_deg"}

// servePage serves path exactly as written, adding no setting.
func servePage(t *testing.T, path string) (int, *goquery.Document) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+path, nil)
	rec := httptest.NewRecorder()
	newHandler(trimmedFrames(t, krampusXLFox34)).ServeHTTP(rec, req)
	doc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("parse HTML for %s: %v", path, err)
	}
	return rec.Code, doc
}

func TestMissingGripOvalIsAnErrorPageThatRecovers(t *testing.T) {
	for _, route := range []string{"/bike", "/compare"} {
		for _, key := range gripOvalPaths {
			q := document.Flatten(querytest.BikeWithEntrySags(query.StartBike()))
			if route == "/compare" {
				q = document.Flatten(query.StartCompare())
			}
			want := key + ": required"
			q.Del(key)
			path := route + "?" + q.Encode()
			status, doc := servePage(t, path)
			if status != http.StatusBadRequest {
				t.Errorf("GET %s status = %d, want 400", path, status)
			}
			if msg := doc.Find("#form-error").Text(); !strings.Contains(msg, want) {
				t.Errorf("GET %s error = %q, want it to name %s", path, msg, key)
			}
			input := doc.Find(`input[name="` + key + `"]`)
			if got, _ := input.Attr("aria-invalid"); got != "true" {
				t.Errorf("GET %s: %s aria-invalid = %q, want true", path, key, got)
			}
			// A missing required value is not filled in for the rider.
			if got, _ := input.Attr("value"); route == "/bike" && got != "" {
				t.Errorf("GET %s: %s is prefilled with %q, want empty", path, key, got)
			}
		}
	}
}

// Every internal link and form a page renders carries the grip oval the page
// was asked for, so following one never drops or resets the setting.
func TestPagesCarryGripOvalOnLinksAndForms(t *testing.T) {
	custom := []string{"5", "8.5", "30"}
	entryOval := []string{"10", "20", "60"}
	customOval := query.GripOvalSetting{SemiMinorMm: 5, SemiMajorMm: 8.5, MajorAxisHeadingDeg: 30}
	customBike := bikeWith(func(q *query.Bike) { q.Settings.GripOval = customOval })
	customCompare := compareWith(func(q *query.Compare) { q.Settings.GripOval = customOval })
	for _, path := range []string{
		bikePath(customBike),
		bikePath(customBike) + "&view.diagram=stem",
		comparePath(customCompare),
	} {
		status, doc := servePage(t, path)
		if status != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, status)
		}
		for i, key := range gripOvalPaths {
			got, _ := doc.Find(`form.controls input[name="` + key + `"]`).Attr("value")
			if strings.TrimSuffix(got, ".0") != custom[i] {
				t.Errorf("GET %s: form %s = %q, want %s", path, key, got, custom[i])
			}
		}
		links := doc.Find(`a[href^="/"]`)
		if links.Length() == 0 {
			t.Fatalf("GET %s renders no links", path)
		}
		links.Each(func(_ int, a *goquery.Selection) {
			href, _ := a.Attr("href")
			u, err := url.Parse(href)
			if err != nil {
				t.Fatalf("parse %q: %v", href, err)
			}
			// Navigation and reset links are entry links; all others keep the
			// page's own setting.
			want := custom
			id, _ := a.Attr("id")
			preset, _ := a.Attr("data-preset")
			if a.Closest("nav.site-nav").Length() > 0 || id == "preset-defaults" || preset == "error-reset" {
				want = entryOval
			}
			for i, key := range gripOvalPaths {
				if got := u.Query().Get(key); got != want[i] {
					t.Errorf("GET %s: link %q has %s=%q, want %q", path, href, key, got, want[i])
				}
			}
		})
	}
}
