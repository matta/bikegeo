package query_test

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

var recordCompareOrder = flag.Bool("record-compare-order", false, "rewrite "+compareOrderFile+" from the current code")

const (
	compareOrderFile = "testdata/start_compare_order.tsv"

	// compareOrderTextColumns is how many leading columns must match exactly.
	// The rest are the fitted saddle position in mm.
	compareOrderTextColumns = 9
	compareOrderHeader      = "frame\tsize\tfork_static_a2c_mm\tfork_offset_mm\tfork_sag_pct\toutcome\tstem_length_mm\tstem_angle_deg\tspacers_mm\tinsertion_mm\trail_offset_mm"

	// saddlePositionToleranceMm allows for the file's four decimals and for round-off
	// that differs between processors. It is far below any real change of fit.
	saddlePositionToleranceMm = 1e-3
)

// TestStartCompareOrderIsUnchanged is a temporary characterization test. It
// compares the starting /compare query's best build for every frame, size, and
// fork, in order, with a recording of the code that ranked them by
// fit.CompareBuilds. The recording shows only that replacing that code changes
// no row and no position; it is not evidence that the order is right. No two
// rows tie, so a correct program has only one order to produce. No
// hardware tie-break (spacers, stem length, stem angle) decides any row either,
// so this can't catch a wrong one.
//
// Delete it with its recording when docs/QUERY_CLAUSES_DESIGN.md is fully
// built, or when the starting query's order changes on purpose. Until then a mismatch is
// a surprise to explain, not a reason to record again. A catalog change that
// adds or alters rows is the exception: record again with
//
//	go test ./internal/query -run TestStartCompareOrderIsUnchanged -record-compare-order
//
// and check that the rows it didn't touch kept their order.
//
// Rows give fork dimensions rather than fork IDs, because the IDs built from
// those dimensions are going away.
func TestStartCompareOrderIsUnchanged(t *testing.T) {
	q := compareWith(func(q *query.Compare) {
		q.Limit = query.Limit{RowsPerFrame: document.Some(0)} // every row
	})
	got := []string{compareOrderHeader}
	for _, row := range mustSelectAndResolve(t, querytest.MustResolveCompare(t, q)).Rows {
		placement := row.Build.Placement()
		s := placement.Settings
		got = append(got, fmt.Sprintf("%s\t%s\t%v\t%v\t%v\t%s\t%v\t%v\t%v\t%.4f\t%.4f",
			row.Setup.FrameID, row.Setup.SizeName, s.ForkA2cMm, placement.Frameset.ForkRakeMm, s.SagPct,
			row.Build.Status(), s.StemLengthMm, float64(s.StemAngleDeg), s.SpacersMm,
			s.PostInsertMm, s.RailOffsetMm))
	}

	if *recordCompareOrder {
		if err := os.WriteFile(compareOrderFile, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	recorded, err := os.ReadFile(compareOrderFile)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(recorded), "\n"), "\n")
	if len(want) < 2 {
		t.Fatalf("%s records no rows", compareOrderFile)
	}
	for i := range min(len(got), len(want)) {
		if !sameCompareOrderLine(t, got[i], want[i]) {
			t.Fatalf("%s:%d: first difference\n got %s\nwant %s", compareOrderFile, i+1, got[i], want[i])
		}
	}
	if len(got) != len(want) {
		t.Fatalf("got %d rows, want %d", len(got)-1, len(want)-1)
	}
}

// sameCompareOrderLine reports whether two lines of compareOrderFile name the
// same build, with saddle positions within saddlePositionToleranceMm.
func sameCompareOrderLine(t *testing.T, got, want string) bool {
	t.Helper()
	if got == want {
		return true
	}
	gotColumns, wantColumns := strings.Split(got, "\t"), strings.Split(want, "\t")
	if len(gotColumns) != len(wantColumns) {
		return false
	}
	for i := range gotColumns {
		if gotColumns[i] == wantColumns[i] {
			continue
		}
		if i < compareOrderTextColumns {
			return false
		}
		gotMm, gotErr := strconv.ParseFloat(gotColumns[i], 64)
		wantMm, wantErr := strconv.ParseFloat(wantColumns[i], 64)
		if gotErr != nil || wantErr != nil || math.Abs(gotMm-wantMm) > saddlePositionToleranceMm {
			return false
		}
	}
	return true
}
