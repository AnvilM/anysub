package selector

import "strings"

// maxSuggestDistance is the largest edit distance at which a property is
// suggested.
const maxSuggestDistance = 2

// unknownProperty is the error for a name that is no property. It suggests the
// closest one; of equally close ones the first in the registry.
func unknownProperty(name token) error {
	best, distance := "", maxSuggestDistance+1
	for _, p := range properties {
		if d := editDistance(strings.ToLower(name.text), p.name); d < distance {
			best, distance = p.name, d
		}
	}
	if best == "" {
		return errorAt(name.pos, "unknown property %q", name.text)
	}
	return errorAt(name.pos, "unknown property %q, did you mean %q?", name.text, best)
}

// editDistance is the Levenshtein distance of two ASCII strings.
func editDistance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		diagonal := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			diagonal, row[j] = row[j], min(row[j]+1, row[j-1]+1, diagonal+cost)
		}
	}
	return row[len(b)]
}
