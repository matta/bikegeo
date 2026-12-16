package fenrir

import (
	"sync"

	"github.com/matta/bikegeo/internal/survey"
)

// solveForkCoupled solves the fork-coupled survey once for all tests, which
// would otherwise spend most of their time repeating it.
var solveForkCoupled = sync.OnceValue(func() *survey.Report {
	return survey.Solve(BuildSurvey(FrameForkCoupled), survey.SolveOptions{SuggestNext: true})
})

// SolvedForkCoupled returns the solved fork-coupled survey with its suggested
// readings. Callers may flag outputs on the report they get, but share
// everything else in it and must not change it.
func SolvedForkCoupled() *survey.Report {
	report := *solveForkCoupled()
	return &report
}
