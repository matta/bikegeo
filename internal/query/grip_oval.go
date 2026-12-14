// The grip oval setting's query keys, shared by every query that fits hands,
// and the values web entry links submit for every required setting.

package query

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
)

// The grip oval's semi-axes are in millimeters and its heading is the major
// axis's DynamicWorld heading in degrees.
const (
	gripOvalMinorKey   = "grip_oval_minor"
	gripOvalMajorKey   = "grip_oval_major"
	gripOvalHeadingKey = "grip_oval_heading"
)

var gripOvalKeys = []string{gripOvalMinorKey, gripOvalMajorKey, gripOvalHeadingKey}

// EntryValues returns the values a web entry link submits for every required
// setting of a bike or coverage query, with a sag for every suspension fork, so
// each one is visible in the URL and form. The parsers never apply them: a
// query that omits a required setting is rejected.
func EntryValues() url.Values {
	v := gripOvalEntryValues()
	for _, fork := range SuspensionForks() {
		v.Add(SagKey, entrySagValue(fork))
	}
	return v
}

func gripOvalEntryValues() url.Values {
	oval := entrySettings(nil).GripOval
	return url.Values{
		gripOvalMinorKey:   {FormatFloat(oval.SemiMinorMm)},
		gripOvalMajorKey:   {FormatFloat(oval.SemiMajorMm)},
		gripOvalHeadingKey: {FormatFloat(float64(oval.MajorAxisHeadingDeg))},
	}
}

// BikeEntryURL is the /bike URL web entry links open. It carries a sag only
// for the forks the default bike evaluates.
func BikeEntryURL() string {
	v := gripOvalEntryValues()
	b := DefaultBike()
	for _, fork := range b.SagForks() {
		v.Add(SagKey, SagValue(fork.ID(), b.ForkSagPct[fork.ID()]))
	}
	return "/bike?" + v.Encode()
}

// SetGripOval writes oval's query keys into v.
func SetGripOval(v url.Values, oval fit.GripOval) {
	v.Set(gripOvalMinorKey, FormatFloat(oval.SemiMinorMm()))
	v.Set(gripOvalMajorKey, FormatFloat(oval.SemiMajorMm()))
	v.Set(gripOvalHeadingKey, FormatFloat(float64(oval.MajorAxisHeadingDeg())))
}

// parseGripOval reads the required grip oval setting. Every rejection is an
// *InputError naming its query key.
func parseGripOval(q url.Values) (fit.GripOval, error) {
	var values [3]float64
	for i, key := range gripOvalKeys {
		raw := strings.TrimSpace(q.Get(key))
		if raw == "" {
			return fit.GripOval{}, &InputError{Field: key, Err: fmt.Errorf("%s is required", key)}
		}
		v, ok := parseFiniteFloat(raw)
		if !ok {
			return fit.GripOval{}, &InputError{Field: key, Err: fmt.Errorf("%s must be a finite number, got %q", key, raw)}
		}
		values[i] = v
	}
	oval, err := fit.NewGripOval(values[0], values[1], pose.Deg(values[2]))
	if err == nil {
		return oval, nil
	}
	var inputErr *bounds.InputError
	if !errors.As(err, &inputErr) {
		return fit.GripOval{}, err
	}
	keys := map[bounds.InputField]string{
		bounds.InputGripOvalMinor:   gripOvalMinorKey,
		bounds.InputGripOvalMajor:   gripOvalMajorKey,
		bounds.InputGripOvalHeading: gripOvalHeadingKey,
	}
	key, ok := keys[inputErr.Field]
	if !ok {
		return fit.GripOval{}, err
	}
	return fit.GripOval{}, &InputError{Field: key, Err: err}
}
