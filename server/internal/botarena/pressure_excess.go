package botarena

import (
	"fmt"
	"math"
	"strings"
)

// pressure_excess.go is the pile-on number #7943 and the strength runs
// quote, computed by `boteval pressure` instead of by hand, beside the
// number it would be if every seat spread its harm evenly.
//
// The excess is strength24's formula: over the rounds that start with
// all four seats alive, the watched seat's life lost minus the mean of
// the other three's, with a 95% normal interval. A seat's loss is its
// life at the round's first turn minus its life at the next round's
// first turn (its final life after the last round), the later life
// clamped at 0 and the loss at 0.
//
// That number is not 0 when the table is fair. A watched seat that deals
// no harm (`random`) is hit by three seats while each other seat is hit
// by two and the watched one, so even a table where every seat splits
// its harm evenly over its opponents reads about 1.5× at the watched
// seat. The even split rebuilds each round from the harm records
// (Damage plus LifeLoss, by source and victim): every source's harm that
// round is divided evenly across its three opponents, each seat's total
// is capped at its life at the round's start, and the excess is taken
// again. Targeting is the round's harm excess minus that even excess:
// the part of the pile-on that comes from whom the seats chose to hit,
// with its own paired interval.
//
// The rounds are also split by whether a seat falls in them (its harm
// that round reaches its life at the round's start, or its next life is
// 0 or less): #7943's measurements found most of the excess in the
// rounds where the watched seat dies, which the owner's rule keeps
// (a kill is never discounted).

// PressureExcess is the excess over one set of rounds.
type PressureExcess struct {
	Label  string `json:"label"`
	Rounds int    `json:"rounds"`
	// LostWatched / LostOther are life lost a round, at the watched
	// seat and at an average other seat; Excess their difference, with
	// ExcessHalf its 95% half-width.
	LostWatched float64 `json:"lost_watched"`
	LostOther   float64 `json:"lost_other"`
	Excess      float64 `json:"excess"`
	ExcessHalf  float64 `json:"excess_half"`
	// Harm is the same excess read off the harm records, Even the excess
	// with every source's harm split evenly, and Targeting their paired
	// difference (Harm − Even), with TargetingHalf its 95% half-width.
	Harm          float64 `json:"harm"`
	Even          float64 `json:"even"`
	Targeting     float64 `json:"targeting"`
	TargetingHalf float64 `json:"targeting_half"`
}

// excessRound is one four-alive round's numbers.
type excessRound struct {
	lostW, lostO, harm, even float64
	falls                    bool
}

// excessRounds reads a game's four-alive rounds. wpos is the watched
// seat's position, final each position's final life.
func excessRounds(turns []PressureTurn, wpos int, final []int) []excessRound {
	const n = 4
	type round struct {
		start []int
		harm  [][]int
	}
	var order []int
	rounds := map[int]*round{}
	for ti := range turns {
		t := &turns[ti]
		if len(t.Damage) != n || len(t.LifeLoss) != n {
			continue
		}
		r := rounds[t.Round]
		if r == nil {
			if len(t.Life) != n {
				continue
			}
			r = &round{start: t.Life, harm: square(n)}
			rounds[t.Round] = r
			order = append(order, t.Round)
		}
		for s := 0; s < n; s++ {
			for d := 0; d < n; d++ {
				if s != d {
					r.harm[s][d] += t.Damage[s][d] + t.LifeLoss[s][d]
				}
			}
		}
	}
	excess := func(loss []float64) float64 {
		var o float64
		for p := 0; p < n; p++ {
			if p != wpos {
				o += loss[p]
			}
		}
		return loss[wpos] - o/(n-1)
	}
	var out []excessRound
	for i, rd := range order {
		r := rounds[rd]
		alive := true
		for _, l := range r.start {
			if l <= 0 {
				alive = false
			}
		}
		if !alive {
			continue
		}
		next := final
		if i+1 < len(order) {
			next = rounds[order[i+1]].start
		}
		if len(next) != n {
			continue
		}
		var er excessRound
		lost, harm, even := make([]float64, n), make([]float64, n), make([]float64, n)
		for p := 0; p < n; p++ {
			lost[p] = float64(max(r.start[p]-max(next[p], 0), 0))
			if next[p] <= 0 {
				er.falls = true
			}
			var total int
			for d := 0; d < n; d++ {
				harm[d] += float64(r.harm[p][d])
				total += r.harm[p][d]
			}
			for d := 0; d < n; d++ {
				if d != p {
					even[d] += float64(total) / (n - 1)
				}
			}
		}
		for p := 0; p < n; p++ {
			if harm[p] >= float64(r.start[p]) {
				er.falls = true
			}
			harm[p] = min(harm[p], float64(r.start[p]))
			even[p] = min(even[p], float64(r.start[p]))
		}
		er.lostW = lost[wpos]
		er.lostO = (lost[0] + lost[1] + lost[2] + lost[3] - lost[wpos]) / (n - 1)
		er.harm, er.even = excess(harm), excess(even)
		out = append(out, er)
	}
	return out
}

// summarizeExcess folds the rounds into the all / no-fall / fall rows.
func summarizeExcess(rs []excessRound) []PressureExcess {
	pick := []struct {
		label string
		keep  func(excessRound) bool
	}{
		{"every four-alive round", func(excessRound) bool { return true }},
		{"no seat falls", func(r excessRound) bool { return !r.falls }},
		{"a seat falls", func(r excessRound) bool { return r.falls }},
	}
	out := make([]PressureExcess, 0, len(pick))
	for _, p := range pick {
		e := PressureExcess{Label: p.label}
		var ex, tg []float64
		for _, r := range rs {
			if !p.keep(r) {
				continue
			}
			e.Rounds++
			e.LostWatched += r.lostW
			e.LostOther += r.lostO
			e.Harm += r.harm
			e.Even += r.even
			ex = append(ex, r.lostW-r.lostO)
			tg = append(tg, r.harm-r.even)
		}
		if e.Rounds > 0 {
			f := float64(e.Rounds)
			e.LostWatched /= f
			e.LostOther /= f
			e.Harm /= f
			e.Even /= f
		}
		e.Excess, e.ExcessHalf = meanHalf95(ex)
		e.Targeting, e.TargetingHalf = meanHalf95(tg)
		out = append(out, e)
	}
	return out
}

// meanHalf95 is the mean and the half-width of its 95% normal interval.
func meanHalf95(xs []float64) (float64, float64) {
	n := float64(len(xs))
	if n == 0 {
		return 0, 0
	}
	var m float64
	for _, x := range xs {
		m += x
	}
	m /= n
	if n < 2 {
		return m, 0
	}
	var v float64
	for _, x := range xs {
		v += (x - m) * (x - m)
	}
	return m, 1.96 * math.Sqrt(v/(n-1)/n)
}

// finalLife is each position's life when the game ended.
func finalLife(g GameResult, n int) []int {
	out := make([]int, n)
	for _, s := range g.Seats {
		if s.Position >= 0 && s.Position < n {
			out[s.Position] = s.Life
		}
	}
	return out
}

// writeExcess prints the excess table.
func writeExcess(w *strings.Builder, rows []PressureExcess) {
	if len(rows) == 0 || rows[0].Rounds == 0 {
		return
	}
	fmt.Fprintln(w, "Excess on the watched seat (#7943; strength24's formula, rounds that start with all four alive). `even` is the excess if every seat had split each round's harm evenly across its three opponents; `targeting` is harm − even, the part due to whom the seats chose to hit (95% intervals):")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| rounds | count | life lost watched / other | excess | harm excess | even | targeting |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|")
	for _, e := range rows {
		ratio := ""
		if e.LostOther > 0 {
			ratio = fmt.Sprintf(" (%.2f×)", e.LostWatched/e.LostOther)
		}
		fmt.Fprintf(w, "| %s | %d | %.2f / %.2f%s | %+.2f ± %.2f | %+.2f | %+.2f | %+.2f ± %.2f |\n",
			e.Label, e.Rounds, e.LostWatched, e.LostOther, ratio, e.Excess, e.ExcessHalf, e.Harm, e.Even, e.Targeting, e.TargetingHalf)
	}
	fmt.Fprintln(w)
}
