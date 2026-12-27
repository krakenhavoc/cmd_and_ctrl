package cards

import "strings"

// Nearest returns the name of the card spelt most like name, for the "did
// you mean" of a refused deck list, and false when nothing is close: a
// slip in one letter of a short name, and up to three in a long one. Two
// swapped letters are one slip. Equal matches go to the first name in the
// alphabet, so the answer never changes between two calls.
//
// It reads every name in the index, a few milliseconds a call, so a caller
// with a whole list of unknown names asks about the first few only.
func (i *Index) Nearest(name string) (string, bool) {
	key := []rune(foldAccents(normalizeName(name)))
	limit := min(len(key)/4, 3)
	if limit == 0 {
		return "", false
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	best, bestDist := "", limit+1
	var rows [3][]int
	for cand, c := range i.byName {
		if n := len(cand); n < len(key)-limit || n > 4*(len(key)+limit) || !isPlayablePrint(c) {
			continue
		}
		d := slips(key, []rune(foldAccents(cand)), min(bestDist, limit), &rows)
		// The key of one face names that face, which is what a list calls it.
		shown := c.Name
		if normalizeName(shown) != cand {
			for _, face := range strings.Split(shown, " // ") {
				if normalizeName(face) == cand {
					shown = face
				}
			}
		}
		if d < bestDist || (d == bestDist && d <= limit && shown < best) {
			best, bestDist = shown, d
		}
	}
	return best, bestDist <= limit
}

// slips is the number of letters added, dropped, changed or swapped with
// their neighbour between a and b, or limit+1 when there are more.
func slips(a, b []rune, limit int, rows *[3][]int) int {
	if len(a)-len(b) > limit || len(b)-len(a) > limit {
		return limit + 1
	}
	for r := range rows {
		if cap(rows[r]) < len(b)+1 {
			rows[r] = make([]int, len(b)+1)
		}
		rows[r] = rows[r][:len(b)+1]
	}
	before, prev, cur := rows[0], rows[1], rows[2]
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		low := i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d := min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d = min(d, before[j-2]+1)
			}
			cur[j] = d
			low = min(low, d)
		}
		if low > limit {
			return limit + 1
		}
		before, prev, cur = prev, cur, before
	}
	return min(prev[len(b)], limit+1)
}
