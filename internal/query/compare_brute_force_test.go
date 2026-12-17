package query

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/clausetest"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
)

// These tests hold the comparison pipeline (compare.VisitSetups, the setup
// columns, and internal/clause) to the literal answer on the brute-force
// table: whatever the pipeline skips or drops early, its answer must be one
// the whole sorted and cut table gives.

// bruteForceCase is one brute-force request and the table built from it.
type bruteForceCase struct {
	Name    string
	Request compare.Request
	Table   []tableRow
}

func bruteForceCases(t *testing.T, twins twinParts) []bruteForceCase {
	t.Helper()
	var cases []bruteForceCase
	for _, post := range []struct {
		name     string
		seatpost parts.Seatpost
	}{
		{"setback post", setbackSeatpost(t)},
		{"inline post", inlineSeatpost(t)},
	} {
		req := bruteForceRequest(t, post.seatpost, twins)
		cases = append(cases, bruteForceCase{Name: post.name, Request: req, Table: buildTable(t, req)})
	}
	return cases
}

// visitSetups returns a copy of every setup compare.VisitSetups visits.
func visitSetups(t *testing.T, req compare.Request) []compare.Setup {
	t.Helper()
	var setups []compare.Setup
	if err := compare.VisitSetups(req, func(setup *compare.Setup) { setups = append(setups, *setup) }); err != nil {
		t.Fatalf("VisitSetups: %v", err)
	}
	return setups
}

// setupIdentity names a setup's parts and spacer stack as tableRow.identity
// names a row's.
func setupIdentity(setup compare.Setup) string {
	return fmt.Sprintf("%s/%s/%s@%v%%/%vmm/%s", setup.FrameID, setup.SizeName, setup.ForkID, setup.SagPercent, setup.SpacersMm, setup.Stem.ID)
}

// setupAnswerKey joins the identities of an answer's setups, in order, as
// clausetest.Reference.AnswerKey joins a table answer's.
func setupAnswerKey(setups []compare.Setup) string {
	identities := make([]string, len(setups))
	for i, setup := range setups {
		identities[i] = setupIdentity(setup)
	}
	return strings.Join(identities, " ")
}

// sameFigures reports whether a setup holds exactly the figures of a table
// row, which come from the row's fully placed build.
func sameFigures(setup compare.Setup, row tableRow) bool {
	return setupIdentity(setup) == row.identity() &&
		setup.Status == row.Status &&
		setup.BRPAngleMissDeg == row.BRPAngleMissDeg &&
		setup.BRPHeightMissMm == row.BRPHeightMissMm &&
		setup.GripMissRatio == row.GripMissRatio &&
		setup.Stem.Part.LengthMm() == row.StemLengthMm &&
		setup.Stem.Part.AngleDeg() == row.StemAngleDeg
}

// runPipeline offers setups, in the order given, to the comparison's table
// under query, and returns the setups it keeps, best first.
func runPipeline(t *testing.T, query tableQuery, setups []compare.Setup) []compare.Setup {
	t.Helper()
	selection, err := newCompareSetupTable().Select(query.Clause())
	if err != nil {
		t.Fatalf("Select(%v): %v", query, err)
	}
	for i := range setups {
		selection.Add(&setups[i])
	}
	return selection.Finish()
}

// comparisonOrder is the order these tests compare setups by: the saddle's
// misses, then the hands', then the hardware. It is written out here rather
// than read from the starting query, so editing that query can't change what
// these tests cover.
var comparisonOrder = []tableOrderKey{
	{Column: tableBRPAngleMissMagnitude},
	{Column: tableBRPHeightMissMagnitude},
	{Column: tableGripMissRatio},
	{Column: tableSpacers},
	{Column: tableStemLength},
	{Column: tableStemAngleMagnitude},
	{Column: tableStemAngle, Direction: clause.Descending},
}

// mustSetupOrder turns entries, written as in a query's order, into the
// engine's order keys, and fails the test if any is rejected.
func mustSetupOrder(t *testing.T, entries []string) []clause.OrderKey[compare.Setup] {
	t.Helper()
	var errs document.Errors
	keys := resolveSetupOrder(compareOrderPath, entries, allQueryFiguresAvailable, &errs)
	if err := errs.Err(); err != nil {
		t.Fatalf("order %q: %v", entries, err)
	}
	return keys
}

// comparisonOrderKeys is comparisonOrder as the engine's order keys. It goes
// through the text a query would hold, so the tests that use it also check that
// the text is read as the order the reference sorts by.
func comparisonOrderKeys(t *testing.T) []clause.OrderKey[compare.Setup] {
	t.Helper()
	entries := make([]string, len(comparisonOrder))
	for i, key := range comparisonOrder {
		entries[i] = key.Column.Name()
		if key.Direction == clause.Descending {
			entries[i] += " desc"
		}
	}
	return mustSetupOrder(t, entries)
}

// comparisonQuery is the query SelectCompareSetups answers for a request's
// limits, where a limit of 0 means no limit: the best setup of each frame,
// size, fork, and sag, at most topPerFrame of them per frame, and at most top
// overall.
func comparisonQuery(topPerFrame, top int) tableQuery {
	query := tableQuery{
		Order:    comparisonOrder,
		Grouping: []*tableColumn{tableFrameID, tableSizeName, tableForkID, tableForkOffset, tableForkSagPercent},
	}
	if topPerFrame != 0 {
		query.PerGroup = &clausetest.GroupLimit[tableRow, compare.Setup]{Columns: []*tableColumn{tableFrameID}, Rows: topPerFrame}
	}
	if top != 0 {
		query.Limit = &top
	}
	return query
}

// hasPeers reports whether two rows of table tie on every key of query.
func hasPeers(query tableQuery, table []tableRow) bool {
	return slices.ContainsFunc(tableReference.PeerRuns(query, table), func(run []tableRow) bool { return len(run) > 1 })
}

// TestBruteForceTableHoldsEveryVisitedSetup checks that compare.VisitSetups
// visits exactly the table's rows, each once, with the figures of the row's
// fully placed build, and that each table holds what the other brute-force
// tests need from it.
func TestBruteForceTableHoldsEveryVisitedSetup(t *testing.T) {
	for _, tc := range bruteForceCases(t, withTwins) {
		t.Run(tc.Name, func(t *testing.T) {
			rows := map[string]tableRow{}
			for _, row := range tc.Table {
				if _, repeated := rows[row.identity()]; repeated {
					t.Fatalf("the table holds %s twice", row.identity())
				}
				rows[row.identity()] = row
			}
			visited := map[string]bool{}
			for _, setup := range visitSetups(t, tc.Request) {
				identity := setupIdentity(setup)
				row, inTable := rows[identity]
				switch {
				case !inTable:
					t.Errorf("VisitSetups visited %s, which the table lacks", identity)
				case visited[identity]:
					t.Errorf("VisitSetups visited %s twice", identity)
				case !sameFigures(setup, row):
					t.Errorf("setup %s has figures %+v, the table's row has %+v", identity, setup, row)
				}
				visited[identity] = true
			}
			for identity := range rows {
				if !visited[identity] {
					t.Errorf("VisitSetups never visited %s", identity)
				}
			}

			// Every outcome must appear in this one table, so the outcome
			// order is tested together with the keys.
			for _, outcome := range tableOutcomes {
				if !slices.ContainsFunc(tc.Table, func(row tableRow) bool { return row.Status == outcome }) {
					t.Errorf("no row has outcome %s", outcome)
				}
			}
			// The twins must make rows that tie on every key of the
			// comparison's order, so a limit can cut between them.
			if !hasPeers(tableQuery{Order: comparisonOrder}, tc.Table) {
				t.Error("no two rows tie on every key of the comparison's order")
			}
		})
	}
}

// TestBruteForceRandomQueries compares the pipeline's answer with the table's
// on random queries whose order ends in the columns that name a row's parts
// and spacer stack (each fork has one sag, so the fork names it), so no rows
// tie and the two must match exactly, row for row.
func TestBruteForceRandomQueries(t *testing.T) {
	shape := clausetest.RandomShape[tableRow, compare.Setup]{
		Columns:    allTableColumns,
		MaxColumns: 3,
		MaxLimit:   15,
		Tiebreak:   []*tableColumn{tableFrameID, tableSizeName, tableForkID, tableSpacers, tableStemID},
	}
	var coverage clausetest.Coverage
	for _, tc := range bruteForceCases(t, withTwins) {
		setups := visitSetups(t, tc.Request)
		random := rand.New(rand.NewPCG(7, 11))
		for number := range 500 {
			query := clausetest.RandomQuery(random, shape)
			want := tableReference.AnswerKey(tableReference.Answer(query, tc.Table, &coverage))
			if got := setupAnswerKey(runPipeline(t, query, setups)); got != want {
				t.Fatalf("%s, query %d:\n%v\ngot  %s\nwant %s", tc.Name, number, query, got, want)
			}
		}
	}
	coverage.RequireExercised(t)
}

// TestBruteForceSelectCompareSetups runs SelectCompareSetups end to end on
// the catalog without twins, where no two rows tie on the comparison's order,
// so its answer must match the table's exactly, and each placed build must be
// the table row's build.
func TestBruteForceSelectCompareSetups(t *testing.T) {
	limits := []struct{ topPerFrame, top int }{{0, 0}, {1, 0}, {3, 0}, {0, 1}, {0, 5}, {2, 3}, {1, 2}}
	var coverage clausetest.Coverage
	for _, tc := range bruteForceCases(t, withoutTwins) {
		if hasPeers(tableQuery{Order: comparisonOrder}, tc.Table) {
			t.Fatalf("%s: two rows tie on the comparison's order, so the answer is not exact", tc.Name)
		}
		for _, limit := range limits {
			t.Run(fmt.Sprintf("%s/%d per frame/%d overall", tc.Name, limit.topPerFrame, limit.top), func(t *testing.T) {
				placed, err := SelectCompareSetups(tc.Request, compareSetupClauses(comparisonOrderKeys(t), limit.topPerFrame, limit.top))
				if err != nil {
					t.Fatalf("SelectCompareSetups: %v", err)
				}
				want := tableReference.Answer(comparisonQuery(limit.topPerFrame, limit.top), tc.Table, &coverage)
				got := make([]compare.Setup, len(placed))
				for i := range placed {
					got[i] = placed[i].Setup
				}
				if gotKey, wantKey := setupAnswerKey(got), tableReference.AnswerKey(want); gotKey != wantKey {
					t.Fatalf("got  %s\nwant %s", gotKey, wantKey)
				}
				for i, row := range want {
					assertPlacedBuildIsRows(t, placed[i], row)
				}
			})
		}
	}
	for cut, name := range []string{"grouping", "per-frame limit", "overall limit"} {
		if coverage.PartialCuts[cut] == 0 {
			t.Errorf("no case's %s both dropped a row and kept one", name)
		}
	}
}

// assertPlacedBuildIsRows checks that a placed setup carries the figures of
// row and places exactly row's build, with the stem's identity set.
func assertPlacedBuildIsRows(t *testing.T, placed PlacedSetup, row tableRow) {
	t.Helper()
	if !sameFigures(placed.Setup, row) {
		t.Errorf("setup %+v differs from the table's row %+v", placed.Setup, row)
	}
	build, want := placed.Build, *row.Build
	angle, hasAngle := build.BRPAngleMiss()
	wantAngle, wantHasAngle := want.BRPAngleMiss()
	height, hasHeight := build.BRPHeightMiss()
	wantHeight, wantHasHeight := want.BRPHeightMiss()
	switch {
	case build.StemID() != row.StemID,
		build.Status() != want.Status(),
		build.GripMissRatio() != want.GripMissRatio(),
		build.GripTarget() != want.GripTarget(),
		build.GripMiss() != want.GripMiss(),
		angle != wantAngle || hasAngle != wantHasAngle,
		height != wantHeight || hasHeight != wantHasHeight,
		!slices.Equal(build.RearLimitedBy(), want.RearLimitedBy()),
		!reflect.DeepEqual(build.Placement(), want.Placement()):
		t.Errorf("%s: the placed build differs from the table row's build", row.identity())
	}
}

// The tests below hold answers that ties leave open. The pipeline's answer is
// correct when some order of the peers gives exactly that answer, so each
// small table tries every order of its peers.

// mediumSize is the medium size of the slack frame under name.
func mediumSize(t *testing.T, name string) compare.Size {
	size := bruteForceSizes(t, 73, 0)[0]
	size.Name = name
	return size
}

var (
	rigidFork      = compare.Fork{ID: rigidForkID, EntryID: rigidForkEntryID, Travel: parts.TravelRigid, Build: bruteForceRigidFork}
	rigidTwinFork  = compare.Fork{ID: rigidTwinForkID, EntryID: rigidTwinForkID, Travel: parts.TravelRigid, Build: bruteForceRigidFork}
	suspensionFork = compare.Fork{ID: suspensionForkID, EntryID: suspensionForkID, Travel: parts.Travel120, Build: bruteForceSuspensionFork}
)

// tieRequest is the brute-force request on the setback post with its frames
// and stems replaced, and spacer stacks up to maxSpacersMm.
func tieRequest(t *testing.T, frames []compare.Frame, stems []fit.StemOption, maxSpacersMm float64) compare.Request {
	req := bruteForceRequest(t, setbackSeatpost(t), withoutTwins)
	req.Frames, req.Stems, req.MaxSpacersMm = frames, stems, maxSpacersMm
	return req
}

// selectedIdentities runs SelectCompareSetups and returns its rows'
// identities joined by spaces.
func selectedIdentities(t *testing.T, req compare.Request, clauses clause.Query[compare.Setup]) string {
	t.Helper()
	placed, err := SelectCompareSetups(req, clauses)
	if err != nil {
		t.Fatalf("SelectCompareSetups: %v", err)
	}
	setups := make([]compare.Setup, len(placed))
	for i := range placed {
		setups[i] = placed[i].Setup
	}
	return setupAnswerKey(setups)
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// assertExpectedAnswers checks the table's answers against the ones a person
// worked out, so the reference and the pipeline can't share a misreading.
func assertExpectedAnswers(t *testing.T, got map[string]bool, want []string) {
	t.Helper()
	if !slices.Equal(sortedKeys(got), slices.Sorted(slices.Values(want))) {
		t.Fatalf("the table's answers are\n%s\nwant\n%s", strings.Join(sortedKeys(got), "\n"), strings.Join(want, "\n"))
	}
}

// tiedRuns is how many times a tied case runs the pipeline. Each run shuffles
// the peers with a new random seed. Where a case has two or more answers,
// each with a chance of at least a quarter, every run giving the same answer
// has a chance below (3/4)^63, about 1 in 70 million.
const tiedRuns = 64

// TestBruteForceTiedComparison runs the comparison's own query, through
// SelectCompareSetups, on small tables with twins, and accepts each answer
// only if some order of the peers gives it.
func TestBruteForceTiedComparison(t *testing.T) {
	shortStem := mustBruteForceStem(t, shortStemID, 70, 6)
	shortTwinStem := mustBruteForceStem(t, shortTwinStemID, 70, 6)
	longStem := mustBruteForceStem(t, longStemID, 90, -6)
	steep := compare.Frame{ID: steepFrameID, Sizes: bruteForceSizes(t, 75.25, steepMaxPostInsertionMm)[:1], Forks: []compare.Fork{rigidFork}}
	cases := []struct {
		name string
		req  compare.Request
	}{
		{"twin frame and twin stem", tieRequest(t, []compare.Frame{
			{ID: slackFrameID, Sizes: []compare.Size{mediumSize(t, mediumSizeName)}, Forks: []compare.Fork{rigidFork}},
			{ID: slackTwinFrameID, Sizes: []compare.Size{mediumSize(t, mediumSizeName)}, Forks: []compare.Fork{rigidFork}},
			steep,
		}, []fit.StemOption{shortStem, shortTwinStem, longStem}, 0)},
		{"twin fork", tieRequest(t, []compare.Frame{
			{ID: slackFrameID, Sizes: []compare.Size{mediumSize(t, mediumSizeName)}, Forks: []compare.Fork{rigidFork, rigidTwinFork, suspensionFork}},
			{ID: steepFrameID, Sizes: bruteForceSizes(t, 75.25, steepMaxPostInsertionMm)[:1], Forks: []compare.Fork{rigidFork, rigidTwinFork, suspensionFork}},
		}, []fit.StemOption{shortStem}, 10)},
	}
	limits := []struct{ topPerFrame, top int }{{0, 0}, {1, 0}, {2, 0}, {0, 1}, {0, 2}, {0, 3}, {1, 1}, {2, 3}}
	var coverage clausetest.Coverage
	ambiguous := 0
	for _, tc := range cases {
		table := buildTable(t, tc.req)
		for _, limit := range limits {
			t.Run(fmt.Sprintf("%s/%d per frame/%d overall", tc.name, limit.topPerFrame, limit.top), func(t *testing.T) {
				query := comparisonQuery(limit.topPerFrame, limit.top)
				valid := tableReference.EveryPeerOrderAnswer(t, query, table)
				tableReference.Answer(query, table, &coverage)
				if len(valid) > 1 {
					ambiguous++
				}
				clauses := compareSetupClauses(comparisonOrderKeys(t), limit.topPerFrame, limit.top)
				for range tiedRuns / 4 {
					if got := selectedIdentities(t, tc.req, clauses); !valid[got] {
						t.Fatalf("got %s\nwant one of\n%s", got, strings.Join(sortedKeys(valid), "\n"))
					}
				}
			})
		}
	}
	// Fail closed: the limits must cut between tied rows, and ties must leave
	// more than one answer.
	if coverage.SplitPeers[1] == 0 || coverage.SplitPeers[2] == 0 {
		t.Errorf("the per-frame limit split peers in %d cases and the overall limit in %d; want each above 0",
			coverage.SplitPeers[1], coverage.SplitPeers[2])
	}
	if ambiguous == 0 {
		t.Error("no case had more than one correct answer")
	}
}

// TestBruteForceTiedSizesOfOneFrame is the design's first tied shape: three
// tied setups, two of the slack frame in identical sizes and one of its twin
// frame, with at most one row per frame. The twin frame with either size of
// the slack frame is correct, in either order; the two sizes of the slack
// frame together are wrong, though each is a tied candidate and the number of
// rows is right.
func TestBruteForceTiedSizesOfOneFrame(t *testing.T) {
	req := tieRequest(t, []compare.Frame{
		{ID: slackFrameID, Sizes: []compare.Size{mediumSize(t, mediumSizeName), mediumSize(t, mediumTwinSizeName)}, Forks: []compare.Fork{rigidFork}},
		{ID: slackTwinFrameID, Sizes: []compare.Size{mediumSize(t, mediumSizeName)}, Forks: []compare.Fork{rigidFork}},
	}, []fit.StemOption{mustBruteForceStem(t, shortStemID, 70, 6)}, 0)
	const (
		slackMedium     = "slack/M/rigid-483@0%/0mm/stem-70-+6"
		slackMediumTwin = "slack/M-twin/rigid-483@0%/0mm/stem-70-+6"
		twinMedium      = "slack-twin/M/rigid-483@0%/0mm/stem-70-+6"
	)
	valid := tableReference.EveryPeerOrderAnswer(t, comparisonQuery(1, 0), buildTable(t, req))
	assertExpectedAnswers(t, valid, []string{
		slackMedium + " " + twinMedium,
		twinMedium + " " + slackMedium,
		slackMediumTwin + " " + twinMedium,
		twinMedium + " " + slackMediumTwin,
	})
	seen := map[string]bool{}
	for range tiedRuns {
		got := selectedIdentities(t, req, compareSetupClauses(comparisonOrderKeys(t), 1, 0))
		if !valid[got] {
			t.Fatalf("got %s\nwant one of\n%s", got, strings.Join(sortedKeys(valid), "\n"))
		}
		seen[got] = true
	}
	// Fail closed: the shuffle must reach more than one correct answer.
	if len(seen) < 2 {
		t.Errorf("%d runs all gave %v; the peers are not being shuffled", tiedRuns, sortedKeys(seen))
	}
}

// TestBruteForceTiesChangeTheRowCount is the design's second tied shape:
// grouping by frame, then one row per fork, where only one of the slack
// frame's two tied forks is the one its twin frame has. Which of the slack
// frame's rows survives the grouping decides whether the fork limit keeps one
// row or two.
func TestBruteForceTiesChangeTheRowCount(t *testing.T) {
	req := tieRequest(t, []compare.Frame{
		{ID: slackFrameID, Sizes: []compare.Size{mediumSize(t, mediumSizeName)}, Forks: []compare.Fork{rigidFork, rigidTwinFork}},
		{ID: slackTwinFrameID, Sizes: []compare.Size{mediumSize(t, mediumSizeName)}, Forks: []compare.Fork{rigidFork}},
	}, []fit.StemOption{mustBruteForceStem(t, shortStemID, 70, 6)}, 0)
	query := tableQuery{
		Order:    comparisonOrder,
		Grouping: []*tableColumn{tableFrameID},
		PerGroup: &clausetest.GroupLimit[tableRow, compare.Setup]{Columns: []*tableColumn{tableForkID}, Rows: 1},
	}
	const (
		slackRigid     = "slack/M/rigid-483@0%/0mm/stem-70-+6"
		slackRigidTwin = "slack/M/rigid-483-twin@0%/0mm/stem-70-+6"
		twinRigid      = "slack-twin/M/rigid-483@0%/0mm/stem-70-+6"
	)
	valid := tableReference.EveryPeerOrderAnswer(t, query, buildTable(t, req))
	assertExpectedAnswers(t, valid, []string{
		slackRigid,
		twinRigid,
		slackRigidTwin + " " + twinRigid,
		twinRigid + " " + slackRigidTwin,
	})
	setups := visitSetups(t, req)
	seen := map[string]bool{}
	for range tiedRuns {
		got := setupAnswerKey(runPipeline(t, query, setups))
		if !valid[got] {
			t.Fatalf("got %s\nwant one of\n%s", got, strings.Join(sortedKeys(valid), "\n"))
		}
		seen[got] = true
	}
	if len(seen) < 2 {
		t.Errorf("%d runs all gave %v; the peers are not being shuffled", tiedRuns, sortedKeys(seen))
	}
}
