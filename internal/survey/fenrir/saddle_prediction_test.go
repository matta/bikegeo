package fenrir

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/survey"
)

// installedSaddleFixture mates the catalog Fenrir L (rear chip) at the
// survey's solved fork length, as Reconcile does, with the installed post.
func installedSaddleFixture(t *testing.T) (*survey.Report, *assembly.Frameset, assembly.StaticTransfer, catalog.Seatpost) {
	t.Helper()
	rep := survey.Solve(BuildSurvey(FrameForkCoupled), survey.SolveOptions{})
	if rep.Status != survey.StatusConverged {
		t.Fatalf("survey failed: %s (%s)", rep.Status, rep.Message)
	}
	frame, _ := catalog.FrameByID("otso-fenrir-stainless-rear")
	size, _ := frame.Size("L")
	fs, err := mateCatalogFrameset(frame.InstalledDims(size), rep.Outputs["fork_a2c"].Value)
	if err != nil {
		t.Fatal(err)
	}
	post, ok := catalog.SeatpostByID(shockStopSeatpostID)
	if !ok {
		t.Fatalf("catalog seatpost %s missing", shockStopSeatpostID)
	}
	transfer, err := assembly.NewStaticTransfer(fs, post.Part)
	if err != nil {
		t.Fatal(err)
	}
	return rep, fs, transfer, post
}

// TestInstalledSaddleMatchesHandCalculation places BRP by hand from the seat
// tube top and checks the prediction against it. In StaticWorld the shaft
// leaves the seat tube top along the seat axis. The Drop Best's rail clamp sits
// at the exposed length (357 mm total less 122.7 mm inserted) up the shaft and
// 37.1 mm rearward of it, from its source record. The rails rise 6.5° toward
// the front (HM38). A −7.5 mm rail offset puts the rail center 7.5 mm ahead of
// the clamp along the rails, and the SQlab 610's BRP sits 20 mm ahead of the
// rail center and 37.25 mm above the rails, from its bench readings.
func TestInstalledSaddleMatchesHandCalculation(t *testing.T) {
	_, fs, transfer, post := installedSaddleFixture(t)
	in := saddleInputs{installedPostInsertionMm, installedSaddleRailOffsetMm, installedStaticRailPitchDeg}
	got, err := placeInstalledSaddle(fs, transfer, post.Part, catalog.DefaultSaddle().Part, in)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(installedPostInsertionMm-122.7) > 1e-9 {
		t.Errorf("installed insertion = %v mm, want 126 − 3.3 = 122.7", installedPostInsertionMm)
	}
	seatAxis := got.seatTubeTop.Sub(fs.Place(bounds.Static).BB.Origin())
	upX, upY := seatAxis.X()/seatAxis.Norm(), seatAxis.Y()/seatAxis.Norm()
	// Rearward perpendicular to an up-and-back shaft: turn it 90° counterclockwise.
	rearX, rearY := -upY, upX
	exposed := 357.0 - 122.7
	clampX := got.seatTubeTop.X() + exposed*upX + 37.1*rearX
	clampY := got.seatTubeTop.Y() + exposed*upY + 37.1*rearY
	pitch := 6.5 * math.Pi / 180
	railX, railY := math.Cos(pitch), math.Sin(pitch)
	normX, normY := -railY, railX
	along := 7.5 + 20.0
	wantX := clampX + along*railX + 37.25*normX
	wantY := clampY + along*railY + 37.25*normY

	if math.Abs(got.brp.X()-wantX) > 0.01 || math.Abs(got.brp.Y()-wantY) > 0.01 {
		t.Errorf("predicted static BRP = (%.3f, %.3f), hand calculation (%.3f, %.3f)", got.brp.X(), got.brp.Y(), wantX, wantY)
	}
}

// TestInstalledSaddlePredictsSurveyedBRP is the end-to-end check of the
// catalog against the bike: the installed rear cockpit, placed from catalog
// parts and installed settings, puts static BRP within 2σ of the surveyed BRP
// in every comparison, where σ combines the survey's and the part models'.
func TestInstalledSaddlePredictsSurveyedBRP(t *testing.T) {
	rep, fs, transfer, post := installedSaddleFixture(t)
	sp, err := predictInstalledSaddle(rep, fs, transfer, post)
	if err != nil {
		t.Fatal(err)
	}
	if len(sp.Comparisons) != 4 {
		t.Fatalf("got %d comparisons, want BRP x and y from BB and from the seat tube top", len(sp.Comparisons))
	}
	for _, c := range sp.Comparisons {
		if !c.Within2Sig {
			t.Errorf("%s: measured %.2f, predicted %.2f, gap %+.2f mm beyond 2σ (%.2f mm)", c.Name, c.Measured, c.Predicted, c.Diff, 2*c.CombinedSigma)
		}
	}
}
