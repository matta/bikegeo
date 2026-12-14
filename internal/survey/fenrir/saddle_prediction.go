// Prediction of the surveyed static BRP from the catalog Fenrir and Matt's
// installed seatpost and saddle at their installed settings: the end-to-end
// test of whether the catalog places a real bike's saddle where it is.

package fenrir

import (
	"fmt"
	"math"
	"strings"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/survey"
)

// The rear cockpit as installed during the survey, as bikegeo's settings.
const (
	// The top of the seat clamp sits even with the shaft's printed "12" mark
	// (HM55), which is 126 mm above the bottom of the shaft. The clamp's top
	// stands 3.3 mm above the seat tube's top face (HM82): the shim's 2 mm lip
	// and the clamp's 1.3 mm. bikegeo measures insertion from the tube's top
	// face.
	installedClampTopMarkMm       = 126.0
	installedClampAboveTubeTopMm  = 3.3
	installedPostInsertionMm      = installedClampTopMarkMm - installedClampAboveTubeTopMm
	installedSaddleRailOffsetMm   = 8.5 // HM56: slammed forward, +8.5 mm forward limit for a 43 mm clamp on 60 mm of rail
	installedStaticRailPitchDeg   = 6.5 // HM38: Klein spot check, rails rising toward the front
	installedStaticRailPitchSigma = 0.8
)

// Part-model uncertainties at 1σ, from the post's and saddle's source records.
// Insertion and post length both move the clamp along the shaft, so they
// combine into one along-shaft term.
var (
	alongShaftSigmaMm = math.Hypot(
		2.5, // post length: ruler held parallel to the shaft beside an offset clamp
		1.0, // insertion: reading the "12" mark and the clamp's height
	)
	postSetbackSigmaMm  = 1.75 // static setback: two derivations from bench edges
	railPositionSigmaMm = math.Hypot(
		2.0, // BRP's station on the rails, measured at the +20 mm rail mark
		1.0, // reading the rail mark at the clamp's rear edge
	)
)

// SaddleComparison is one coordinate of BRP, measured against its prediction.
type SaddleComparison struct {
	Name      string  `json:"name"`
	Measured  float64 `json:"measured"`
	Predicted float64 `json:"predicted"`
	// Diff is measured minus predicted.
	Diff float64 `json:"diff"`
	// SurveySigma is the measured value's 1σ, PartsSigma the prediction's
	// from the part models and installed settings, and CombinedSigma both.
	SurveySigma   float64 `json:"survey_sigma"`
	PartsSigma    float64 `json:"parts_sigma"`
	CombinedSigma float64 `json:"combined_sigma"`
	ZScore        float64 `json:"z_score"`
	Within2Sig    bool    `json:"within_2sigma"`
}

// SaddlePrediction is the catalog's static placement of the installed rear
// cockpit compared with the survey. Comparisons from BB include the catalog
// frame chart's error; those from the seat tube top leave it out, testing the
// post and saddle models alone.
type SaddlePrediction struct {
	SeatpostID         string             `json:"seatpost_id"`
	InsertionMm        float64            `json:"insertion_mm"`
	RailOffsetMm       float64            `json:"rail_offset_mm"`
	StaticRailPitchDeg pose.Deg           `json:"static_rail_pitch_deg"`
	Comparisons        []SaddleComparison `json:"comparisons"`
}

// saddleInputs are the installed settings one prediction is placed with.
type saddleInputs struct {
	insertionMm, railOffsetMm float64
	staticRailPitchDeg        pose.Deg
}

// placedSaddle is one static prediction: BRP and the seat tube top in
// StaticWorld, and the unit rearward direction perpendicular to the shaft.
type placedSaddle struct {
	brp, seatTubeTop pose.Point
	postRearward     pose.Vector
}

// placeInstalledSaddle clamps post and saddle into fs at in and places them
// statically. The rail pitch is a static reading, and the rails turn with the
// frame between load states, so it is carried into DynamicWorld, where the
// rail clamp is set. The cockpit takes the saddle-top pitch, which is the rail
// pitch less the saddle's level rail pitch.
func placeInstalledSaddle(fs *assembly.Frameset, transfer assembly.StaticTransfer, post parts.Seatpost, saddle parts.Saddle, in saddleInputs) (placedSaddle, error) {
	staticRails := pose.Along(bounds.WorldHeading(bounds.StaticWorld, in.staticRailPitchDeg), 1)
	dynamicHeading, ok := transfer.FrameVector(staticRails).Heading()
	if !ok {
		return placedSaddle{}, fmt.Errorf("rail direction has no heading")
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, dynamicHeading.Deg()-saddle.LevelRailPitchDeg())
	if err != nil {
		return placedSaddle{}, err
	}
	seated, err := rear.Clamp(in.insertionMm, in.railOffsetMm)
	if err != nil {
		return placedSaddle{}, err
	}
	static := fs.Place(bounds.Static)
	postPlaced := seated.Seatpost().PlaceInWorld(static.FrameToWorld)
	saddlePlaced := seated.RailHead().Place(postPlaced.CradleInWorld)
	// Rearward perpendicular to the shaft is the shaft direction turned 90°
	// counterclockwise, as SeatpostLocal's +Y is to its +X.
	rearward := pose.Along(postPlaced.CradleInWorld.HeadingInDst().Turn(90), 1)
	return placedSaddle{
		brp:          saddlePlaced.BRP.Origin(),
		seatTubeTop:  static.SeatTubeTop.Origin(),
		postRearward: rearward,
	}, nil
}

// predictInstalledSaddle places the installed rear cockpit on fs and compares
// static BRP with the survey, from BB and from the seat tube top.
func predictInstalledSaddle(rep *survey.Report, fs *assembly.Frameset, transfer assembly.StaticTransfer, post catalog.Seatpost) (*SaddlePrediction, error) {
	saddle := catalog.DefaultSaddle().Part
	nominal := saddleInputs{installedPostInsertionMm, installedSaddleRailOffsetMm, installedStaticRailPitchDeg}
	base, err := placeInstalledSaddle(fs, transfer, post.Part, saddle, nominal)
	if err != nil {
		return nil, fmt.Errorf("installed saddle: %w", err)
	}

	// Each input's effect on BRP is half the change between placements at
	// ±1σ, except the setback, which moves BRP directly along the post's
	// rearward perpendicular. The rail offset sits at its forward limit, so
	// its effect is read one-sided from the rearward step.
	var varX, varY float64
	addEffect := func(v pose.Vector) {
		varX += v.X() * v.X()
		varY += v.Y() * v.Y()
	}
	central := func(plus, minus saddleInputs) error {
		hi, err := placeInstalledSaddle(fs, transfer, post.Part, saddle, plus)
		if err != nil {
			return err
		}
		lo, err := placeInstalledSaddle(fs, transfer, post.Part, saddle, minus)
		if err != nil {
			return err
		}
		addEffect(hi.brp.Sub(lo.brp).Scale(0.5))
		return nil
	}
	shaft := nominal
	shaft.insertionMm += alongShaftSigmaMm
	shaftMinus := nominal
	shaftMinus.insertionMm -= alongShaftSigmaMm
	if err := central(shaft, shaftMinus); err != nil {
		return nil, err
	}
	pitch := nominal
	pitch.staticRailPitchDeg += installedStaticRailPitchSigma
	pitchMinus := nominal
	pitchMinus.staticRailPitchDeg -= installedStaticRailPitchSigma
	if err := central(pitch, pitchMinus); err != nil {
		return nil, err
	}
	rail := nominal
	rail.railOffsetMm -= railPositionSigmaMm
	railPlaced, err := placeInstalledSaddle(fs, transfer, post.Part, saddle, rail)
	if err != nil {
		return nil, err
	}
	addEffect(railPlaced.brp.Sub(base.brp))
	addEffect(base.postRearward.Scale(postSetbackSigmaMm))
	partsSigX, partsSigY := math.Sqrt(varX), math.Sqrt(varY)

	compare := func(name string, measured, surveyVar, predicted, partsSigma float64) SaddleComparison {
		surveySigma := math.Sqrt(math.Max(0, surveyVar))
		combined := math.Hypot(surveySigma, partsSigma)
		diff := measured - predicted
		z := diff / combined
		return SaddleComparison{
			Name:          name,
			Measured:      roundTo(measured, 2),
			Predicted:     roundTo(predicted, 2),
			Diff:          roundTo(diff, 2),
			SurveySigma:   roundTo(surveySigma, 2),
			PartsSigma:    roundTo(partsSigma, 2),
			CombinedSigma: roundTo(combined, 2),
			ZScore:        roundTo(z, 2),
			Within2Sig:    math.Abs(z) <= 2,
		}
	}
	// The difference of two surveyed points has the variance of each less
	// twice their covariance.
	diffVar := func(a, b string) float64 {
		va, _ := rep.OutputCovariance(a, a)
		vb, _ := rep.OutputCovariance(b, b)
		cab, _ := rep.OutputCovariance(a, b)
		return va + vb - 2*cab
	}
	selfVar := func(a string) float64 {
		v, _ := rep.OutputCovariance(a, a)
		return v
	}
	out := func(key string) float64 { return rep.Outputs[key].Value }
	fromTop := base.brp.Sub(base.seatTubeTop)

	return &SaddlePrediction{
		SeatpostID:         post.ID,
		InsertionMm:        roundTo(nominal.insertionMm, 2),
		RailOffsetMm:       nominal.railOffsetMm,
		StaticRailPitchDeg: nominal.staticRailPitchDeg,
		Comparisons: []SaddleComparison{
			compare("brp_static.x", out("brp_static.x"), selfVar("brp_static.x"), base.brp.X(), partsSigX),
			compare("brp_static.y", out("brp_static.y"), selfVar("brp_static.y"), base.brp.Y(), partsSigY),
			compare("brp_from_st_top.x", out("brp_static.x")-out("st_top_static.x"), diffVar("brp_static.x", "st_top_static.x"), fromTop.X(), partsSigX),
			compare("brp_from_st_top.y", out("brp_static.y")-out("st_top_static.y"), diffVar("brp_static.y", "st_top_static.y"), fromTop.Y(), partsSigY),
		},
	}, nil
}

// formatText renders the saddle prediction beneath the frame comparisons, or
// nothing when there is none.
func (sp *SaddlePrediction) formatText(b *strings.Builder) {
	if sp == nil {
		return
	}
	fmt.Fprintf(b, "\nInstalled Saddle Prediction: %s, insertion %.1f mm, rail offset %+.1f mm, static rail pitch %.1f°\n",
		sp.SeatpostID, sp.InsertionMm, sp.RailOffsetMm, sp.StaticRailPitchDeg)
	b.WriteString("  gap = measured − predicted. parts σ comes from the post and saddle models and the installed settings.\n")
	b.WriteString("  from st_top compares BRP relative to the solved seat tube top, leaving out the frame chart.\n")
	for _, c := range sp.Comparisons {
		verdict := "OK"
		if !c.Within2Sig {
			verdict = "CHECK: beyond 2σ"
		}
		fmt.Fprintf(b, "  - %-22s: meas=%7.2f | model=%7.2f | gap=%+6.2f mm | survey σ %.2f, parts σ %.2f | z=%+5.2f [%s]\n",
			c.Name, c.Measured, c.Predicted, c.Diff, c.SurveySigma, c.PartsSigma, c.ZScore, verdict)
	}
}
