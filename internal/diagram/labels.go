// Collision-avoiding SVG label placement and display number formatting for
// bike diagrams.

package diagram

import (
	"math"
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/pose"
)

const (
	// Label layout constants in nominal screen pixels (at nominalDiagramWidthPx).
	labelCharWidthPx     = 7.9
	labelPadXPx          = 4.0
	labelBoxHeightPx     = 19.0
	labelBoxGapPx        = 3.0
	labelViewMarginPx    = 6.0
	labelPointKeepOutPx  = 7.0
	labelLeaderMinDistPx = 18.0
	labelBaselineDy      = "0.35em"
)

var _, screenMint = pose.NewCoordinateSystem("diagram:screen")

func cleanZero(v, halfStep float64) float64 {
	if math.Abs(v) < halfStep || (halfStep == 0.5 && v == -0.5) {
		return 0
	}
	return v
}

// formatTrimmedFloat formats v with at most two decimals and no trailing zeros.
func formatTrimmedFloat(v float64) string {
	s := strings.TrimSuffix(strings.TrimRight(strconv.FormatFloat(v, 'f', 2, 64), "0"), ".")
	if s == "" || s == "-0" || s == "-" {
		return "0"
	}
	return s
}

// formatSVGSize prints a drawing size with at most two decimals and no
// trailing zeros, so unscaled sizes print exactly like their literals ("18",
// "1.5").
func formatSVGSize(v float64) string {
	return formatTrimmedFloat(v)
}

type screenBox struct {
	minX, minY, maxX, maxY float64
}

func (b screenBox) intersects(other screenBox, gap float64) bool {
	return b.minX < other.maxX+gap && b.maxX+gap > other.minX &&
		b.minY < other.maxY+gap && b.maxY+gap > other.minY
}

func (b screenBox) inside(bounds screenBox) bool {
	return b.minX >= bounds.minX && b.maxX <= bounds.maxX &&
		b.minY >= bounds.minY && b.maxY <= bounds.maxY
}

func (b screenBox) nearestPoint(px, py float64) (float64, float64) {
	return min(max(px, b.minX), b.maxX), min(max(py, b.minY), b.maxY)
}

func (b screenBox) clampInside(bounds screenBox) screenBox {
	w := b.maxX - b.minX
	h := b.maxY - b.minY
	minX := min(max(b.minX, bounds.minX), max(bounds.minX, bounds.maxX-w))
	minY := min(max(b.minY, bounds.minY), max(bounds.minY, bounds.maxY-h))
	return screenBox{minX: minX, minY: minY, maxX: minX + w, maxY: minY + h}
}

func boxIntersectsSegment(b screenBox, x1, y1, x2, y2 float64) bool {
	dx, dy := x2-x1, y2-y1
	t0, t1 := 0.0, 1.0
	clip := func(p, q float64) bool {
		if p == 0 {
			return q >= 0
		}
		r := q / p
		if p < 0 {
			if r > t1 {
				return false
			}
			if r > t0 {
				t0 = r
			}
		} else {
			if r < t0 {
				return false
			}
			if r < t1 {
				t1 = r
			}
		}
		return true
	}
	return clip(-dx, x1-b.minX) &&
		clip(dx, b.maxX-x1) &&
		clip(-dy, y1-b.minY) &&
		clip(dy, b.maxY-y1)
}

func labelBoxWidthPx(text string) float64 {
	return float64(len(text))*labelCharWidthPx + 2*labelPadXPx
}

func boxForLabelAnchor(ax, ay, boxW, boxH float64, anchor string) screenBox {
	halfH := boxH / 2.0
	switch anchor {
	case "end":
		return screenBox{minX: ax - boxW, minY: ay - halfH, maxX: ax, maxY: ay + halfH}
	case "middle":
		return screenBox{minX: ax - boxW/2.0, minY: ay - halfH, maxX: ax + boxW/2.0, maxY: ay + halfH}
	default:
		return screenBox{minX: ax, minY: ay - halfH, maxX: ax + boxW, maxY: ay + halfH}
	}
}

func anchorForBox(b screenBox, anchor string) (float64, float64) {
	cy := (b.minY + b.maxY) / 2.0
	switch anchor {
	case "end":
		return b.maxX, cy
	case "middle":
		return (b.minX + b.maxX) / 2.0, cy
	default:
		return b.minX, cy
	}
}

func pointInViewBox(pt svgPoint, vb svgViewBox) bool {
	return pt.X >= vb.X && pt.X <= vb.X+vb.W && pt.Y >= vb.Y && pt.Y <= vb.Y+vb.H
}

type labelPlaceItem struct {
	text      string
	svgX      float64
	svgY      float64
	prefDx    float64
	prefDy    float64
	prefAnc   string
	priority  int
	isTarget  bool
	targetIdx int
	lmIdx     int
}

type labelCandidate struct {
	box       screenBox
	anchor    string
	preferred bool
}

var labelRadialDirs = []struct {
	ux, uy float64
	anchor string
}{
	{1.0, 0.0, "start"},
	{-1.0, 0.0, "end"},
	{0.0, -1.0, "middle"},
	{0.0, 1.0, "middle"},
	{0.866, -0.5, "start"},
	{-0.866, -0.5, "end"},
	{0.866, 0.5, "start"},
	{-0.866, 0.5, "end"},
	{0.5, -0.866, "start"},
	{-0.5, -0.866, "end"},
	{0.5, 0.866, "start"},
	{-0.5, 0.866, "end"},
}

func placeDiagramLabels(
	viewBox svgViewBox,
	unitsPerPx float64,
	scale float64,
	segments []svgSegment,
	landmarks []svgLandmark,
	targets []svgFitTarget,
	items []labelPlaceItem,
) {
	toPx := func(sx, sy float64) (float64, float64) {
		return (sx - viewBox.X) / unitsPerPx, (sy - viewBox.Y) / unitsPerPx
	}
	toSVGCoords := func(px, py float64) (float64, float64) {
		return viewBox.X + px*unitsPerPx, viewBox.Y + py*unitsPerPx
	}

	viewW := viewBox.W / unitsPerPx
	viewH := viewBox.H / unitsPerPx
	safeBounds := screenBox{
		minX: labelViewMarginPx,
		minY: labelViewMarginPx,
		maxX: max(labelViewMarginPx, viewW-labelViewMarginPx),
		maxY: max(labelViewMarginPx, viewH-labelViewMarginPx),
	}

	// Collect obstacle boxes for visible dots, target crosshairs, and world-axis labels.
	var pointBoxes []screenBox
	for _, lm := range landmarks {
		pt := svgPoint{X: lm.X, Y: lm.Y}
		if !pointInViewBox(pt, viewBox) {
			continue
		}
		px, py := toPx(lm.X, lm.Y)
		pointBoxes = append(pointBoxes, screenBox{
			minX: px - labelPointKeepOutPx, minY: py - labelPointKeepOutPx,
			maxX: px + labelPointKeepOutPx, maxY: py + labelPointKeepOutPx,
		})
	}
	for _, tgt := range targets {
		pt := svgPoint{X: tgt.X, Y: tgt.Y}
		if !pointInViewBox(pt, viewBox) {
			continue
		}
		px, py := toPx(tgt.X, tgt.Y)
		pointBoxes = append(pointBoxes, screenBox{
			minX: px - labelPointKeepOutPx, minY: py - labelPointKeepOutPx,
			maxX: px + labelPointKeepOutPx, maxY: py + labelPointKeepOutPx,
		})
	}

	var placedBoxes []screenBox
	// Keep labels clear of "+X" and "+Y" world-axis labels when BB is in view.
	if pointInViewBox(svgPoint{X: 0, Y: 0}, viewBox) {
		xLabelX, xLabelY := toPx(114*scale, 4*scale)
		placedBoxes = append(placedBoxes, boxForLabelAnchor(xLabelX, xLabelY-4, labelBoxWidthPx("+X"), 16, "start"))
		yLabelX, yLabelY := toPx(6*scale, -106*scale)
		placedBoxes = append(placedBoxes, boxForLabelAnchor(yLabelX, yLabelY-4, labelBoxWidthPx("+Y"), 16, "start"))
	}

	type segPx struct{ x1, y1, x2, y2 float64 }
	var segsPx []segPx
	for _, s := range segments {
		x1, y1 := toPx(s.X1, s.Y1)
		x2, y2 := toPx(s.X2, s.Y2)
		segsPx = append(segsPx, segPx{x1, y1, x2, y2})
	}
	for _, tgt := range targets {
		if !tgt.ShowMiss {
			continue
		}
		x1, y1 := toPx(tgt.PlacedX, tgt.PlacedY)
		x2, y2 := toPx(tgt.X, tgt.Y)
		segsPx = append(segsPx, segPx{x1, y1, x2, y2})
	}

	// Deterministic priority order: lower priority number first, tie-broken by text.
	order := make([]int, len(items))
	for i := range items {
		order[i] = i
	}
	for i := 1; i < len(order); i++ {
		for j := i; j > 0; j-- {
			a, b := items[order[j-1]], items[order[j]]
			if b.priority < a.priority || (b.priority == a.priority && b.text < a.text) {
				order[j-1], order[j] = order[j], order[j-1]
			} else {
				break
			}
		}
	}

	radii := []float64{16, 28, 42, 58, 76, 98, 124, 156, 194}

	for _, idx := range order {
		item := items[idx]
		px, py := toPx(item.svgX, item.svgY)
		boxW := labelBoxWidthPx(item.text)
		boxH := labelBoxHeightPx

		candidates := make([]labelCandidate, 0, 1+2*len(radii)*len(labelRadialDirs))
		prefBox := boxForLabelAnchor(px+item.prefDx, py+item.prefDy, boxW, boxH, item.prefAnc)
		candidates = append(candidates, labelCandidate{box: prefBox, anchor: item.prefAnc, preferred: true})
		clampedPref := prefBox.clampInside(safeBounds)
		if clampedPref != prefBox {
			candidates = append(candidates, labelCandidate{box: clampedPref, anchor: item.prefAnc, preferred: false})
		}

		for _, r := range radii {
			for _, d := range labelRadialDirs {
				// Adjust vertical radii slightly so N/S labels clear the dot + box half-height.
				offX := d.ux * r
				offY := d.uy * r
				if d.anchor == "middle" && r < 24 {
					offY = d.uy * (r + boxH/2.0 - 4.0)
				}
				b := boxForLabelAnchor(px+offX, py+offY, boxW, boxH, d.anchor)
				candidates = append(candidates, labelCandidate{box: b, anchor: d.anchor})
				cb := b.clampInside(safeBounds)
				if cb != b {
					candidates = append(candidates, labelCandidate{box: cb, anchor: d.anchor})
				}
			}
		}

		bestFound := false
		bestPenalty := math.Inf(1)
		var bestBox screenBox
		bestAnchor := item.prefAnc

		evaluate := func(cand labelCandidate, requireNoPointHit bool, gap float64) {
			if !cand.box.inside(safeBounds) {
				return
			}
			for _, pb := range placedBoxes {
				if cand.box.intersects(pb, gap) {
					return
				}
			}
			pointHits := 0
			for _, ptb := range pointBoxes {
				if cand.box.intersects(ptb, 0) {
					if requireNoPointHit {
						return
					}
					pointHits++
				}
			}
			nx, ny := cand.box.nearestPoint(px, py)
			dist := screenMint.Vector(nx-px, ny-py).Norm()
			penalty := dist + float64(pointHits)*200.0
			if cand.preferred {
				penalty -= 4.0
			}
			for _, s := range segsPx {
				if boxIntersectsSegment(cand.box, s.x1, s.y1, s.x2, s.y2) {
					penalty += 12.0
				}
			}
			if !bestFound || penalty < bestPenalty {
				bestFound = true
				bestPenalty = penalty
				bestBox = cand.box
				bestAnchor = cand.anchor
			}
		}

		for _, cand := range candidates {
			evaluate(cand, true, labelBoxGapPx)
		}
		if !bestFound {
			for _, cand := range candidates {
				evaluate(cand, false, labelBoxGapPx)
			}
		}
		if !bestFound {
			// Deterministic grid scan inside safeBounds guarantees zero pairwise overlap.
			for _, gap := range []float64{labelBoxGapPx, 1.0, 0.0} {
				for y := safeBounds.minY + boxH/2.0; y <= safeBounds.maxY-boxH/2.0; y += 16.0 {
					for x := safeBounds.minX; x <= safeBounds.maxX-boxW; x += 20.0 {
						b := screenBox{minX: x, minY: y - boxH/2.0, maxX: x + boxW, maxY: y + boxH/2.0}
						evaluate(labelCandidate{box: b, anchor: "start"}, false, gap)
					}
				}
				if bestFound {
					break
				}
			}
		}
		if !bestFound {
			bestBox = prefBox.clampInside(safeBounds)
			bestAnchor = item.prefAnc
		}

		placedBoxes = append(placedBoxes, bestBox)
		ax, ay := anchorForBox(bestBox, bestAnchor)
		svgLX, svgLY := toSVGCoords(ax, ay)
		nx, ny := bestBox.nearestPoint(px, py)
		dist := screenMint.Vector(nx-px, ny-py).Norm()
		hasLeader := dist > labelLeaderMinDistPx
		lx2, ly2 := toSVGCoords(nx, ny)

		if item.isTarget {
			t := &targets[item.targetIdx]
			t.LabelX = svgLX
			t.LabelY = svgLY
			t.Anchor = bestAnchor
			t.LabelDy = labelBaselineDy
			t.HasLeader = hasLeader
			t.LeaderX1 = t.X
			t.LeaderY1 = t.Y
			t.LeaderX2 = lx2
			t.LeaderY2 = ly2
		} else {
			lm := &landmarks[item.lmIdx]
			lm.LabelX = svgLX
			lm.LabelY = svgLY
			lm.Anchor = bestAnchor
			lm.LabelDy = labelBaselineDy
			lm.HasLeader = hasLeader
			lm.LeaderX1 = lm.X
			lm.LeaderY1 = lm.Y
			lm.LeaderX2 = lx2
			lm.LeaderY2 = ly2
		}
	}
}
