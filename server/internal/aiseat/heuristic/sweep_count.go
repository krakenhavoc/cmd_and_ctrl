package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_count.go prices a counted sweep (#6703): one whose amount is a
// count taken as it resolves, which the catalog declares as
// Sweep.AmountCounted, as it declares a counted draw (#6593). Olivia's
// Wrath gives -X/-X where X is the number of Vampires its controller
// controls; Showstopping Surprise deals the targeted creature's power to
// each other creature. No X is announced for either, so a reader that
// took the move's X read zero, found nothing dead and never cast them:
// 0 of 9 seat-games for the Wrath and 0 of 803 offers for the Surprise
// on the precon tables.
//
// countedSweeps turns each counted sweep into a fixed one at the count
// this board gives, before sweepShare reads it. The count is the bot's
// own, since only the bot's casts are priced: its permanents with the
// subtype, its artifact creatures, the basic land types among its lands,
// or the power of the creature the move targets. A cast with no target
// to read a power from, and any count the reader does not know, is left
// as it was. The sweep then spares what it names: the counted subtype
// (Olivia's Wrath's Vampires, SparesSubtype, read by sweepShare) and the
// targeted creature (SparesTarget), which deals the damage to each other
// creature.

// countedSweeps is sweeps with every counted amount (AmountCounted)
// replaced by the count on this board plus the declared Amount, read for
// a cast whose targets are `targets`, and the permanents the sweeps spare
// on this cast: the target of one that SparesTarget. It returns sweeps
// itself when none is counted.
func (st *state) countedSweeps(sweeps []protocol.SweepView, targets []targetRef) ([]protocol.SweepView, map[string]bool) {
	var out []protocol.SweepView
	var spares map[string]bool
	for i := range sweeps {
		s := sweeps[i]
		if s.SparesTarget {
			for _, t := range targets {
				if st.bf[t.ID] != nil {
					if spares == nil {
						spares = map[string]bool{}
					}
					spares[t.ID] = true
				}
			}
		}
		if s.AmountCounted == creaturesOnBattlefield {
			// #9934 (sweep_count_creatures.go): read here whichever way
			// the switch is set.
			if out == nil {
				out = append(make([]protocol.SweepView, 0, len(sweeps)), sweeps[:i]...)
			}
			out = append(out, *st.creatureCountRead(&s))
			continue
		}
		if s.AmountCounted == "" {
			if out != nil {
				out = append(out, s)
			}
			continue
		}
		n, ok := st.sweepCount(&s, targets)
		if !ok {
			if out != nil {
				out = append(out, s)
			}
			continue
		}
		if out == nil {
			out = append(make([]protocol.SweepView, 0, len(sweeps)), sweeps[:i]...)
		}
		s.Amount += n
		s.AmountCounted, s.CountSubtype, s.AmountIsX = "", "", false
		out = append(out, s)
	}
	if out == nil {
		return sweeps, spares
	}
	return out, spares
}

// sweepCount is what a counted sweep counts on this board for the bot,
// and false for a count it cannot read.
func (st *state) sweepCount(s *protocol.SweepView, targets []targetRef) (int, bool) {
	switch s.AmountCounted {
	case "subtype_you_control":
		sub := strings.ToLower(s.CountSubtype)
		if sub == "" {
			return 0, false
		}
		return st.countMine(func(c *protocol.CardView) bool { return hasAnySubtypeWord(c, sub) }), true
	case "artifact_creatures_you_control":
		return st.countMine(func(c *protocol.CardView) bool { return isCreature(c) && isType(c, "artifact") }), true
	case "domain":
		seen := map[string]bool{}
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != st.me || !isLand(c) {
				continue
			}
			for _, t := range basicLandTypes {
				if hasSubtypeWord(c, t) {
					seen[t] = true
				}
			}
		}
		return len(seen), true
	case "card_types_in_your_graveyard":
		seen := map[string]bool{}
		for _, c := range st.myGraveyardCards() {
			for _, t := range cardTypeWords {
				if hasCardType(c, t) {
					seen[t] = true
				}
			}
			if hasCardType(c, "tribal") {
				seen["kindred"] = true
			}
		}
		return len(seen), true
	case "permanent_cards_in_your_graveyard":
		n := 0
		for _, c := range st.myGraveyardCards() {
			for _, t := range permanentTypeWords {
				if hasCardType(c, t) {
					n++
					break
				}
			}
		}
		return n, true
	case "target_power":
		for _, t := range targets {
			if c := st.bf[t.ID]; c != nil && isCreature(c) {
				return max(c.Power, 0), true
			}
		}
	}
	return 0, false
}

// cardTypeWords are the card types, lower case. A type line
// that still says "Tribal" counts as kindred.
var cardTypeWords = []string{"artifact", "battle", "creature", "enchantment", "instant", "kindred", "land", "planeswalker", "sorcery"}

// permanentTypeWords are the card types a permanent card has at least
// one of.
var permanentTypeWords = []string{"artifact", "battle", "creature", "enchantment", "land", "planeswalker"}

// hasCardType reports whether the card's type line names type t (lower
// case) before its dash, among its supertypes and card types.
func hasCardType(c *protocol.CardView, t string) bool {
	before, _, _ := strings.Cut(c.TypeLine, "—")
	for _, w := range strings.Fields(strings.ToLower(before)) {
		if w == t {
			return true
		}
	}
	return false
}

// myGraveyardCards are the cards in the bot's own graveyard.
func (st *state) myGraveyardCards() []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != st.me {
			continue
		}
		for j := range s.Graveyard.Cards {
			out = append(out, &s.Graveyard.Cards[j])
		}
	}
	return out
}

// basicLandTypes are the five basic land types (CR 205.3i), lower case.
var basicLandTypes = []string{"plains", "island", "swamp", "mountain", "forest"}

// countMine counts the bot's permanents for which keep is true.
func (st *state) countMine(keep func(*protocol.CardView) bool) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && keep(c) {
			n++
		}
	}
	return n
}

// hasAnySubtypeWord reports whether the card has one of subs, subtypes
// joined by commas ("Insect,Rat,Spider,Squirrel", #7974).
func hasAnySubtypeWord(c *protocol.CardView, subs string) bool {
	for sub := range strings.SplitSeq(strings.ToLower(subs), ",") {
		if hasSubtypeWord(c, sub) {
			return true
		}
	}
	return false
}

// hasSubtypeWord reports whether the card's type line names subtype
// `sub` (lower case) after its dash: "Creature — Vampire Knight" has
// "vampire", "Land — Swamp Forest" has "swamp".
func hasSubtypeWord(c *protocol.CardView, sub string) bool {
	_, after, ok := strings.Cut(c.TypeLine, "—")
	if !ok {
		return false
	}
	for _, w := range strings.Fields(strings.ToLower(after)) {
		if w == sub {
			return true
		}
	}
	return false
}
