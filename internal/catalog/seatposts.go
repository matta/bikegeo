// Generic rigid seatposts and the Redshift ShockStop PRO linkage seatpost, stock
// and with the FAIR Drop Best adapter.

package catalog

import (
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/partdata"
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

// Seatposts returns the catalog seatposts in their declared order.
func Seatposts() []Seatpost {
	records, err := partdata.Seatposts()
	if err != nil {
		panic(err)
	}
	posts := make([]Seatpost, len(records))
	for index, record := range records {
		posts[index] = Seatpost{ID: record.ID, Name: record.Name, Part: record.Part}
	}
	return posts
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
