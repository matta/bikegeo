// The starting queries: complete bike, compare, and coverage queries, kept as
// data files.

package query

import (
	"fmt"
	"sync"

	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/document"
)

// The starting query files in the data directory.
const (
	StartBikeFile     = "start_bike.toml"
	StartCompareFile  = "start_compare.toml"
	StartCoverageFile = "start_coverage.toml"
)

var (
	startBike     = sync.OnceValue(func() Bike { return mustReadStart[Bike](StartBikeFile) })
	startCompare  = sync.OnceValue(func() Compare { return mustReadStart[Compare](StartCompareFile) })
	startCoverage = sync.OnceValue(func() Coverage { return mustReadStart[Coverage](StartCoverageFile) })
)

// StartBike returns the starting /bike query.
func StartBike() Bike { return startBike() }

// StartCompare returns the starting /compare query.
func StartCompare() Compare { return startCompare() }

// StartCoverage returns the starting coverage query.
func StartCoverage() Coverage { return startCoverage() }

// mustReadStart decodes an embedded starting query. The file ships with the
// program, so a file that does not decode is a bug.
func mustReadStart[T any](name string) T {
	f, err := data.Files().Open(name)
	if err != nil {
		panic(fmt.Sprintf("query: starting query: %v", err))
	}
	defer func() { _ = f.Close() }()
	tree, err := document.Read(f)
	if err != nil {
		panic(fmt.Sprintf("query: starting query %s: %v", name, err))
	}
	var q T
	if err := document.Decode(tree, &q); err != nil {
		panic(fmt.Sprintf("query: starting query %s: %v", name, err))
	}
	return q
}
