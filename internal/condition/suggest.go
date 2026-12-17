// Near matches for a misspelled name, so an error can offer the likely one.

package condition

import "strings"

// nearest returns the candidate closest to name, or "" when none is close. Case
// is ignored, so a name that differs only in case is always close. Otherwise at
// most a third of the longer name may differ: enough for a missing ending such
// as a unit, but not for one short name to suggest another.
func nearest(name string, candidates []string) string {
	best, bestDistance := "", 0
	for _, candidate := range candidates {
		distance := editDistance(strings.ToLower(name), strings.ToLower(candidate))
		if 3*distance <= max(len(name), len(candidate)) && (best == "" || distance < bestDistance) {
			best, bestDistance = candidate, distance
		}
	}
	return best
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
