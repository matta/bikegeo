package query_test

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// sagParsers are the queries that take the sag key, each with a query that is
// complete once every suspension fork it evaluates has a sag. The bike query
// selects a suspension fork. Compare's sag setting is tested with its query
// document.
var sagParsers = []struct {
	name  string
	raw   string
	parse func(url.Values) error
}{
	{"bike", "fork=sid_d1_100", querytest.Bike},
	{"coverage", coverageSagQuery, querytest.Coverage},
}

const coverageSagQuery = "post=setback_25&brp_x=-219&brp_y=713.1&grip_x=481&grip_y=726"

// completeSagQuery is raw with every setting web entry links submit.
func completeSagQuery(t *testing.T, raw string, parse func(url.Values) error) url.Values {
	t.Helper()
	q := querytest.WithEntrySettings(mustParseQuery(t, raw), parse)
	if err := parse(q); err != nil {
		t.Fatalf("complete query %q: %v", q.Encode(), err)
	}
	return q
}

func assertSagError(t *testing.T, err error, forkID string, wants ...string) {
	t.Helper()
	var inputErr *query.InputError
	var sagErr *query.SagError
	if !errors.As(err, &inputErr) || inputErr.Field != query.SagKey || !errors.As(err, &sagErr) {
		t.Fatalf("error = %v, want a sag input error", err)
	}
	if sagErr.ForkID != forkID {
		t.Errorf("error names fork %q, want %q", sagErr.ForkID, forkID)
	}
	for _, want := range wants {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to contain %q", err, want)
		}
	}
}

func TestSuspensionForkWithoutSagIsAnError(t *testing.T) {
	for _, p := range sagParsers {
		for name, values := range map[string][]string{"absent": nil, "blank": {""}} {
			t.Run(p.name+"/"+name, func(t *testing.T) {
				q := completeSagQuery(t, p.raw, p.parse)
				others := slices.DeleteFunc(q[query.SagKey], func(v string) bool {
					return strings.HasPrefix(v, "sid_d1_100:")
				})
				q[query.SagKey] = append(others, values...)
				assertSagError(t, p.parse(q), "sid_d1_100", `"sid_d1_100" needs a seated sag`)
			})
		}
	}
}

func TestRejectedSagValues(t *testing.T) {
	const rigid = "lithic_carbon_mountain-495x44"
	for _, p := range sagParsers {
		for _, tc := range []struct {
			value  string
			forkID string
			want   string
		}{
			{rigid + ":20", rigid, "names rigid fork"},
			{"sid_d1_100:20", "sid_d1_100", "repeats fork"},
			{"nope:20", "nope", "does not evaluate"},
			{"sid_d1_100", "sid_d1_100", "must be <fork id>:<percent>"},
			{"20", "20", "must be <fork id>:<percent>"},
			{":20", "", "must be <fork id>:<percent>"},
			{"sid_d1_100:", "sid_d1_100", "must be a number in [0, 100]"},
			{"sid_d1_100:abc", "sid_d1_100", "must be a number in [0, 100]"},
			{"sid_d1_100:NaN", "sid_d1_100", "must be a number in [0, 100]"},
			{"sid_d1_100:-1", "sid_d1_100", "must be a number in [0, 100]"},
			{"sid_d1_100:101", "sid_d1_100", "must be a number in [0, 100]"},
		} {
			t.Run(p.name+"/"+tc.value, func(t *testing.T) {
				q := completeSagQuery(t, p.raw, p.parse)
				q.Add(query.SagKey, tc.value)
				assertSagError(t, p.parse(q), tc.forkID, tc.want, `"`+tc.value+`"`)
			})
		}
	}
}

// A catalog suspension fork the query does not evaluate is rejected too.
func TestSagForUnevaluatedForkIsAnError(t *testing.T) {
	for _, tc := range []struct {
		name  string
		raw   string
		parse func(url.Values) error
	}{
		{"bike selects a rigid fork", "", querytest.Bike},
		{"bike selects another suspension fork", "fork=sid_d1_110", querytest.Bike},
		{"coverage keeps only rigid forks", coverageSagQuery + "&fork=rigid", querytest.Coverage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := completeSagQuery(t, tc.raw, tc.parse)
			q.Add(query.SagKey, "pike_120:20")
			assertSagError(t, tc.parse(q), "pike_120", `"pike_120:20"`, "does not evaluate")
		})
	}
}

// A form switch drops the sag of a fork the form showed and the query no longer
// evaluates, and submits the entry value for a newly evaluated one. A query
// that is not a form switch gets no such help.
func TestParseBikeFormFollowsForkSwitch(t *testing.T) {
	q := completeSagQuery(t, "fork=sid_d1_100", querytest.Bike)
	q.Set("fork", "sid_d1_120")
	q.Set("prev_fork", "sid_d1_100")
	q.Set("prev_sag_fork", "sid_d1_100")
	b, err := query.ParseBikeForm(q)
	if err != nil {
		t.Fatal(err)
	}
	if b.ForkID != "sid_d1_120" || b.SagPct() != 20 || len(b.ForkSagPct) != 1 {
		t.Errorf("switched fork %q sag %v of %v, want sid_d1_120 at 20 alone", b.ForkID, b.SagPct(), b.ForkSagPct)
	}

	// A value the form never showed is not the form's to drop.
	q.Add(query.SagKey, "pike_120:20")
	_, err = query.ParseBikeForm(q)
	assertSagError(t, err, "pike_120", "does not evaluate")

	q = completeSagQuery(t, "fork=sid_d1_100", querytest.Bike)
	q.Set("fork", "sid_d1_120")
	_, err = query.ParseBike(q)
	assertSagError(t, err, "sid_d1_100", "does not evaluate")
}

func TestEntryURLsAreCompleteQueries(t *testing.T) {
	for _, tc := range []struct {
		entry string
		parse func(url.Values) error
	}{
		{query.BikeEntryURL(), querytest.Bike},
		{query.CompareEntryURL(), func(q url.Values) error {
			tree, err := document.Unflatten(q)
			if err != nil {
				return err
			}
			_, err = query.ResolveCompare(tree)
			return err
		}},
	} {
		u, err := url.Parse(tc.entry)
		if err != nil {
			t.Fatal(err)
		}
		if err := tc.parse(u.Query()); err != nil {
			t.Errorf("%s: %v", tc.entry, err)
		}
	}
}
