package botarena

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// pressure_choice.go measures the pile-on by the attacks chosen against
// the attacks available (#7943, pile4), instead of by life lost.
//
// The life-lost excess (pressure_excess.go) reads high at the seat with
// the fewest blockers for reasons that aren't targeting: a seat that
// deals no harm is hit by three seats while each other is hit by two,
// and the seat with the fewest blockers is often the one already
// losing, which a kill then finishes. Both inflate it at an even table.
//
// Here each declared attacker is one choice. Its options are the seats
// its legal attack moves could aim at, each with the board it showed
// then: its untapped creatures (the blockers the attack must pass) and
// its life. The watched seat's share of the attackers that could have
// gone at it is set beside two baselines:
//
//   - even: each attacker split evenly over its options (1/k each);
//   - matched: each option weighted by how often the attackers at that
//     table chose a seat *other than the watched one* that showed the
//     same board (untapped creatures 0, 1, 2 or 3+; life 1–15, 16–30
//     or 31+). The watched seat is then expected to draw what any seat
//     on its board draws.
//
// The matched excess (picks at the watched seat minus matched expected,
// per 100 attackers that could reach it) is the part of the pile-on due
// to whom the bots chose to hit, with the open-seat and low-life pull a
// seat on that board would get anyway taken out. It reads about 0 when
// the watched seat is treated as any seat on its board.

// AttackChoice is one declared attacker: who sent it (From), where it
// went (To), the seats its attack moves offered (Opts), and the board
// each position showed at the choice.
type AttackChoice struct {
	From  int   `json:"from"`
	To    int   `json:"to"`
	Opts  []int `json:"opts"`
	Power int   `json:"power,omitempty"`
	// Reason is the head of the attack decision's reason
	// (attackReason): which plan or price sent it.
	Reason string `json:"reason,omitempty"`
	// Untapped is each position's untapped creatures; Life its life.
	Untapped []int `json:"untapped"`
	Life     []int `json:"life"`
}

// noteChoice records the attack choice the dispatched move m made.
func (pw *pressureWatch) noteChoice(ev aiseat.DecisionEvent, m legal.Move) {
	v := &ev.Input.View
	var ap struct {
		Attacker string `json:"attacker"`
		Target   string `json:"target"`
	}
	if json.Unmarshal(m.Params, &ap) != nil || ap.Attacker == "" {
		return
	}
	from, ok := pw.pos[ev.Seat.String()]
	if !ok {
		return
	}
	c := AttackChoice{From: from, To: -1, Reason: attackReason(ev.Reason), Untapped: make([]int, pw.n), Life: make([]int, pw.n)}
	seatOfTarget := map[string]int{}
	for i := range v.Battlefield.Cards {
		cv := &v.Battlefield.Cards[i]
		p, ok := pw.pos[cv.Controller]
		if !ok {
			continue
		}
		if q, ok := pw.pos[cv.ProtectorPlayer]; ok {
			seatOfTarget[cv.InstanceID] = q
		} else {
			seatOfTarget[cv.InstanceID] = p
		}
		if cv.InstanceID == ap.Attacker {
			c.Power = cv.Power
		}
		if !cv.Tapped && strings.Contains(cv.TypeLine, "Creature") {
			c.Untapped[p]++
		}
	}
	for i := range v.Seats {
		if p, ok := pw.pos[v.Seats[i].ID]; ok {
			c.Life[p] = v.Seats[i].Life
		}
	}
	target := func(id string) (int, bool) {
		if p, ok := pw.pos[id]; ok {
			return p, true
		}
		p, ok := seatOfTarget[id]
		return p, ok
	}
	c.To, ok = target(ap.Target)
	if !ok || c.To == from {
		return
	}
	seen := map[int]bool{}
	for _, o := range ev.Input.Moves {
		if o.Kind != legal.KindAttack {
			continue
		}
		var op struct {
			Attacker string `json:"attacker"`
			Target   string `json:"target"`
		}
		if json.Unmarshal(o.Params, &op) != nil || op.Attacker != ap.Attacker {
			continue
		}
		if p, ok := target(op.Target); ok && p != from && !seen[p] {
			seen[p] = true
			c.Opts = append(c.Opts, p)
		}
	}
	if !seen[c.To] {
		c.Opts = append(c.Opts, c.To)
	}
	pw.choices = append(pw.choices, c)
}

// choiceCell is the board an option showed: untapped creatures capped
// at 3, and a life band.
func choiceCell(untapped, life int) int {
	band := 2
	switch {
	case life <= 15:
		band = 0
	case life <= 30:
		band = 1
	}
	return min(untapped, 3)*3 + band
}

// PressureChoice is the attack-choice measure over a run.
type PressureChoice struct {
	// Attackers is the attackers, sent by a seat other than the watched
	// one, that could have gone at the watched seat; Picked those that
	// did; Even and Matched the picks each baseline expects there.
	Attackers int     `json:"attackers"`
	Picked    int     `json:"picked"`
	Even      float64 `json:"even"`
	Matched   float64 `json:"matched"`
	// ExcessEven / ExcessMatched are (Picked − baseline) per 100 of
	// Attackers, with 95% half-widths over games.
	ExcessEven        float64 `json:"excess_even"`
	ExcessEvenHalf    float64 `json:"excess_even_half"`
	ExcessMatched     float64 `json:"excess_matched"`
	ExcessMatchedHalf float64 `json:"excess_matched_half"`
	// Power* are the same, weighted by the attacker's power.
	Power             int     `json:"power"`
	PowerPicked       int     `json:"power_picked"`
	PowerMatched      float64 `json:"power_matched"`
	PowerExcess       float64 `json:"power_excess"`
	PowerExcessHalf   float64 `json:"power_excess_half"`
	OpenWatched       float64 `json:"open_watched"`
	OpenOther         float64 `json:"open_other"`
	CellsWithoutRates int     `json:"cells_without_rates,omitempty"`
	// ByReason splits the attackers by the reason that sent them.
	ByReason []ChoiceReason `json:"by_reason,omitempty"`
}

// ChoiceReason is one reason's attackers that could reach the watched
// seat, those that went there, and the matched baseline's expectation.
type ChoiceReason struct {
	Reason    string  `json:"reason"`
	Attackers int     `json:"attackers"`
	Picked    int     `json:"picked"`
	Matched   float64 `json:"matched"`
}

// choiceGame is one game's choices, with the watched position.
type choiceGame struct {
	wpos    int
	choices []AttackChoice
}

// summarizeChoices computes PressureChoice over the games.
func summarizeChoices(games []choiceGame) PressureChoice {
	const cells = 12
	var offers, picks [cells]float64
	var openW, openWn, openO, openOn float64
	for _, g := range games {
		for _, c := range g.choices {
			if c.From == g.wpos {
				continue
			}
			for _, o := range c.Opts {
				open := 0.0
				if c.Untapped[o] == 0 {
					open = 1
				}
				if o == g.wpos {
					openW += open
					openWn++
					continue
				}
				openO += open
				openOn++
				k := choiceCell(c.Untapped[o], c.Life[o])
				offers[k]++
				if c.To == o {
					picks[k]++
				}
			}
		}
	}
	var out PressureChoice
	rate := func(u, l int) float64 {
		k := choiceCell(u, l)
		if offers[k] > 0 {
			return picks[k] / offers[k]
		}
		out.CellsWithoutRates++
		return 1
	}
	var dEven, dMatch, dPow, nAtk, nPow []float64
	byReason := map[string]*ChoiceReason{}
	for _, g := range games {
		var de, dm, dp, na, np float64
		for _, c := range g.choices {
			if c.From == g.wpos || len(c.Opts) == 0 {
				continue
			}
			hasW := false
			var total, w float64
			for _, o := range c.Opts {
				r := rate(c.Untapped[o], c.Life[o])
				total += r
				if o == g.wpos {
					hasW, w = true, r
				}
			}
			if !hasW {
				continue
			}
			pm := 1 / float64(len(c.Opts))
			if total > 0 {
				pm = w / total
			}
			pe := 1 / float64(len(c.Opts))
			got := 0.0
			if c.To == g.wpos {
				got = 1
			}
			pow := float64(max(c.Power, 0))
			rk := choiceReasonKey(c.Reason)
			cr := byReason[rk]
			if cr == nil {
				cr = &ChoiceReason{Reason: rk}
				byReason[rk] = cr
			}
			cr.Attackers++
			cr.Picked += int(got)
			cr.Matched += pm
			out.Attackers++
			out.Picked += int(got)
			out.Even += pe
			out.Matched += pm
			out.Power += int(pow)
			out.PowerPicked += int(pow * got)
			out.PowerMatched += pow * pm
			de += got - pe
			dm += got - pm
			dp += pow * (got - pm)
			na++
			np += pow
		}
		dEven, dMatch, dPow = append(dEven, de), append(dMatch, dm), append(dPow, dp)
		nAtk, nPow = append(nAtk, na), append(nPow, np)
	}
	for _, cr := range byReason {
		out.ByReason = append(out.ByReason, *cr)
	}
	slices.SortFunc(out.ByReason, func(a, b ChoiceReason) int {
		return cmp.Or(cmp.Compare(b.Attackers, a.Attackers), strings.Compare(a.Reason, b.Reason))
	})
	out.ExcessEven, out.ExcessEvenHalf = ratioHalf95(dEven, nAtk)
	out.ExcessMatched, out.ExcessMatchedHalf = ratioHalf95(dMatch, nAtk)
	out.PowerExcess, out.PowerExcessHalf = ratioHalf95(dPow, nPow)
	for _, p := range []*float64{&out.ExcessEven, &out.ExcessEvenHalf, &out.ExcessMatched, &out.ExcessMatchedHalf, &out.PowerExcess, &out.PowerExcessHalf} {
		*p *= 100
	}
	if openWn > 0 {
		out.OpenWatched = openW / openWn
	}
	if openOn > 0 {
		out.OpenOther = openO / openOn
	}
	return out
}

// choiceReasonKey folds a reason head to its plan: the words before its
// first ':', ';' or ',' ("attack planeswalker: kills Grist, …" is
// "attack planeswalker").
func choiceReasonKey(r string) string {
	if i := strings.IndexAny(r, ":;,"); i > 0 {
		r = r[:i]
	}
	return strings.TrimSpace(r)
}

// choiceReasonRows is how many reasons writeChoice lists before it sums
// the rest as "other".
const choiceReasonRows = 10

// ratioHalf95 is Σd / Σn and its 95% half-width, with games as clusters.
func ratioHalf95(d, n []float64) (float64, float64) {
	var sd, sn float64
	for i := range d {
		sd += d[i]
		sn += n[i]
	}
	if sn == 0 {
		return 0, 0
	}
	r := sd / sn
	g := float64(len(d))
	if g < 2 {
		return r, 0
	}
	var v float64
	for i := range d {
		e := d[i] - r*n[i]
		v += e * e
	}
	return r, 1.96 * math.Sqrt(v*g/(g-1)) / sn
}

// writeChoice prints the attack-choice measure.
func writeChoice(w *strings.Builder, c PressureChoice) {
	if c.Attackers == 0 {
		return
	}
	fmt.Fprintln(w, "Attacks chosen against attacks available (pile4): attackers sent by the other seats that could have gone at the watched seat. `even` splits each over its options; `matched` weights each option by how often the other seats' attackers chose a seat other than the watched one showing the same board (untapped creatures 0/1/2/3+, life 1–15/16–30/31+). Excess is per 100 such attackers (95%, games as clusters); the power row weights by the attacker's power:")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| attackers | at watched | even | matched | excess over even | excess over matched | power at watched / matched | power excess over matched | options open (watched / other) |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|")
	fmt.Fprintf(w, "| %d | %d (%.1f%%) | %.1f (%.1f%%) | %.1f (%.1f%%) | %+.1f ± %.1f | %+.1f ± %.1f | %d / %.0f | %+.1f ± %.1f | %.0f%% / %.0f%% |\n",
		c.Attackers, c.Picked, 100*float64(c.Picked)/float64(c.Attackers),
		c.Even, 100*c.Even/float64(c.Attackers), c.Matched, 100*c.Matched/float64(c.Attackers),
		c.ExcessEven, c.ExcessEvenHalf, c.ExcessMatched, c.ExcessMatchedHalf,
		c.PowerPicked, c.PowerMatched, c.PowerExcess, c.PowerExcessHalf,
		100*c.OpenWatched, 100*c.OpenOther)
	fmt.Fprintln(w)
	if len(c.ByReason) == 0 {
		return
	}
	fmt.Fprintln(w, "By the reason that sent the attacker (picks past matched: at watched − matched):")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| reason | attackers | at watched | matched | past matched |")
	fmt.Fprintln(w, "|---|---|---|---|---|")
	rows := c.ByReason
	if len(rows) > choiceReasonRows {
		other := ChoiceReason{Reason: fmt.Sprintf("other (%d reasons)", len(rows)-choiceReasonRows)}
		for _, r := range rows[choiceReasonRows:] {
			other.Attackers += r.Attackers
			other.Picked += r.Picked
			other.Matched += r.Matched
		}
		rows = append(rows[:choiceReasonRows:choiceReasonRows], other)
	}
	for _, r := range rows {
		fmt.Fprintf(w, "| %s | %d | %d | %.1f | %+.1f |\n", r.Reason, r.Attackers, r.Picked, r.Matched, float64(r.Picked)-r.Matched)
	}
	fmt.Fprintln(w)
}
