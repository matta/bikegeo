package query

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// This file builds the table every comparison query is defined over, for a
// small catalog written out here, and answers a query on it literally: sort
// the whole table, then cut it by the grouping, the per-group limit, and the
// overall limit in turn. It is the brute-force reference for the comparison
// pipeline, so it shares none of the pipeline's logic. It has its own loops
// over the request's parts, its own spacer stacks, its own reading of each
// figure from a fully placed fit.Build, its own outcome order and miss rules
// written from the design, and its own comparison and partition keys. It
// shares the physical core (fitting the rear, placing the cockpit, and the
// fit status), which has its own tests.
//
// Every part, target, and setting is written here, and nothing comes from the
// program's catalog or starting queries, so a catalog change never moves
// these tests.

// The frames, sizes, forks, and stems of the brute-force catalog. A twin is
// physically identical to the part it copies, so its rows tie with that
// part's rows on every figure.
const (
	slackFrameID     = "slack"
	slackTwinFrameID = "slack-twin"
	steepFrameID     = "steep"

	mediumSizeName = "M"
	// The small size's seat tube is too short for the seatposts to reach the
	// BRP target's height.
	smallSizeName = "S"
	// A second medium size, physically identical to the first.
	mediumTwinSizeName = "M-twin"

	rigidForkID      = "rigid-483"
	rigidTwinForkID  = "rigid-483-twin"
	suspensionForkID = "suspension-534"

	shortStemID     = "stem-70-+6"
	shortTwinStemID = "stem-70-+6-twin"
	longStemID      = "stem-90--6"
)

// The suspension fork's seated sag in the brute-force requests.
const bruteForceSagPercent = 20

// twinParts says whether a brute-force request carries the twin parts.
type twinParts int

const (
	withTwins twinParts = iota
	withoutTwins
)

func mustBruteForceFrame(t testing.TB, dims parts.FrameDimensions) parts.Frame {
	t.Helper()
	frame, err := parts.NewFrame(dims)
	if err != nil {
		t.Fatalf("NewFrame(%+v): %v", dims, err)
	}
	return frame
}

// bruteForceSizes returns a frame's medium and small sizes at the given seat
// tube angle. The medium size's seat tube lets the seatposts reach the BRP
// target's height; the small size's 380 mm seat tube is about 60 mm too short.
// maxPostInsertionMm is the frame's published insertion limit, 0 when it
// publishes none.
func bruteForceSizes(t testing.TB, seatTubeAngleDeg pose.Deg, maxPostInsertionMm float64) []compare.Size {
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12}
	medium := parts.FrameDimensions{
		ReachMm: 460, StackMm: 615, HeadTubeAngleDeg: 69, SeatTubeAngleDeg: seatTubeAngleDeg,
		HeadTubeLengthMm: 115, BbDropMm: 65, ChainstayMm: 435, SeatTubeLengthMm: 480,
		LowerBore: parts.Bore44Pressed, DefaultLowerCup: cup, MaxPostInsertionMm: maxPostInsertionMm,
	}
	small := parts.FrameDimensions{
		ReachMm: 420, StackMm: 595, HeadTubeAngleDeg: 69, SeatTubeAngleDeg: seatTubeAngleDeg,
		HeadTubeLengthMm: 95, BbDropMm: 65, ChainstayMm: 435, SeatTubeLengthMm: 380,
		LowerBore: parts.Bore44Pressed, DefaultLowerCup: cup, MaxPostInsertionMm: maxPostInsertionMm,
	}
	return []compare.Size{
		{Name: mediumSizeName, Frame: mustBruteForceFrame(t, medium)},
		{Name: smallSizeName, Frame: mustBruteForceFrame(t, small)},
	}
}

func bruteForceRigidFork(sagPercent float64) (parts.PhysicalFork, error) {
	return parts.NewRigidFork(483, 47, parts.PhysicalSteererTapered)
}

func bruteForceSuspensionFork(sagPercent float64) (parts.PhysicalFork, error) {
	return parts.NewSuspensionFork(534, 44, parts.Travel120, parts.PhysicalSteererTapered, sagPercent)
}

func mustBruteForceStem(t testing.TB, id string, lengthMm float64, angleDeg pose.Deg) fit.StemOption {
	t.Helper()
	stem, err := parts.NewStem(40, lengthMm, angleDeg)
	if err != nil {
		t.Fatalf("NewStem(%v, %v): %v", lengthMm, angleDeg, err)
	}
	return fit.StemOption{ID: id, Part: stem}
}

// bruteForceRequest is the brute-force catalog under one seatpost: a slack
// frame that publishes no insertion limit and a steep one that does, each in
// two sizes, each with a rigid and a suspension fork, and two stems. With
// twins, a copy of the slack frame, the rigid fork, and the short stem joins
// under a second ID.
//
// The BRP target sits where, on the setback post, the slack frame's saddle
// reaches it and the steep frame's 75.25° seat tube holds the saddle short of
// it at a rear limit. The inline post holds the slack frame on its rigid fork
// at a rear limit too, so the two seatposts give different tables. Both small
// sizes are too short for the target's height. On the slack medium frame some
// spacer stacks and stems put HandGrip inside the grip oval and some outside.
func bruteForceRequest(t testing.TB, seatpost parts.Seatpost, twins twinParts) compare.Request {
	t.Helper()
	forks := []compare.Fork{
		{ID: rigidForkID, Travel: parts.TravelRigid, Build: bruteForceRigidFork},
		{ID: suspensionForkID, Travel: parts.Travel120, Build: bruteForceSuspensionFork},
	}
	frames := []compare.Frame{
		{ID: slackFrameID, Sizes: bruteForceSizes(t, 73, 0)},
		{ID: steepFrameID, Sizes: bruteForceSizes(t, 75.25, 250)},
	}
	stems := []fit.StemOption{
		mustBruteForceStem(t, shortStemID, 70, 6),
		mustBruteForceStem(t, longStemID, 90, -6),
	}
	if twins == withTwins {
		forks = append(forks, compare.Fork{ID: rigidTwinForkID, Travel: parts.TravelRigid, Build: bruteForceRigidFork})
		frames = append(frames, compare.Frame{ID: slackTwinFrameID, Sizes: bruteForceSizes(t, 73, 0)})
		stems = append(stems, mustBruteForceStem(t, shortTwinStemID, 70, 6))
	}
	for i := range frames {
		frames[i].Forks = forks
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm: 32, RailCenterToSitBonesMm: -48, RailToBrpHeightMm: 45,
		SitBonesElevationMm: 10, RailLengthMm: 60,
		NoseXMm: 150, TailXMm: -130,
	})
	if err != nil {
		t.Fatalf("NewSaddle: %v", err)
	}
	// A flat bar whose grips sit 70 mm behind and 45 mm above the clamp.
	handlebar, err := parts.NewHandlebar(bounds.UnsafeDynamicVector(-70, 45))
	if err != nil {
		t.Fatalf("NewHandlebar: %v", err)
	}
	oval, err := fit.NewGripOval(10, 20, 60)
	if err != nil {
		t.Fatalf("NewGripOval: %v", err)
	}
	brp := bounds.UnsafeDynamicPoint(-200, 713)
	grip := bounds.UnsafeDynamicPoint(448, 726)
	target, err := assembly.NewFitTarget(&brp, &grip, assembly.HandsCoupled)
	if err != nil {
		t.Fatalf("NewFitTarget: %v", err)
	}
	return compare.Request{
		Frames:            frames,
		ForkSagPct:        map[string]float64{suspensionForkID: bruteForceSagPercent},
		Wheels:            assembly.WheelSetup{RadiusMm: 372},
		Seatpost:          seatpost,
		Saddle:            saddle,
		SaddleTopPitchDeg: 0,
		UpperStackMm:      11,
		MaxSpacersMm:      20,
		Stems:             stems,
		SpacerStepMm:      10,
		Handlebar:         handlebar,
		GripOval:          oval,
		Target:            target,
	}
}

// setbackSeatpost and inlineSeatpost are the two seatposts the brute-force
// catalog is tested under, one request each. The inline post moves the saddle
// 12 mm forward of the setback one.
func setbackSeatpost(t testing.TB) parts.Seatpost {
	return mustBruteForcePost(t, 12)
}

func inlineSeatpost(t testing.TB) parts.Seatpost {
	return mustBruteForcePost(t, 0)
}

func mustBruteForcePost(t testing.TB, setbackMm float64) parts.Seatpost {
	t.Helper()
	post, err := parts.NewRigidPost(350, 100, 250, setbackMm, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	return post
}

// tableRow is one setup of the table: its parts, and the figures read from
// its fully placed build.
type tableRow struct {
	FrameID, SizeName, ForkID, StemID string
	// MaxPostInsertionMm is the frame's published insertion limit, 0 when it
	// publishes none.
	MaxPostInsertionMm float64
	SagPercent         float64
	SpacersMm          float64
	StemLengthMm       float64
	StemAngleDeg       pose.Deg
	Status             fit.Status
	// The signed BRP misses as the build reports them, each 0 where the build
	// reports none.
	BRPAngleMissDeg pose.Deg
	BRPHeightMissMm float64
	GripRadius      float64
	Build           *fit.Build
}

// identity names the row's parts and spacer stack, which no other row of a
// table shares.
func (row tableRow) identity() string {
	return fmt.Sprintf("%s/%s/%s@%v%%/%vmm/%s", row.FrameID, row.SizeName, row.ForkID, row.SagPercent, row.SpacersMm, row.StemID)
}

// buildTable returns every setup of req: every size and fork of every frame,
// every spacer stack from 0 to req.MaxSpacersMm in steps of req.SpacerStepMm,
// and every stem, each fitted and fully placed with the slow constructors.
// The tests choose a step that divides the spacer limit exactly.
func buildTable(t testing.TB, req compare.Request) []tableRow {
	t.Helper()
	targetBRP, hasBRP := req.Target.BRP()
	if !hasBRP {
		t.Fatal("a brute-force request needs a BRP target")
	}
	var table []tableRow
	for _, frame := range req.Frames {
		for _, size := range frame.Sizes {
			for _, forkOption := range frame.Forks {
				sagPercent := req.ForkSagPct[forkOption.ID] // a rigid fork has none, so 0
				fork, err := forkOption.Build(sagPercent)
				if err != nil {
					t.Fatalf("%s: building the fork: %v", forkOption.ID, err)
				}
				lowerCup := size.Frame.DefaultLowerCup()
				if forkOption.LowerCup != (parts.LowerCupSetup{}) {
					lowerCup = forkOption.LowerCup
				}
				frameset, err := assembly.MateFrameset(size.Frame, lowerCup, req.UpperStackMm, fork, req.Wheels)
				if err != nil {
					t.Fatalf("%s %s %s: MateFrameset: %v", frame.ID, size.Name, forkOption.ID, err)
				}
				if frameset, err = frameset.WithMaxSpacers(req.MaxSpacersMm); err != nil {
					t.Fatalf("WithMaxSpacers: %v", err)
				}
				rearCockpit, err := assembly.OpenRearCockpit(frameset, req.Seatpost, req.Saddle, req.SaddleTopPitchDeg)
				if err != nil {
					t.Fatalf("OpenRearCockpit: %v", err)
				}
				rear, err := fit.FitRear(rearCockpit, targetBRP)
				if err != nil {
					t.Fatalf("FitRear: %v", err)
				}
				for stack := 0; float64(stack)*req.SpacerStepMm <= req.MaxSpacersMm; stack++ {
					spacersMm := float64(stack) * req.SpacerStepMm
					for _, stem := range req.Stems {
						build, err := rear.AttachAndEvaluate(spacersMm, stem.Part, req.Handlebar, req.Target.Hands(), req.GripOval)
						if err != nil {
							t.Fatalf("AttachAndEvaluate: %v", err)
						}
						settings := build.Placement().Settings
						angleMiss, _ := build.BRPAngleMiss()
						heightMiss, _ := build.BRPHeightMiss()
						table = append(table, tableRow{
							FrameID:            frame.ID,
							SizeName:           size.Name,
							ForkID:             forkOption.ID,
							StemID:             stem.ID,
							MaxPostInsertionMm: size.Frame.Dimensions().MaxPostInsertionMm,
							SagPercent:         settings.SagPct,
							SpacersMm:          settings.SpacersMm,
							StemLengthMm:       settings.StemLengthMm,
							StemAngleDeg:       settings.StemAngleDeg,
							Status:             build.Status(),
							BRPAngleMissDeg:    angleMiss,
							BRPHeightMissMm:    heightMiss,
							GripRadius:         build.GripR(),
							Build:              &build,
						})
					}
				}
			}
		}
	}
	return table
}

// tableOutcomes are the fit outcomes, best first, as the design lists them.
var tableOutcomes = []fit.Status{fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit, fit.StatusHeightOutOfRange}

func tableOutcomePosition(status fit.Status) int {
	position := slices.Index(tableOutcomes, status)
	if position < 0 {
		panic(fmt.Sprintf("unknown fit status %q", status))
	}
	return position
}

// tableColumn is a column of the table that a query can name.
type tableColumn int

const (
	frameIDTableColumn tableColumn = iota
	sizeNameTableColumn
	forkIDTableColumn
	forkSagPercentTableColumn
	brpAngleMissSizeTableColumn
	brpHeightMissSizeTableColumn
	gripRadiusTableColumn
	spacersTableColumn
	stemIDTableColumn
	stemLengthTableColumn
	stemAngleSizeTableColumn
	stemAngleTableColumn
	maxPostInsertionTableColumn
	tableColumnCount
)

// The names of the columns the tests add to the comparison's own. The stem ID
// breaks ties between stems, and the published insertion limit is a figure
// that some rows of one outcome have and others lack.
const (
	stemIDColumn           = "stem.id"
	maxPostInsertionColumn = "frame.max_post_insertion_mm"
)

func (column tableColumn) String() string {
	switch column {
	case frameIDTableColumn:
		return frameIDColumn
	case sizeNameTableColumn:
		return sizeNameColumn
	case forkIDTableColumn:
		return forkIDColumn
	case forkSagPercentTableColumn:
		return forkSagPercentColumn
	case brpAngleMissSizeTableColumn:
		return brpAngleMissSizeColumn
	case brpHeightMissSizeTableColumn:
		return brpHeightMissSizeColumn
	case gripRadiusTableColumn:
		return gripRadiusColumn
	case spacersTableColumn:
		return spacersColumn
	case stemIDTableColumn:
		return stemIDColumn
	case stemLengthTableColumn:
		return stemLengthColumn
	case stemAngleSizeTableColumn:
		return stemAngleSizeColumn
	case stemAngleTableColumn:
		return stemAngleColumn
	case maxPostInsertionTableColumn:
		return maxPostInsertionColumn
	case tableColumnCount:
	}
	panic(fmt.Sprintf("unknown table column %d", int(column)))
}

// tableValue is a row's value in one column: text or a number, or missing.
type tableValue struct {
	Missing bool
	Text    string
	Number  float64
}

func textValue(text string) tableValue      { return tableValue{Text: text} }
func numberValue(number float64) tableValue { return tableValue{Number: number} }

var missingValue = tableValue{Missing: true}

// value is row's value in column.
func (row tableRow) value(column tableColumn) tableValue {
	switch column {
	case frameIDTableColumn:
		return textValue(row.FrameID)
	case sizeNameTableColumn:
		return textValue(row.SizeName)
	case forkIDTableColumn:
		return textValue(row.ForkID)
	case forkSagPercentTableColumn:
		return numberValue(row.SagPercent)
	case brpAngleMissSizeTableColumn:
		// The design: the BRP angle miss is 0 when the BRP target is reached
		// or only the hands are out of range, the size of the miss at a rear
		// limit, and missing when the height is out of range.
		switch row.Status {
		case fit.StatusReached, fit.StatusHandsOutOfRange:
			return numberValue(0)
		case fit.StatusRearLimit:
			return numberValue(math.Abs(float64(row.BRPAngleMissDeg)))
		case fit.StatusHeightOutOfRange:
			return missingValue
		}
	case brpHeightMissSizeTableColumn:
		// The design: the BRP height miss is 0 except when the height is out
		// of range, where it is the size of the miss.
		if row.Status == fit.StatusHeightOutOfRange {
			return numberValue(math.Abs(row.BRPHeightMissMm))
		}
		return numberValue(0)
	case gripRadiusTableColumn:
		return numberValue(row.GripRadius)
	case spacersTableColumn:
		return numberValue(row.SpacersMm)
	case stemIDTableColumn:
		return textValue(row.StemID)
	case stemLengthTableColumn:
		return numberValue(row.StemLengthMm)
	case stemAngleSizeTableColumn:
		return numberValue(math.Abs(float64(row.StemAngleDeg)))
	case stemAngleTableColumn:
		return numberValue(float64(row.StemAngleDeg))
	case maxPostInsertionTableColumn:
		if row.MaxPostInsertionMm == 0 {
			return missingValue
		}
		return numberValue(row.MaxPostInsertionMm)
	case tableColumnCount:
	}
	panic(fmt.Sprintf("row %s has no value for column %v", row.identity(), column))
}

// sortDirection is the direction of an order key.
type sortDirection int

const (
	smallestFirst sortDirection = iota
	largestFirst
)

type tableOrderKey struct {
	Column    tableColumn
	Direction sortDirection
}

// tableGroupLimit keeps at most Rows rows for each set of values of Columns.
type tableGroupLimit struct {
	Columns []tableColumn
	Rows    int
}

// tableQuery is a query on the table. The outcome always sorts first, before
// Order. A nil PerGroup or Limit means none.
type tableQuery struct {
	Order    []tableOrderKey
	Grouping []tableColumn
	PerGroup *tableGroupLimit
	Limit    *int
}

// String writes the query in a form a person can read and type back in.
func (query tableQuery) String() string {
	var text strings.Builder
	text.WriteString("order = [")
	for i, key := range query.Order {
		if i > 0 {
			text.WriteString(", ")
		}
		text.WriteString(key.Column.String())
		if key.Direction == largestFirst {
			text.WriteString(" desc")
		}
	}
	fmt.Fprintf(&text, "], grouping = %v", query.Grouping)
	if query.PerGroup != nil {
		fmt.Fprintf(&text, ", per group = %d by %v", query.PerGroup.Rows, query.PerGroup.Columns)
	}
	if query.Limit != nil {
		fmt.Fprintf(&text, ", limit = %d", *query.Limit)
	}
	return text.String()
}

// tableCoverage counts what the table's answers exercised, so a test can fail
// when its cases never reach what it exists to check.
type tableCoverage struct {
	// MissingDecided counts comparisons decided by an order key where one row
	// lacks the key's value and the other has it, by direction.
	MissingDecided [2]int
	// PartialCuts counts answers in which a cut dropped at least one row and
	// kept at least one, by cut: grouping, the per-group limit, and the
	// overall limit.
	PartialCuts [3]int
	// SplitPeers counts answers in which a cut kept one row and dropped a row
	// of the same partition that ties with it on every key, by cut.
	SplitPeers [3]int
}

func compareTableValues(a, b tableValue) int {
	if a.Text != b.Text {
		return strings.Compare(a.Text, b.Text)
	}
	switch {
	case a.Number < b.Number:
		return -1
	case a.Number > b.Number:
		return 1
	}
	return 0
}

// compareTableRows orders a before b by the outcome, then by each order key
// in turn. A missing value sorts after a present one in either direction, and
// two missing values tie.
func compareTableRows(query tableQuery, a, b tableRow, coverage *tableCoverage) int {
	if a.Status != b.Status {
		return tableOutcomePosition(a.Status) - tableOutcomePosition(b.Status)
	}
	for _, key := range query.Order {
		aValue, bValue := a.value(key.Column), b.value(key.Column)
		if aValue.Missing || bValue.Missing {
			if aValue.Missing && bValue.Missing {
				continue
			}
			if coverage != nil {
				coverage.MissingDecided[key.Direction]++
			}
			if aValue.Missing {
				return 1
			}
			return -1
		}
		order := compareTableValues(aValue, bValue)
		if key.Direction == largestFirst {
			order = -order
		}
		if order != 0 {
			return order
		}
	}
	return 0
}

// partitionKey is row's set of values in columns, with every missing value
// alike.
func partitionKey(row tableRow, columns []tableColumn) string {
	var key strings.Builder
	for _, column := range columns {
		value := row.value(column)
		if value.Missing {
			key.WriteString("missing|")
			continue
		}
		fmt.Fprintf(&key, "%q %v|", value.Text, value.Number)
	}
	return key.String()
}

// keepFirstOfEachPartition keeps the first rowsPerPartition rows of each set
// of values of columns, in the order sorted holds them. It reports whether it
// dropped a row that ties on every key of query with a kept row of its
// partition.
func keepFirstOfEachPartition(query tableQuery, sorted []tableRow, columns []tableColumn, rowsPerPartition int) (kept []tableRow, splitPeers bool) {
	counts := map[string]int{}
	lastKept := map[string]tableRow{}
	for _, row := range sorted {
		key := partitionKey(row, columns)
		if counts[key] < rowsPerPartition {
			counts[key]++
			lastKept[key] = row
			kept = append(kept, row)
			continue
		}
		// Peers sit together in sorted, so a dropped row that ties with any
		// kept row of its partition ties with the last one kept.
		if last, hasKept := lastKept[key]; hasKept && compareTableRows(query, last, row, nil) == 0 {
			splitPeers = true
		}
	}
	return kept, splitPeers
}

// sortTable sorts the whole table by the outcome and query's order keys,
// keeping rows that tie on every key in the order table holds them.
// coverage may be nil.
func sortTable(query tableQuery, table []tableRow, coverage *tableCoverage) []tableRow {
	rows := slices.Clone(table)
	slices.SortStableFunc(rows, func(a, b tableRow) int { return compareTableRows(query, a, b, coverage) })
	return rows
}

// cutSortedTable applies each cut the query sets, in turn, to the whole
// sorted table. coverage may be nil.
func cutSortedTable(query tableQuery, sorted []tableRow, coverage *tableCoverage) []tableRow {
	rows := sorted
	cut := func(which int, after []tableRow, splitPeers bool) {
		if coverage != nil {
			if len(after) < len(rows) && len(after) > 0 {
				coverage.PartialCuts[which]++
			}
			if splitPeers {
				coverage.SplitPeers[which]++
			}
		}
		rows = after
	}
	if len(query.Grouping) > 0 {
		kept, splitPeers := keepFirstOfEachPartition(query, rows, query.Grouping, 1)
		cut(0, kept, splitPeers)
	}
	if query.PerGroup != nil {
		kept, splitPeers := keepFirstOfEachPartition(query, rows, query.PerGroup.Columns, query.PerGroup.Rows)
		cut(1, kept, splitPeers)
	}
	if query.Limit != nil {
		limit := *query.Limit
		splitPeers := limit > 0 && limit < len(rows) && compareTableRows(query, rows[limit-1], rows[limit], nil) == 0
		cut(2, rows[:min(len(rows), limit)], splitPeers)
	}
	return rows
}

// answerTableQuery sorts the whole table, keeping rows that tie on every key
// in the order table holds them, then applies each cut the query sets to the
// whole sorted list in turn. coverage may be nil.
func answerTableQuery(query tableQuery, table []tableRow, coverage *tableCoverage) []tableRow {
	return cutSortedTable(query, sortTable(query, table, coverage), coverage)
}

// maxPeerOrders bounds how many orders of the peers everyPeerOrderAnswer
// tries, so a test whose table has too many ties fails instead of running for
// hours.
const maxPeerOrders = 200_000

// everyPeerOrderAnswer returns every answer to query that some order of the
// table's peers gives, each as its rows' identities joined by spaces. The
// answer is as if the whole table were sorted once with its peers in some
// order, and the cuts then used that one order, so it tries every order of
// every run of peers in the sorted table.
func everyPeerOrderAnswer(t *testing.T, query tableQuery, table []tableRow) map[string]bool {
	t.Helper()
	sorted := sortTable(query, table, nil)
	var runs [][]tableRow
	orders := 1
	for start := 0; start < len(sorted); {
		end := start + 1
		for end < len(sorted) && compareTableRows(query, sorted[start], sorted[end], nil) == 0 {
			end++
		}
		runs = append(runs, sorted[start:end])
		for count := 2; count <= end-start; count++ {
			orders *= count
		}
		if orders > maxPeerOrders {
			t.Fatalf("the table has more than %d orders of its peers under %v", maxPeerOrders, query)
		}
		start = end
	}
	answers := map[string]bool{}
	var visit func(run int, prefix []tableRow)
	visit = func(run int, prefix []tableRow) {
		if run == len(runs) {
			answers[strings.Join(rowIdentities(cutSortedTable(query, prefix, nil)), " ")] = true
			return
		}
		for _, order := range permutations(runs[run]) {
			visit(run+1, slices.Concat(prefix, order))
		}
	}
	visit(0, nil)
	return answers
}

// permutations returns every order of rows.
func permutations(rows []tableRow) [][]tableRow {
	if len(rows) <= 1 {
		return [][]tableRow{slices.Clone(rows)}
	}
	var all [][]tableRow
	for i := range rows {
		rest := slices.Concat(rows[:i], rows[i+1:])
		for _, tail := range permutations(rest) {
			all = append(all, append([]tableRow{rows[i]}, tail...))
		}
	}
	return all
}
