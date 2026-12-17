package condition_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/condition"
)

// box is a hand-written row. A field left unset is a missing value.
type box struct {
	width  clause.Optional[float64]
	depth  clause.Optional[float64]
	weight clause.Optional[float64]
	label  clause.Optional[string]
	kind   clause.Optional[string]
	sealed clause.Optional[bool]
}

func width(b *box) clause.Optional[float64] { return b.width }
func label(b *box) clause.Optional[string]  { return b.label }
func sealed(b *box) clause.Optional[bool]   { return b.sealed }

// boxes has columns of each type, of which kind allows only some texts, and
// three yes-or-no columns that read the same from every row, for truth tables:
// t is yes, f is no, and u is missing. The two sides have names one letter apart.
var boxes = condition.NewColumns(
	condition.NewNumberColumn("box.width_cm", "length", width),
	condition.NewNumberColumn("depth", "length", func(b *box) clause.Optional[float64] { return b.depth }),
	condition.NewNumberColumn("side_a", "length", width),
	condition.NewNumberColumn("side_b", "length", width),
	condition.NewNumberColumn("weight", "mass", func(b *box) clause.Optional[float64] { return b.weight }),
	condition.NewTextColumn("label", nil, label),
	condition.NewTextColumn("kind", []string{"plain", "striped"}, func(b *box) clause.Optional[string] { return b.kind }),
	condition.NewYesNoColumn("sealed", sealed),
	condition.NewYesNoColumn("t", func(*box) clause.Optional[bool] { return clause.Present(true) }),
	condition.NewYesNoColumn("f", func(*box) clause.Optional[bool] { return clause.Present(false) }),
	condition.NewYesNoColumn("u", func(*box) clause.Optional[bool] { return clause.Missing[bool]() }),
)

// outcome is "t", "f", or "u" when text is true, false, or undecided for row.
// Holds alone can't tell the last two apart, but "not" of a false condition
// holds and "not" of an undecided one doesn't.
func outcome(t *testing.T, text string, row box) string {
	t.Helper()
	holds := func(text string) bool {
		parsed, err := condition.Parse(boxes, text)
		if err != nil {
			t.Fatalf("Parse(%q): %v", text, err)
		}
		return parsed.Holds(&row)
	}
	isTrue, isFalse := holds(text), holds("not ("+text+")")
	switch {
	case isTrue && isFalse:
		t.Fatalf("%q and its negation both hold", text)
	case isTrue:
		return "t"
	case isFalse:
		return "f"
	}
	return "u"
}

// TestLogic checks SQL's three-valued truth tables, then its precedence with
// conditions whose outcome differs under any other grouping.
func TestLogic(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"t and t", "t"}, {"t and f", "f"}, {"t and u", "u"},
		{"f and t", "f"}, {"f and f", "f"}, {"f and u", "f"},
		{"u and t", "u"}, {"u and f", "f"}, {"u and u", "u"},
		{"t or t", "t"}, {"t or f", "t"}, {"t or u", "t"},
		{"f or t", "t"}, {"f or f", "f"}, {"f or u", "u"},
		{"u or t", "t"}, {"u or f", "u"}, {"u or u", "u"},
		{"not t", "f"}, {"not f", "t"}, {"not u", "u"}, {"not not t", "t"},

		{"t or t and f", "t"}, {"(t or t) and f", "f"},
		{"f and t or t", "t"}, {"f and (t or t)", "f"},
		{"not f or t", "t"}, {"not (f or t)", "f"},
		{"not f and f", "f"}, {"not (f and f)", "t"},
		{"NOT f And (f oR t)", "t"},
	} {
		if got := outcome(t, tc.text, box{}); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.text, got, tc.want)
		}
	}
}

func TestTests(t *testing.T) {
	full := box{
		width: clause.Present(60.0), depth: clause.Present(70.0), weight: clause.Present(60.0),
		label: clause.Present("it's"), kind: clause.Present("plain"), sealed: clause.Present(true),
	}
	for _, tc := range []struct {
		text        string
		full, empty string // the outcomes for full and for a box with no values
	}{
		{"box.width_cm = 60", "t", "u"}, {"box.width_cm = 60.5", "f", "u"},
		{"box.width_cm <> 60", "f", "u"}, {"box.width_cm != 61", "t", "u"},
		{"box.width_cm < 60", "f", "u"}, {"box.width_cm < 61", "t", "u"},
		{"box.width_cm <= 60", "t", "u"}, {"box.width_cm <= 59", "f", "u"},
		{"box.width_cm > 60", "f", "u"}, {"box.width_cm > 59", "t", "u"},
		{"box.width_cm >= 60", "t", "u"}, {"box.width_cm >= 61", "f", "u"},
		{"59 < box.width_cm", "t", "u"}, {"61<box.width_cm", "f", "u"},
		{"box.width_cm > -60", "t", "u"}, {"box.width_cm = + 6e+1", "t", "u"}, {"box.width_cm > .5", "t", "u"},
		{"label = 'it''s'", "t", "u"}, {"label = 'It''s'", "f", "u"},
		{"label > 'Z'", "t", "u"}, {"label < 'it'", "f", "u"}, {"label <> ''", "t", "u"},
		{"sealed", "t", "u"}, {"not sealed", "f", "u"},
		{"box.width_cm is null", "f", "t"}, {"box.width_cm IS NOT NULL", "t", "f"},
		{"label is null", "f", "t"}, {"sealed is not null", "t", "f"},
		{"not box.width_cm = 60", "f", "u"},

		{"box.width_cm < depth", "t", "u"}, {"depth <= box.width_cm", "f", "u"},
		{"box.width_cm in (50, 60)", "t", "u"}, {"box.width_cm IN (50, -60)", "f", "u"},
		{"box.width_cm not in (60)", "f", "u"}, {"box.width_cm NOT IN (50, depth)", "t", "u"},
		{"70 in (box.width_cm, depth)", "t", "u"}, {"label in ('a', 'it''s')", "t", "u"},
		{"box.width_cm between 60 and 61", "t", "u"}, {"box.width_cm between 59 and 60", "t", "u"},
		{"box.width_cm between 60 and 60", "t", "u"}, {"box.width_cm between 61 and depth", "f", "u"},
		{"box.width_cm not between 60 and 70", "f", "u"}, {"box.width_cm not between 61 and 70", "t", "u"},
		{"65 between box.width_cm and depth", "t", "u"}, {"label between 'i' and 'j'", "t", "u"},

		// The first "and" belongs to the range, and "not" covers one test.
		{"box.width_cm between 1 and 70 and f", "f", "f"}, {"box.width_cm between 1 and 5 or t", "t", "t"},
		{"f and box.width_cm between 1 and 70 or t", "t", "t"},
		{"not box.width_cm between 1 and 5 and t", "t", "u"}, {"not box.width_cm in (60) or t", "t", "t"},
		{"not box.width_cm not in (60)", "t", "u"},

		// Only a test for equality checks the allowed texts.
		{"kind = 'plain'", "t", "u"}, {"'striped' <> kind", "t", "u"}, {"kind in ('plain', 'striped')", "t", "u"},
		{"kind < 'q'", "t", "u"}, {"'q' >= kind", "t", "u"}, {"kind between 'a' and 'q'", "t", "u"},
	} {
		if got := outcome(t, tc.text, full); got != tc.full {
			t.Errorf("%s on a full row: got %s, want %s", tc.text, got, tc.full)
		}
		if got := outcome(t, tc.text, box{}); got != tc.empty {
			t.Errorf("%s on an empty row: got %s, want %s", tc.text, got, tc.empty)
		}
	}
}

// TestMissingInListsAndRanges checks "in" and "between" where only an entry or
// an end is missing, against the comparisons each stands for worked by hand.
func TestMissingInListsAndRanges(t *testing.T) {
	row := box{width: clause.Present(0.5)} // depth is missing
	for _, tc := range []struct{ text, want string }{
		{"box.width_cm between 1 and depth", "f"}, {"box.width_cm not between 1 and depth", "t"},
		{"box.width_cm between depth and 0", "f"}, {"box.width_cm between 0 and depth", "u"},
		{"box.width_cm not between 0 and depth", "u"},
		{"box.width_cm in (1, depth)", "u"}, {"box.width_cm not in (1, depth)", "u"},
		{"box.width_cm in (depth, 0.5)", "t"}, {"box.width_cm not in (0.5, depth)", "f"},
	} {
		if got := outcome(t, tc.text, row); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.text, got, tc.want)
		}
	}
}

// checkRejection parses text, which must fail with the given problem, offset,
// and suggestion.
func checkRejection(t *testing.T, text string, problem condition.Problem, offset int, suggestion string) {
	t.Helper()
	_, err := condition.Parse(boxes, text)
	var got *condition.Error
	if !errors.As(err, &got) {
		t.Errorf("%s: got error %v, want a *condition.Error", text, err)
		return
	}
	if got.Problem != problem || got.Offset != offset || got.Suggestion != suggestion {
		t.Errorf("%s: got %s at %d suggesting %q, want %s at %d suggesting %q (%v)",
			text, got.Problem, got.Offset, got.Suggestion, problem, offset, suggestion, err)
	}
	if !strings.Contains(err.Error(), suggestion) {
		t.Errorf("%s: message %q leaves out the suggestion %q", text, err, suggestion)
	}
}

func TestSuggestions(t *testing.T) {
	for _, tc := range []struct {
		text       string
		problem    condition.Problem
		offset     int
		suggestion string
	}{
		{"Label = 'a'", condition.UnknownColumn, 0, "label"},
		{"T", condition.UnknownColumn, 0, "t"},
		{"lable = 'a'", condition.UnknownColumn, 0, "label"},
		{"labels = 'a'", condition.UnknownColumn, 0, "label"},
		{"depth > box.width", condition.UnknownColumn, 8, "box.width_cm"},
		{"volume > 5", condition.UnknownColumn, 0, ""},
		{"side_c > 5", condition.UnknownColumn, 0, ""}, // as close to side_a as to side_b
		{"BOX > 5", condition.UnknownColumn, 0, "box.width_cm"},
		{"bo > 5", condition.UnknownColumn, 0, ""},
		{"side > 5", condition.UnknownColumn, 0, ""},
		{"kind = 'Plain'", condition.UnknownValue, 7, "plain"},
		{"'plan' != kind", condition.UnknownValue, 0, "plain"},
		{"kind <> 'stripd'", condition.UnknownValue, 8, "striped"},
		{"kind in ('plain', 'strped')", condition.UnknownValue, 18, "striped"},
		{"kind not in ('dotted')", condition.UnknownValue, 13, ""},
	} {
		checkRejection(t, tc.text, tc.problem, tc.offset, tc.suggestion)
	}
}

func TestRejections(t *testing.T) {
	for _, tc := range []struct {
		text    string
		problem condition.Problem
		offset  int
	}{
		{"", condition.UnexpectedText, 0},
		{"t and", condition.UnexpectedText, 5},
		{"t f", condition.UnexpectedText, 2},
		{"(t or f", condition.UnexpectedText, 7},
		{"t)", condition.UnexpectedText, 1},
		{"label like 'a'", condition.UnexpectedText, 6},
		{"label not null", condition.UnexpectedText, 6},
		{"label == 'a'", condition.UnexpectedText, 7},
		{"label ≤ 'a'", condition.UnexpectedText, 6},
		{`label = "a"`, condition.UnexpectedText, 8},
		{"label is 'a'", condition.UnexpectedText, 9},
		{"1 < box.width_cm < 5", condition.UnexpectedText, 17},
		{"label = 'a''", condition.UnterminatedText, 8},
		{"box.width_cm > 60cm", condition.InvalidNumber, 15},
		{"box.width_cm > -0x10", condition.InvalidNumber, 16},
		{"box.width_cm > 1e999", condition.InvalidNumber, 15},

		{"box.width_cm + 1 > 5", condition.Unsupported, 13},
		{"box.width_cm > 5 * 2", condition.Unsupported, 17},
		{"box.width_cm > -box.width_cm", condition.Unsupported, 15},
		{"box.width_cm > (5)", condition.Unsupported, 15},
		{"abs(box.width_cm) > 5", condition.Unsupported, 0},
		{"label = kind", condition.Unsupported, 8},
		{"label in ('a', kind)", condition.Unsupported, 15},

		{"depth in 5", condition.UnexpectedText, 9},
		{"depth in (5 6)", condition.UnexpectedText, 12},
		{"depth in (5,)", condition.UnexpectedText, 12},
		{"depth in ()", condition.EmptyList, 9},
		{"depth not in ( )", condition.EmptyList, 13},
		{"depth between 1 or 5", condition.UnexpectedText, 16},
		{"depth between 1", condition.UnexpectedText, 15},
		{"depth between 5 and 1", condition.UpsideDownRange, 14},
		{"depth not between 1 and -1", condition.UpsideDownRange, 18},
		{"depth = weight", condition.MismatchedQuantities, 8},
		{"depth in (5, weight)", condition.MismatchedQuantities, 13},
		{"depth between 5 and weight", condition.MismatchedQuantities, 20},

		{"label = a", condition.UnknownColumn, 8},
		{"t and box.width_cm", condition.ValueAlone, 6},
		{"label = 'a' or 'b'", condition.ValueAlone, 15},
		{"t or 1 = 1", condition.NoColumn, 5},
		{"1 is null", condition.NoColumn, 0},
		{"1 in (depth, 1)", condition.NoColumn, 0},
		{"1 between 0 and depth", condition.NoColumn, 0},

		{"label = null", condition.ComparedWithNull, 8},
		{"NULL <> label", condition.ComparedWithNull, 0},
		{"depth not in (5, null)", condition.ComparedWithNull, 17},
		{"depth between null and 5", condition.ComparedWithNull, 14},
		{"sealed not in (5)", condition.ComparedYesNo, 0},
		{"depth in (sealed)", condition.ComparedYesNo, 10},
		{"depth in (5, 'a')", condition.MismatchedTypes, 13},
		{"depth between 5 and 'a'", condition.MismatchedTypes, 20},
		{"sealed = true", condition.ComparedYesNo, 0},
		{"not sealed = f", condition.ComparedYesNo, 4},
		{"label = sealed", condition.ComparedYesNo, 8},
		{"label = True", condition.ComparedYesNo, 8},
		{"box.width_cm = '60'", condition.MismatchedTypes, 15},
		{"60 = label", condition.MismatchedTypes, 5},

		// Two mistakes: the first is the one reported.
		{"x = 'a", condition.UnknownColumn, 0},
		{"depth in ('a', null)", condition.MismatchedTypes, 10},
	} {
		checkRejection(t, tc.text, tc.problem, tc.offset, "")
	}
}

func TestColumnPanics(t *testing.T) {
	named := func(names ...string) func() {
		return func() {
			var columns []condition.Column[box]
			for _, name := range names {
				columns = append(columns, condition.NewTextColumn(name, nil, label))
			}
			condition.NewColumns(columns...)
		}
	}
	named("a", "b", "A", "a.b", "_a1")() // none of these may panic
	const unnameable = "can't refer to a column"
	for name, tc := range map[string]struct {
		build   func()
		message string
	}{
		"repeated name":        {named("a", "b", "a"), "two columns are named"},
		"keyword":              {named("between"), unnameable},
		"keyword in capitals":  {named("Null"), unnameable},
		"name with a space":    {named("a b"), unnameable},
		"name with a hyphen":   {named("a-b"), unnameable},
		"name like a number":   {named("1a"), unnameable},
		"not from constructor": {func() { condition.NewColumns(condition.Column[box]{}) }, "column constructor"},
		"no name":              {named(""), "needs a name"},
		"no quantity":          {func() { condition.NewNumberColumn("a", "", width) }, "needs a quantity"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.Contains(got, tc.message) {
					t.Errorf("panic = %q, want one containing %q", got, tc.message)
				}
			}()
			tc.build()
		})
	}
}

// TestClauseColumnReadsTheSameValue checks that ordering by a column goes by the
// value its conditions test.
func TestClauseColumnReadsTheSameValue(t *testing.T) {
	column := condition.NewNumberColumn("width", "length", width)
	if got := column.ClauseColumn().Name(); got != column.Name() {
		t.Errorf("ClauseColumn().Name() = %q, want %q", got, column.Name())
	}
	selection, err := clause.NewTable(func(a, b *box) int { return 0 }).Select(clause.Query[box]{
		Order: []clause.OrderKey[box]{{Column: column.ClauseColumn(), Direction: clause.Descending}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []float64{1, 3, 2} {
		selection.Add(&box{width: clause.Present(size)})
	}
	var got []float64
	for _, row := range selection.Finish() {
		size, _ := row.width.Get()
		got = append(got, size)
	}
	if want := []float64{3, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("widths, largest first = %v, want %v", got, want)
	}
}
