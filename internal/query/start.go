// The starting queries: complete /bike and /compare queries, kept as data
// files, that entry links open.

package query

import (
	"fmt"
	"sync"

	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/document"
)

// The starting query files in the data directory.
const (
	StartBikeFile    = "start_bike.toml"
	StartCompareFile = "start_compare.toml"
)

var (
	startBike    = sync.OnceValue(func() Bike { return mustReadStart[Bike](StartBikeFile) })
	startCompare = sync.OnceValue(func() Compare { return mustReadStart[Compare](StartCompareFile) })
)

// StartBike returns the starting /bike query.
func StartBike() Bike { return startBike() }

// StartCompare returns the starting /compare query.
func StartCompare() Compare { return startCompare() }

// BikeEntryURL is the /bike URL web entry links open: the starting bike query.
func BikeEntryURL() string { return "/bike?" + document.Flatten(StartBike()).Encode() }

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
