// Near matches for a misspelled name, so an error can offer the likely one.

package condition

import "strings"

// nearest returns the candidate that name most likely means, or "" when none is
// close or two are equally close, because a wrong suggestion is worse than none.
// Case is ignored.
//
// A candidate is close when at most a third of the longer name differs, so one
// short name doesn't suggest another. That misses a short name without its unit,
// such as "trail" for "trail_mm", so failing that, name may be the first words of
// a single candidate.
func nearest(name string, candidates []string) string {
	best, bestDistance, tied := "", 0, false
	extended, extensions := "", 0
	for _, candidate := range candidates {
		distance := editDistance(strings.ToLower(name), strings.ToLower(candidate))
		if 3*distance <= max(len(name), len(candidate)) {
			switch {
			case best == "" || distance < bestDistance:
				best, bestDistance, tied = candidate, distance, false
			case distance == bestDistance:
				tied = true
			}
		}
		if startsWithWords(candidate, name) {
			extended = candidate
			extensions++
		}
	}
	switch {
	case best != "" && !tied:
		return best
	case extensions == 1:
		return extended
	default:
		return ""
	}
}

// startsWithWords reports whether text is words followed by more words, so that
// "stack" starts "stack_mm" but "sta" doesn't.
func startsWithWords(text, words string) bool {
	if words == "" || len(text) <= len(words) || !strings.EqualFold(text[:len(words)], words) {
		return false
	}
	return strings.IndexByte("_.- ", text[len(words)]) >= 0
}

// editDistance is how many bytes must be added, removed, replaced, or swapped
// with the next one to turn one text into the other.
func editDistance(from, to string) int {
	// distances[i][j] is the distance between from[:i] and to[:j].
	distances := make([][]int, len(from)+1)
	for i := range distances {
		distances[i] = make([]int, len(to)+1)
		for j := range distances[i] {
			if i == 0 || j == 0 {
				distances[i][j] = i + j
				continue
			}
			replaced := distances[i-1][j-1]
			if from[i-1] != to[j-1] {
				replaced++
			}
			distance := min(replaced, distances[i-1][j]+1, distances[i][j-1]+1)
			if i > 1 && j > 1 && from[i-1] == to[j-2] && from[i-2] == to[j-1] {
				distance = min(distance, distances[i-2][j-2]+1)
			}
			distances[i][j] = distance
		}
	}
	return distances[len(from)][len(to)]
}
