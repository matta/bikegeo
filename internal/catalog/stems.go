// Catalog stem inventory and default front-cockpit constants.

package catalog

import (
	"fmt"
	"sort"

	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// Stem is one concrete catalog stem: a length in millimeters and a signed angle
// in degrees (negative drops, matching parts.Stem.AngleDeg()).
type Stem struct {
	LengthMm float64
	AngleDeg pose.Deg
}

// stemAngle is one angle entry in the stem inventory. Reversible entries
// ("+/-X") are flip-flop stems sold as both −X° and +X°.
type stemAngle struct {
	Deg        pose.Deg
	Reversible bool
}

func flip(deg pose.Deg) stemAngle  { return stemAngle{Deg: deg, Reversible: true} }
func fixed(deg pose.Deg) stemAngle { return stemAngle{Deg: deg} }

// stemLength is one stem length and its available angles in the stem inventory.
type stemLength struct {
	LengthMm float64
	Angles   []stemAngle
}

var stemLengths = []stemLength{
	{
		LengthMm: 40,
		Angles:   []stemAngle{fixed(0), flip(6)},
	},
	{
		LengthMm: 50,
		Angles:   []stemAngle{fixed(0), flip(6), flip(5), fixed(-17), fixed(-20)},
	},
	{
		LengthMm: 60,
		Angles:   []stemAngle{fixed(0), flip(6), flip(7), flip(12), flip(17), fixed(-20), flip(30)},
	},
	{
		LengthMm: 70,
		Angles:   []stemAngle{flip(6), flip(7), fixed(0), flip(10), flip(12), flip(15), flip(17), fixed(-20), flip(30)},
	},
	{
		LengthMm: 80,
		Angles:   []stemAngle{flip(6), flip(7), fixed(0), flip(10), flip(12), flip(17), fixed(-20), flip(30)},
	},
	{
		LengthMm: 90,
		Angles:   []stemAngle{flip(6), flip(7), fixed(0), flip(10), fixed(-12), flip(15), flip(17), fixed(-20), flip(30)},
	},
	{
		LengthMm: 100,
		Angles:   []stemAngle{flip(6), flip(7), fixed(0), flip(10), fixed(-12), flip(17), fixed(-20), flip(30)},
	},
	{
		LengthMm: 110,
		Angles:   []stemAngle{flip(6), flip(7), fixed(0), flip(10), fixed(-12), flip(17), fixed(-20), flip(30)},
	},
	{
		LengthMm: 120,
		Angles:   []stemAngle{flip(6), flip(7), fixed(0), flip(10), flip(12), flip(17), fixed(-20), flip(30)},
	},
}

// Stems returns the 107 catalog stems, ordered by length and then by signed
// angle, both ascending.
func Stems() []Stem {
	var out []Stem
	for _, sl := range stemLengths {
		seen := make(map[pose.Deg]bool, len(sl.Angles)*2)
		for _, e := range sl.Angles {
			if e.Reversible {
				for _, deg := range []pose.Deg{-e.Deg, e.Deg} {
					seen[deg] = true
				}
			} else {
				seen[e.Deg] = true
			}
		}
		for deg := range seen {
			out = append(out, Stem{
				LengthMm: sl.LengthMm,
				AngleDeg: deg,
			})
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].LengthMm != out[j].LengthMm {
			return out[i].LengthMm < out[j].LengthMm
		}
		return out[i].AngleDeg < out[j].AngleDeg
	})
	return out
}

// StemOptions returns the 107 catalog stems in fit.StemOption form for build
// fitting.
func StemOptions() []fit.StemOption {
	stems := Stems()
	out := make([]fit.StemOption, len(stems))
	for i, s := range stems {
		part, err := parts.NewStem(DefaultStemClampHeightMm, s.LengthMm, s.AngleDeg)
		if err != nil {
			panic(err)
		}
		out[i] = fit.StemOption{
			ID:   fmt.Sprintf("generic-%g-%+g", s.LengthMm, s.AngleDeg),
			Part: part,
		}
	}
	return out
}

// StemByID returns the catalog stem with the exact ID.
func StemByID(id string) (fit.StemOption, bool) {
	for _, stem := range StemOptions() {
		if stem.ID == id {
			return stem, true
		}
	}
	return fit.StemOption{}, false
}

// SpacerStepMm is the steerer spacer increment build fitting enumerates. It is
// 1 mm to match real steerer spacers, which come in 1 mm steps, so a fit that
// needs a 7 mm stack is found rather than missed at the next 5 mm stack.
// The default stem clamp height (40 mm), length/angle (60 mm, -6°), and spacer
// stack (20 mm) are illustrative.
const (
	SpacerStepMm             = 1.0
	DefaultSpacersMm         = 20.0
	DefaultStemClampHeightMm = 40.0
	DefaultStemLengthMm      = 60.0
	DefaultStemAngleDeg      = pose.Deg(-6.0)
)
