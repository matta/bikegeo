package query

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/compare"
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
	return fmt.Sprintf("%s/%s/%s@%v%%/%vmm/%s", setup.FrameID, setup.SizeName, setup.ForkID, setup.SagPercent, setup.SpacersMm, setup.StemID)
}

// sameFigures reports whether a setup holds exactly the figures of a table
// row, which come from the row's fully placed build.
func sameFigures(setup compare.Setup, row tableRow) bool {
	return setupIdentity(setup) == row.identity() &&
		setup.Status == row.Status &&
		setup.BRPAngleMissDeg == row.BRPAngleMissDeg &&
		setup.BRPHeightMissMm == row.BRPHeightMissMm &&
		setup.GripRadius == row.GripRadius &&
		setup.StemLengthMm == row.StemLengthMm &&
		setup.StemAngleDeg == row.StemAngleDeg
}

// pipelineColumns are the comparison's setup columns, plus the columns these
// tests add: the stem ID, and the frame's published insertion limit, which a
// setup does not hold, so it is looked up by frame and size in the request.
type pipelineColumns struct {
	setup            compareSetupColumns
	stemID           clause.Column[compare.Setup]
	maxPostInsertion clause.Column[compare.Setup]
}

func newPipelineColumns(req compare.Request) pipelineColumns {
	maxInsertionMm := map[[2]string]float64{}
	for _, frame := range req.Frames {
		for _, size := range frame.Sizes {
			maxInsertionMm[[2]string{frame.ID, size.Name}] = size.Frame.Dimensions().MaxPostInsertionMm
		}
	}
	return pipelineColumns{
		setup: newCompareSetupColumns(),
		stemID: clause.NewTextColumn(stemIDColumn, func(s *compare.Setup) clause.Optional[string] {
			return clause.Present(s.StemID)
		}),
		maxPostInsertion: clause.NewNumberColumn(maxPostInsertionColumn, func(s *compare.Setup) clause.Optional[float64] {
			published := maxInsertionMm[[2]string{s.FrameID, s.SizeName}]
			if published == 0 {
				return clause.Missing[float64]()
			}
			return clause.Present(published)
		}),
	}
}

func (columns pipelineColumns) column(column tableColumn) clause.Column[compare.Setup] {
	switch column {
	case frameIDTableColumn:
		return columns.setup.frameID
	case sizeNameTableColumn:
		return columns.setup.sizeName
	case forkIDTableColumn:
		return columns.setup.forkID
	case forkSagPercentTableColumn:
		return columns.setup.forkSagPercent
	case brpAngleMissSizeTableColumn:
		return columns.setup.brpAngleMissSize
	case brpHeightMissSizeTableColumn:
		return columns.setup.brpHeightMissSize
	case gripRadiusTableColumn:
		return columns.setup.gripRadius
	case spacersTableColumn:
		return columns.setup.spacers
	case stemIDTableColumn:
		return columns.stemID
	case stemLengthTableColumn:
		return columns.setup.stemLength
	case stemAngleSizeTableColumn:
		return columns.setup.stemAngleSize
	case stemAngleTableColumn:
		return columns.setup.stemAngle
	case maxPostInsertionTableColumn:
		return columns.maxPostInsertion
	case tableColumnCount:
	}
	panic(fmt.Sprintf("unknown table column %d", int(column)))
}

func (columns pipelineColumns) list(tableColumns []tableColumn) []clause.Column[compare.Setup] {
	var list []clause.Column[compare.Setup]
	for _, column := range tableColumns {
		list = append(list, columns.column(column))
	}
	return list
}

// pipelineQuery is the internal/clause query that query describes.
func (columns pipelineColumns) pipelineQuery(query tableQuery) clause.Query[compare.Setup] {
	var result clause.Query[compare.Setup]
	for _, key := range query.Order {
		direction := clause.Ascending
		if key.Direction == largestFirst {
			direction = clause.Descending
		}
		result.Order = append(result.Order, clause.OrderKey[compare.Setup]{Column: columns.column(key.Column), Direction: direction})
	}
	result.Grouping = columns.list(query.Grouping)
	if query.PerGroup != nil {
		result.PerGroup = &clause.GroupLimit[compare.Setup]{Columns: columns.list(query.PerGroup.Columns), Rows: query.PerGroup.Rows}
	}
	if query.Limit != nil {
		result.Limit = new(*query.Limit)
	}
	return result
}

// runPipeline offers setups, in the order given, to the comparison's table
// under query, and returns the setups it keeps, best first.
func runPipeline(t *testing.T, columns pipelineColumns, query tableQuery, setups []compare.Setup) []compare.Setup {
	t.Helper()
	selection, err := newCompareSetupTable().Select(columns.pipelineQuery(query))
	if err != nil {
		t.Fatalf("Select(%v): %v", query, err)
	}
	for i := range setups {
		selection.Add(&setups[i])
	}
	return selection.Finish()
}

func setupIdentities(setups []compare.Setup) []string {
	identities := make([]string, len(setups))
	for i, setup := range setups {
		identities[i] = setupIdentity(setup)
	}
	return identities
}

func rowIdentities(rows []tableRow) []string {
	identities := make([]string, len(rows))
	for i, row := range rows {
		identities[i] = row.identity()
	}
	return identities
}

// identityKeys are the order keys that leave no two rows of a table tied,
// since together they name a row's parts and spacer stack. Each fork has one
// sag, so the fork names it.
var identityKeys = []tableOrderKey{
	{Column: frameIDTableColumn},
	{Column: sizeNameTableColumn},
	{Column: forkIDTableColumn},
	{Column: spacersTableColumn},
	{Column: stemIDTableColumn},
}

// comparisonOrder is the comparison's order as the design spells it: BRP
// angle miss size, BRP height miss size, grip_r, spacer stack, stem length,
// stem angle size, and stem angle largest first.
var comparisonOrder = []tableOrderKey{
	{Column: brpAngleMissSizeTableColumn},
	{Column: brpHeightMissSizeTableColumn},
	{Column: gripRadiusTableColumn},
	{Column: spacersTableColumn},
	{Column: stemLengthTableColumn},
	{Column: stemAngleSizeTableColumn},
	{Column: stemAngleTableColumn, Direction: largestFirst},
}

// comparisonQuery is the query SelectCompareSetups answers for a request's
// limits, where a limit of 0 means no limit: the best setup of each frame,
// size, fork, and sag, at most topPerFrame of them per frame, and at most top
// overall.
func comparisonQuery(topPerFrame, top int) tableQuery {
	query := tableQuery{
		Order:    comparisonOrder,
		Grouping: []tableColumn{frameIDTableColumn, sizeNameTableColumn, forkIDTableColumn, forkSagPercentTableColumn},
	}
	if topPerFrame != 0 {
		query.PerGroup = &tableGroupLimit{Columns: []tableColumn{frameIDTableColumn}, Rows: topPerFrame}
	}
	if top != 0 {
		query.Limit = &top
	}
	return query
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
			sorted := answerTableQuery(tableQuery{Order: comparisonOrder}, tc.Table, nil)
			ties := 0
			for i := 1; i < len(sorted); i++ {
				if compareTableRows(tableQuery{Order: comparisonOrder}, sorted[i-1], sorted[i], nil) == 0 {
					ties++
				}
			}
			if ties == 0 {
				t.Error("no two rows tie on every key of the comparison's order")
			}
		})
	}
}

// randomColumns returns between atLeast and atMost distinct columns in random
// order.
func randomColumns(random *rand.Rand, atLeast, atMost int) []tableColumn {
	permutation := random.Perm(int(tableColumnCount))
	columns := make([]tableColumn, atLeast+random.IntN(atMost-atLeast+1))
	for i := range columns {
		columns[i] = tableColumn(permutation[i])
	}
	return columns
}

// randomExactQuery returns a random query whose order ends with every
// identity key it does not already hold, so no two rows tie and the answer
// is exact.
func randomExactQuery(random *rand.Rand) tableQuery {
	var query tableQuery
	for _, column := range randomColumns(random, 0, 4) {
		query.Order = append(query.Order, tableOrderKey{Column: column, Direction: sortDirection(random.IntN(2))})
	}
	for _, key := range identityKeys {
		if !slices.ContainsFunc(query.Order, func(ordered tableOrderKey) bool { return ordered.Column == key.Column }) {
			query.Order = append(query.Order, key)
		}
	}
	if random.IntN(2) == 0 {
		query.Grouping = randomColumns(random, 1, 3)
	}
	if random.IntN(2) == 0 {
		query.PerGroup = &tableGroupLimit{Columns: randomColumns(random, 1, 3), Rows: []int{0, 1, 1, 2, 2, 3}[random.IntN(6)]}
	}
	if random.IntN(2) == 0 {
		query.Limit = new(random.IntN(16))
	}
	return query
}

// isSubset reports whether every column of inner is in outer.
func isSubset(inner, outer []tableColumn) bool {
	for _, column := range inner {
		if !slices.Contains(outer, column) {
			return false
		}
	}
	return true
}

// missingInTwoRows reports whether at least two rows of table lack a value in
// column.
func missingInTwoRows(table []tableRow, column tableColumn) bool {
	missing := 0
	for _, row := range table {
		if row.value(column).Missing {
			missing++
		}
	}
	return missing >= 2
}

// TestBruteForceRandomQueries compares the pipeline's answer with the table's
// on random queries whose order leaves no ties, so the two must match exactly,
// row for row.
func TestBruteForceRandomQueries(t *testing.T) {
	const queriesPerCase = 500
	var coverage tableCoverage
	var crossingLimits, missingGroups, empty, total int
	for _, tc := range bruteForceCases(t, withTwins) {
		setups := visitSetups(t, tc.Request)
		columns := newPipelineColumns(tc.Request)
		random := rand.New(rand.NewPCG(7, 11))
		for number := range queriesPerCase {
			query := randomExactQuery(random)
			want := answerTableQuery(query, tc.Table, &coverage)
			got := runPipeline(t, columns, query, setups)
			if gotIDs, wantIDs := setupIdentities(got), rowIdentities(want); !slices.Equal(gotIDs, wantIDs) {
				t.Fatalf("%s, query %d:\n%v\ngot  %d rows: %s\nwant %d rows: %s", tc.Name, number, query,
					len(gotIDs), strings.Join(gotIDs, " "), len(wantIDs), strings.Join(wantIDs, " "))
			}
			total++
			if len(want) == 0 {
				empty++
			}
			if len(query.Grouping) > 0 && query.PerGroup != nil &&
				!isSubset(query.Grouping, query.PerGroup.Columns) && !isSubset(query.PerGroup.Columns, query.Grouping) {
				crossingLimits++
			}
			if slices.ContainsFunc(query.Grouping, func(column tableColumn) bool { return missingInTwoRows(tc.Table, column) }) {
				missingGroups++
			}
		}
	}
	// Fail closed: the random queries must reach what they exist to check.
	for cut, name := range []string{"grouping", "per-group limit", "overall limit"} {
		if coverage.PartialCuts[cut] == 0 {
			t.Errorf("no query's %s both dropped a row and kept one", name)
		}
	}
	if coverage.MissingDecided[smallestFirst] == 0 || coverage.MissingDecided[largestFirst] == 0 {
		t.Errorf("a missing value met a present one under a smallest-first key %d times and a largest-first key %d times; want each above 0",
			coverage.MissingDecided[smallestFirst], coverage.MissingDecided[largestFirst])
	}
	if crossingLimits == 0 {
		t.Error("no query had a per-group limit whose columns neither contain nor are contained in the grouping")
	}
	if missingGroups == 0 {
		t.Error("no query grouped by a column that two or more rows lack")
	}
	if empty*5 > total {
		t.Errorf("%d of %d answers are empty; want fewer than a fifth", empty, total)
	}
}

// TestBruteForceSelectCompareSetups runs SelectCompareSetups end to end on
// the catalog without twins, where no two rows tie on the comparison's order,
// so its answer must match the table's exactly, and each placed build must be
// the table row's build.
func TestBruteForceSelectCompareSetups(t *testing.T) {
	limits := []struct{ topPerFrame, top int }{{0, 0}, {1, 0}, {3, 0}, {0, 1}, {0, 5}, {2, 3}, {1, 2}}
	var coverage tableCoverage
	for _, tc := range bruteForceCases(t, withoutTwins) {
		sorted := answerTableQuery(tableQuery{Order: comparisonOrder}, tc.Table, nil)
		for i := 1; i < len(sorted); i++ {
			if compareTableRows(tableQuery{Order: comparisonOrder}, sorted[i-1], sorted[i], nil) == 0 {
				t.Fatalf("%s: %s and %s tie on the comparison's order, so the answer is not exact",
					tc.Name, sorted[i-1].identity(), sorted[i].identity())
			}
		}
		for _, limit := range limits {
			t.Run(fmt.Sprintf("%s/%d per frame/%d overall", tc.Name, limit.topPerFrame, limit.top), func(t *testing.T) {
				req := tc.Request
				req.TopPerFrame, req.Top = limit.topPerFrame, limit.top
				placed, err := SelectCompareSetups(req)
				if err != nil {
					t.Fatalf("SelectCompareSetups: %v", err)
				}
				want := answerTableQuery(comparisonQuery(limit.topPerFrame, limit.top), tc.Table, &coverage)
				got := make([]compare.Setup, len(placed))
				for i := range placed {
					got[i] = placed[i].Setup
				}
				if gotIDs, wantIDs := setupIdentities(got), rowIdentities(want); !slices.Equal(gotIDs, wantIDs) {
					t.Fatalf("got  %d rows: %s\nwant %d rows: %s", len(gotIDs), strings.Join(gotIDs, " "), len(wantIDs), strings.Join(wantIDs, " "))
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
		build.GripR() != want.GripR(),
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
	rigidFork      = compare.Fork{ID: rigidForkID, Travel: parts.TravelRigid, Build: bruteForceRigidFork}
	rigidTwinFork  = compare.Fork{ID: rigidTwinForkID, Travel: parts.TravelRigid, Build: bruteForceRigidFork}
	suspensionFork = compare.Fork{ID: suspensionForkID, Travel: parts.Travel120, Build: bruteForceSuspensionFork}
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
func selectedIdentities(t *testing.T, req compare.Request) string {
	t.Helper()
	placed, err := SelectCompareSetups(req)
	if err != nil {
		t.Fatalf("SelectCompareSetups: %v", err)
	}
	setups := make([]compare.Setup, len(placed))
	for i := range placed {
		setups[i] = placed[i].Setup
	}
	return strings.Join(setupIdentities(setups), " ")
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
	steep := compare.Frame{ID: steepFrameID, Sizes: bruteForceSizes(t, 75.25, 250)[:1], Forks: []compare.Fork{rigidFork}}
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
			{ID: steepFrameID, Sizes: bruteForceSizes(t, 75.25, 250)[:1], Forks: []compare.Fork{rigidFork, rigidTwinFork, suspensionFork}},
		}, []fit.StemOption{shortStem}, 10)},
	}
	limits := []struct{ topPerFrame, top int }{{0, 0}, {1, 0}, {2, 0}, {0, 1}, {0, 2}, {0, 3}, {1, 1}, {2, 3}}
	var coverage tableCoverage
	ambiguous := 0
	for _, tc := range cases {
		table := buildTable(t, tc.req)
		for _, limit := range limits {
			t.Run(fmt.Sprintf("%s/%d per frame/%d overall", tc.name, limit.topPerFrame, limit.top), func(t *testing.T) {
				query := comparisonQuery(limit.topPerFrame, limit.top)
				valid := everyPeerOrderAnswer(t, query, table)
				answerTableQuery(query, table, &coverage)
				if len(valid) > 1 {
					ambiguous++
				}
				req := tc.req
				req.TopPerFrame, req.Top = limit.topPerFrame, limit.top
				for range tiedRuns / 4 {
					if got := selectedIdentities(t, req); !valid[got] {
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
	req.TopPerFrame = 1
	const (
		slackMedium     = "slack/M/rigid-483@0%/0mm/stem-70-+6"
		slackMediumTwin = "slack/M-twin/rigid-483@0%/0mm/stem-70-+6"
		twinMedium      = "slack-twin/M/rigid-483@0%/0mm/stem-70-+6"
	)
	valid := everyPeerOrderAnswer(t, comparisonQuery(1, 0), buildTable(t, req))
	assertExpectedAnswers(t, valid, []string{
		slackMedium + " " + twinMedium,
		twinMedium + " " + slackMedium,
		slackMediumTwin + " " + twinMedium,
		twinMedium + " " + slackMediumTwin,
	})
	seen := map[string]bool{}
	for range tiedRuns {
		got := selectedIdentities(t, req)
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
		Grouping: []tableColumn{frameIDTableColumn},
		PerGroup: &tableGroupLimit{Columns: []tableColumn{forkIDTableColumn}, Rows: 1},
	}
	const (
		slackRigid     = "slack/M/rigid-483@0%/0mm/stem-70-+6"
		slackRigidTwin = "slack/M/rigid-483-twin@0%/0mm/stem-70-+6"
		twinRigid      = "slack-twin/M/rigid-483@0%/0mm/stem-70-+6"
	)
	valid := everyPeerOrderAnswer(t, query, buildTable(t, req))
	assertExpectedAnswers(t, valid, []string{
		slackRigid,
		twinRigid,
		slackRigidTwin + " " + twinRigid,
		twinRigid + " " + slackRigidTwin,
	})
	setups := visitSetups(t, req)
	columns := newPipelineColumns(req)
	seen := map[string]bool{}
	for range tiedRuns {
		got := strings.Join(setupIdentities(runPipeline(t, columns, query, setups)), " ")
		if !valid[got] {
			t.Fatalf("got %s\nwant one of\n%s", got, strings.Join(sortedKeys(valid), "\n"))
		}
		seen[got] = true
	}
	if len(seen) < 2 {
		t.Errorf("%d runs all gave %v; the peers are not being shuffled", tiedRuns, sortedKeys(seen))
	}
}
