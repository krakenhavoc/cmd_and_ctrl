package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_one.go: #3615 judged37. Liliana, Dreadhorde General's −9 ("each
// opponent chooses a permanent they control of each permanent type and
// sacrifices the rest") was offered on 11 loyalty twice, and both times
// the bot took the +1's Zombie: the row declared nothing, so the −9 was
// priced at its loyalty alone (judged-3fdbfb9d-2062-s0,
// judged-a1378976-1649-s1). The row now declares an opponents-only
// sacrifice sweep with game.Sweep.KeepsOneOfEachType, and with
// Config.PriceKeepOneOfEach the sweep takes every permanent but each
// affected player's best of each type they control. Off, it is priced
// as any partial sweep (half of every permanent), which also fires it
// into a table of one land and one creature each, where it takes
// nothing.

// permanentTypes are the permanent types (CR 110.4), lowercase, as a
// type line prints them.
var permanentTypes = []string{"artifact", "battle", "creature", "enchantment", "land", "planeswalker"}

func anyKeepsOneOfEach(sweeps []protocol.SweepView) bool {
	for i := range sweeps {
		if sweeps[i].KeepsOneOfEachType {
			return true
		}
	}
	return false
}

// cardTypesOf is the permanent types on c's type line, before its dash.
func cardTypesOf(c *protocol.CardView) []string {
	tl := strings.ToLower(c.TypeLine)
	if i := strings.Index(tl, "—"); i >= 0 {
		tl = tl[:i]
	}
	words := strings.Fields(tl)
	var out []string
	for _, t := range permanentTypes {
		for _, w := range words {
			if w == t {
				out = append(out, t)
				break
			}
		}
	}
	return out
}

// keptOneOfEach is the permanents each controller keeps: for each
// permanent type they control, their most valuable permanent of that
// type. A permanent of several types may be kept for each of them, as
// the −9's ruling allows, so the kept set is at most one per type.
func (st *state) keptOneOfEach() map[string]bool {
	type best struct {
		id string
		v  float64
	}
	bests := map[string]map[string]best{}
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		v := st.permanentValue(c)
		for _, t := range cardTypesOf(c) {
			m := bests[c.Controller]
			if m == nil {
				m = map[string]best{}
				bests[c.Controller] = m
			}
			if b, ok := m[t]; !ok || v > b.v {
				m[t] = best{c.InstanceID, v}
			}
		}
	}
	kept := map[string]bool{}
	for _, m := range bests {
		for _, b := range m {
			kept[b.id] = true
		}
	}
	return kept
}

// keepOneShare is sweepShare for a keep-one-of-each sweep: all of a
// permanent the sweep reaches that its controller does not keep.
func (st *state) keepOneShare(c *protocol.CardView, s *protocol.SweepView, kept map[string]bool) float64 {
	if s.OpponentsOnly && c.Controller == st.me {
		return 0
	}
	if e := st.evals[c.Controller]; e == nil || e.Eliminated {
		return 0
	}
	if kept[c.InstanceID] || len(cardTypesOf(c)) == 0 {
		return 0
	}
	return 1
}
