package measurements

import (
	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// FenrirFrameset exposes the session's installed frameset to tests.
func FenrirFrameset() (*assembly.Frameset, error) { return fenrirFrameset() }

// FenrirSeatpost exposes the session's installed seatpost to tests.
func FenrirSeatpost() (parts.LinkagePost, error) { return fenrirSeatpost() }

// FenrirStaticClampToGrip is the session's measured static clamp-to-grip
// displacement, the reading the handlebar was built from.
func FenrirStaticClampToGrip() pose.Vector {
	return bounds.UnsafeStaticVector(fenrirStaticClampToGripXMm, fenrirStaticClampToGripYMm)
}
