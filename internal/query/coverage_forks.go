// Coverage fork filters turn catalog IDs and travel classes into a match
// against the forks already offered by each frame.

package query

import (
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/parts"
)

// resolveCoverageForkFilter turns the filter values into a match, or nil to
// keep every fork. A value that names no fork class, travel, or ID is
// reported against the filter's path.
func resolveCoverageForkFilter(values []string, errs *document.Errors) func(compare.Fork) bool {
	if len(values) == 0 {
		return nil
	}
	variantsByID := make(map[string][]string)
	travelByValue := make(map[string]parts.ForkTravel)
	for _, model := range catalog.Forks() {
		if model.Travel.IsSuspension() {
			travelByValue[strconv.Itoa(int(model.Travel.Mm()))] = model.Travel
		}
		variants := make([]string, 0, len(model.Variants))
		for _, variant := range model.Variants {
			id := model.VariantID(variant)
			variantsByID[id] = []string{id}
			variants = append(variants, id)
		}
		variantsByID[model.ID] = variants
	}

	var all, rigid, suspension bool
	travels := make(map[parts.ForkTravel]bool)
	variants := make(map[string]bool)
	for _, value := range values {
		value = strings.TrimSpace(value)
		switch value {
		case "all":
			all = true
		case "rigid":
			rigid = true
		case "suspension":
			suspension = true
		default:
			if travel, ok := travelByValue[value]; ok {
				travels[travel] = true
			} else if ids, ok := variantsByID[value]; ok {
				for _, id := range ids {
					variants[id] = true
				}
			} else {
				*errs = append(*errs, fieldError(coverageForkPath, value, "invalid fork filter %q; use all, rigid, suspension, a catalog suspension travel in mm, a fork model ID or a variant ID", value))
			}
		}
	}
	if all {
		return nil
	}
	return func(fork compare.Fork) bool {
		return (rigid && fork.Travel == parts.TravelRigid) ||
			(suspension && fork.Travel.IsSuspension()) ||
			travels[fork.Travel] || variants[fork.ID]
	}
}
