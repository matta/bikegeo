package condition_test

import (
	"errors"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/condition"
)

// box is a hand-written row. A field left unset is a missing value.
type box struct {
	width  clause.Optional[float64]
	label  clause.Optional[string]
	sealed clause.Optional[bool]
}

func width(b *box) clause.Optional[float64] { return b.width }
func label(b *box) clause.Optional[string]  { return b.label }
func sealed(b *box) clause.Optional[bool]   { return b.sealed }

// boxes has one column of each type, and three yes-or-no columns that read the
// same from every row, for truth tables: t is yes, f is no, and u is missing.
var boxes = condition.NewColumns(
	condition.NewNumberColumn("box.width_cm", "length", width),
	condition.NewTextColumn("label", nil, label),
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
	full := box{width: clause.Present(60.0), label: clause.Present("it's"), sealed: clause.Present(true)}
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
	} {
		if got := outcome(t, tc.text, full); got != tc.full {
			t.Errorf("%s on a full row: got %s, want %s", tc.text, got, tc.full)
		}
		if got := outcome(t, tc.text, box{}); got != tc.empty {
			t.Errorf("%s on an empty row: got %s, want %s", tc.text, got, tc.empty)
		}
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
		{"box.width_cm = box.width_cm", condition.Unsupported, 15},
		{"label in ('a')", condition.Unsupported, 6},
		{"label not in ('a')", condition.Unsupported, 6},
		{"box.width_cm between 1 and 2", condition.Unsupported, 13},

		{"Label = 'a'", condition.UnknownColumn, 0},
		{"label = a", condition.UnknownColumn, 8},
		{"t and box.width_cm", condition.ValueAlone, 6},
		{"label = 'a' or 'b'", condition.ValueAlone, 15},
		{"t or 1 = 1", condition.NoColumn, 5},
		{"1 is null", condition.NoColumn, 0},

		{"label = null", condition.ComparedWithNull, 8},
		{"NULL <> label", condition.ComparedWithNull, 0},
		{"sealed = true", condition.ComparedYesNo, 0},
		{"not sealed = f", condition.ComparedYesNo, 4},
		{"label = sealed", condition.ComparedYesNo, 8},
		{"label = True", condition.ComparedYesNo, 8},
		{"box.width_cm = '60'", condition.MismatchedTypes, 15},
		{"60 = label", condition.MismatchedTypes, 5},

		// Two mistakes: the first is the one reported.
		{"x = 'a", condition.UnknownColumn, 0},
	} {
		_, err := condition.Parse(boxes, tc.text)
		var got *condition.Error
		if !errors.As(err, &got) {
			t.Errorf("%s: got error %v, want a *condition.Error", tc.text, err)
			continue
		}
		if got.Problem != tc.problem || got.Offset != tc.offset {
			t.Errorf("%s: got %s at %d, want %s at %d (%v)", tc.text, got.Problem, got.Offset, tc.problem, tc.offset, err)
		}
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
	for name, build := range map[string]func(){
		"repeated name":         named("a", "b", "a"),
		"keyword":               named("between"),
		"keyword in capitals":   named("Null"),
		"name with a space":     named("a b"),
		"name with a hyphen":    named("a-b"),
		"name like a number":    named("1a"),
		"column without a name": func() { condition.NewColumns(condition.Column[box]{}) },
		"no quantity":           func() { condition.NewNumberColumn("a", "", width) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("did not panic")
				}
			}()
			build()
		})
	}
}
