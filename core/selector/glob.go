package selector

// matchGlob reports whether the whole of s matches pattern, where "*" stands
// for any sequence of characters and "?" for one character.
func matchGlob(pattern, s string) bool {
	p, t := []rune(pattern), []rune(s)
	pi, ti := 0, 0
	star, resume := -1, 0 // the last "*" and where its sequence ends in t
	for ti < len(t) {
		switch {
		case pi < len(p) && p[pi] == '*':
			star, resume = pi, ti
			pi++
		case pi < len(p) && (p[pi] == '?' || p[pi] == t[ti]):
			pi++
			ti++
		case star >= 0:
			resume++
			pi, ti = star+1, resume
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}
