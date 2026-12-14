package web

import (
	"fmt"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/pose"
)

// dynPt returns the dynamic world point (x, y) mm from BB.
func dynPt(x, y float64) pose.Point {
	return bounds.UnsafeDynamicPoint(x, y)
}

// rejectedFieldText is a value no query field accepts.
const rejectedFieldText = "nope"

// queryFieldPaths returns the dotted path of every value the query type of
// zero holds, with the sag map's key replaced by each of sagForkIDs.
func queryFieldPaths(t *testing.T, zero any, sagForkIDs []string) []string {
	t.Helper()
	var paths []string
	for _, field := range document.Fields(zero) {
		switch {
		case field.Kind == document.KindSection:
		case field.Keyed:
			for _, id := range sagForkIDs {
				paths = append(paths, strings.Replace(field.Path, document.KeyPlaceholder, id, 1))
			}
		default:
			paths = append(paths, field.Path)
		}
	}
	if len(paths) == 0 {
		t.Fatalf("%T has no fields", zero)
	}
	return paths
}

// assertFieldRejected checks that the error page doc has exactly one control
// named path, marks it invalid, and shows rejectedFieldText in it.
func assertFieldRejected(t *testing.T, doc *goquery.Document, path string) {
	t.Helper()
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
	if !strings.Contains(echoed, rejectedFieldText) {
		t.Errorf("input shows %q, want the rejected text %q", echoed, rejectedFieldText)
	}
}
