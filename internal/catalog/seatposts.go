// Generic rigid seatposts and the Redshift ShockStop PRO linkage seatpost, stock
// and with the FAIR Drop Best adapter.

package catalog

import (
	"fmt"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
)

// Seatpost is one seatpost the workbench can install. Its insertion comes from
// the workbench state.
type Seatpost struct {
	ID   string
	Name string
	Part parts.Seatpost
}

// TotalLengthMm returns the post's nominal length from bottom tip to clamp pivot.
func (p Seatpost) TotalLengthMm() float64 {
	return p.Part.TotalLengthMm()
}

// SetbackMm returns the post's dynamic rearward clamp offset from the shaft centerline.
func (p Seatpost) SetbackMm() float64 {
	return p.Part.RailClamp(bounds.Dynamic).CradleInParent.OriginInDst().Y()
}

// RailClampLengthMm returns the fore-aft rail clamping footprint.
func (p Seatpost) RailClampLengthMm() float64 {
	return p.Part.RailClamp(bounds.Static).ClampLengthMm
}

const (
	// Model the generic zero-offset post with the Ritchey Comp Trail Zero's
	// nominal length and minimum insertion. The workbench uses a simplified clamp.
	// https://ritcheylogic.com/bike/seatposts/comp-trail-zero-seatpost
	// illustrative: the 365 mm maximum insertion (35 mm head stack height)
	genericPostLengthMm       = 400.0
	genericPostMaxInsertionMm = 365.0
	genericPostMinInsertionMm = 100.0
)

// The Redshift ShockStop PRO's shaft and linkage, shared by the stock post and
// the post with the FAIR Drop Best, which bolts rigidly onto the same head.
const (
	// catalog: matches the 100 mm Cane Creek ST27316 shim
	shockStopMinInsertionMm = 100.0
	// inferred: the parallelogram linkage's chord at 20% of its 35 mm travel,
	// in SeatpostLocal (+X up the shaft, +Y rearward perpendicular to it),
	// measured from Redshift's dimension photo. The head translates without
	// tilting, so everything clamped to it moves by this step.
	shockStopSagAlongShaftMm = -4.3
	shockStopSagRearwardMm   = 5.5
)

func mustRigidPost(total, minIns, maxIns, setback, clampLen float64) parts.RigidPost {
	p, err := parts.NewRigidPost(total, minIns, maxIns, setback, clampLen)
	if err != nil {
		panic(fmt.Sprintf("catalog: invalid rigid seatpost: %v", err))
	}
	return p
}

func mustLinkagePost(total, minIns, maxIns, staticSetback, clampLen, sagAlongShaft, sagRearward float64) parts.LinkagePost {
	p, err := parts.NewLinkagePost(total, minIns, maxIns, staticSetback, clampLen, sagAlongShaft, sagRearward)
	if err != nil {
		panic(fmt.Sprintf("catalog: invalid linkage seatpost: %v", err))
	}
	return p
}

// genericSeatpost is an illustrative generic post with the Ritchey-based
// length and insertion limits above.
func genericSeatpost(id string, setbackMm float64) Seatpost {
	return Seatpost{
		ID:   id,
		Name: fmt.Sprintf("Generic %.0f mm setback post", setbackMm),
		Part: mustRigidPost(
			genericPostLengthMm,
			genericPostMinInsertionMm,
			genericPostMaxInsertionMm,
			setbackMm,
			30.0, // measured
		),
	}
}

// Seatposts returns the three generic setback posts, the Redshift ShockStop
// PRO, and the ShockStop PRO with the FAIR Drop Best installed on Matt's Fenrir.
func Seatposts() []Seatpost {
	return []Seatpost{
		genericSeatpost("setback_0", 0),
		genericSeatpost("setback_15", 15),
		genericSeatpost("setback_25", 25),
		// Static setback is Redshift's published rest offset (7 mm). The sag
		// step is fixed to the post, so its world direction follows each
		// frame's seat tube angle and dynamic pitch.
		// seatpost_redshift_shockstop_pro.md gives the link-angle measurement
		// and its check against Redshift's published figures.
		{
			ID:   "redshift_shockstop_pro",
			Name: "Redshift ShockStop PRO (7 mm static setback, 20% sag step)",
			Part: mustLinkagePost(
				350.0, // catalog
				shockStopMinInsertionMm,
				250.0, // illustrative: 100 mm linkage stack height
				7.0,   // catalog: published rest offset
				30.0,  // illustrative
				shockStopSagAlongShaftMm,
				shockStopSagRearwardMm,
			),
		},
		// Matt's installed post: the same ShockStop PRO 27.2 × 350 mm with the
		// FAIR Drop Best bolted onto the linkage head in place of Redshift's
		// clamp. Length, setback, and clamp footprint are bench measurements
		// of the assembled post. The shaft and linkage are the stock post's.
		// seatpost_redshift_shockstop_pro_drop_best.md gives the readings and
		// their closure checks.
		{
			ID:   "redshift_shockstop_pro_drop_best",
			Name: "Redshift ShockStop PRO + FAIR Drop Best (37 mm static setback, 20% sag step)",
			Part: mustLinkagePost(
				357.0, // measured: shaft bottom to rail-clamp center, along the shaft
				shockStopMinInsertionMm,
				260.0, // catalog: Redshift's 350 mm drawing, shaft bottom to linkage flare
				37.1,  // derived from bench readings: rail-clamp center behind the shaft centerline
				45.0,  // measured
				shockStopSagAlongShaftMm,
				shockStopSagRearwardMm,
			),
		},
	}
}

// DefaultSeatpostID is the default seatpost for /compare and /bike.
const DefaultSeatpostID = "redshift_shockstop_pro"

// SeatpostByID returns the seatpost with the exact ID.
func SeatpostByID(id string) (Seatpost, bool) {
	for _, p := range Seatposts() {
		if p.ID == id {
			return p, true
		}
	}
	return Seatpost{}, false
}
