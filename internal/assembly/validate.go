// Shared numeric finiteness checks and input-error helpers for assembly stages.

package assembly

import (
	"math"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

func invalidInput(field bounds.InputField, format string, args ...any) error {
	return bounds.NewInputError(field, format, args...)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func isFinitePoint(p pose.Point) bool {
	return isFinite(p.X()) && isFinite(p.Y())
}
