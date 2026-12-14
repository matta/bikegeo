// Which suspension forks a query needs a seated sag for.

package query

import (
	"slices"

	"github.com/matta/bikegeo/internal/catalog"
)

// SuspensionForks returns every suspension fork some catalog frame offers, in
// catalog order: the forks a compare query needs a sag for.
func SuspensionForks() []catalog.ForkOption {
	offered := make(map[string]bool)
	for _, frame := range catalog.Frames() {
		for _, opt := range frame.ForkOptions() {
			offered[opt.ID()] = true
		}
	}
	var out []catalog.ForkOption
	for _, fork := range catalog.Forks() {
		if !fork.Travel.IsSuspension() {
			continue
		}
		for _, variant := range fork.Variants {
			if offered[fork.VariantID(variant)] {
				out = append(out, catalog.ForkOption{Fork: fork, Variant: variant})
			}
		}
	}
	return out
}

func isRigidForkID(id string) bool {
	return slices.ContainsFunc(catalog.Forks(), func(fork catalog.Fork) bool {
		return !fork.Travel.IsSuspension() && slices.ContainsFunc(fork.Variants, func(v catalog.ForkVariant) bool {
			return fork.VariantID(v) == id
		})
	})
}

func containsForkID(forks []catalog.ForkOption, id string) bool {
	return slices.ContainsFunc(forks, func(fork catalog.ForkOption) bool { return fork.ID() == id })
}
