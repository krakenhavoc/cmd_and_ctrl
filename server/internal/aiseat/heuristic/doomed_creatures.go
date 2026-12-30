package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_creatures.go holds two rules of #7617 about a creature cast whose
// body does not stay.
//
// Config.UnsupportedCasts: the bot cast Covetous Dragon ("when you control
// no artifacts, sacrifice this creature") with no artifact out
// (judged-2c89f2a3-927-s3), four mana for nothing. Its trigger declares
// what it needs (Purpose.SacrificedWithout: "artifact"). With no other
// permanent of the bot's whose type line holds those words, the cast is
// priced as one whose body dies as it enters (purposeSet.doomedBody). An
// artifact still in hand doesn't help: the state trigger does not wait.
//
// Config.PriceUpkeepEdicts: Sheoldred, Whispering One makes each opponent
// sacrifice a creature in their upkeep, and the bot, with none, cast Scion
// of Calamity alone into her (judged-4b9dcb16-1764-s2). A row that fires
// on opponent_upkeep or each_upkeep and declares PlayerSacrifices takes
// one creature from the bot before it untaps into an attack. The bot gives
// up its cheapest, so the cast is charged what the edicts take with the
// creature out less what they take without it: its whole body when it
// comes alone, nothing when something cheaper is there to feed them. A
// creature token the cast brings, and a cheaper creature in hand that the
// mana left would cast too, count as there. A cast is never credited for
// feeding an edict. What the body does until that upkeep, one round of
// blocks, is not counted either.

// unsupportedCast reports that card's own state trigger sacrifices it as
// it lands on the bot's board.
func (p *Policy) unsupportedCast(st *state, card *protocol.CardView) bool {
	if !p.cfg.UnsupportedCasts || card == nil || card.Unimplemented {
		return false
	}
	for i := range card.AbilityRows {
		r := &card.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.SacrificedWithout == "" {
			continue
		}
		if !st.controlsTyped(strings.Fields(r.Purpose.SacrificedWithout), card.InstanceID) {
			return true
		}
	}
	return false
}

// controlsTyped reports whether the bot controls a permanent other than
// skip whose type line holds every one of words.
func (st *state) controlsTyped(words []string, skip string) bool {
	for _, c := range st.bfCards() {
		if c.Controller == st.me && c.InstanceID != skip &&
			!slices.ContainsFunc(words, func(w string) bool { return !typeLineWord(c.TypeLine, w) }) {
			return true
		}
	}
	return false
}

// upkeepEdicts is how many creatures the bot's next upkeep takes from it.
func (st *state) upkeepEdicts() int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Unimplemented {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.PlayerSacrifices != "creature" {
				continue
			}
			if r.Purpose.Fires == "each_upkeep" || (r.Purpose.Fires == "opponent_upkeep" && c.Controller != st.me) {
				n++
			}
		}
	}
	return n
}

// upkeepEdictCost is what casting creature card adds to what the bot's
// next upkeep edicts take from it.
func (p *Policy) upkeepEdictCost(st *state, card *protocol.CardView, cp castParams, ps purposeSet) float64 {
	if !p.cfg.PriceUpkeepEdicts || card == nil || card.Unimplemented || !isCreature(card) || ps.doomedBody || p.isBestowCast(cp) {
		return 0
	}
	// A body that leaves this turn is never there to be taken.
	if temporaryBodyKind(cp.AlternativeCost) != "" {
		return 0
	}
	n := st.upkeepEdicts()
	if n == 0 {
		return 0
	}
	// Bodies as resolvedValueFor prices a creature it casts.
	worth := func(c *protocol.CardView) float64 {
		return st.w.permanentValue(p.countedBody(st, c)) * st.w.SickCreature
	}
	var feed []float64
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isCreature(c) {
			feed = append(feed, st.w.permanentValue(c))
		}
	}
	for range ps.creatureTokens {
		token := p.cfg.TokenWeight
		if ps.tokenBody != nil {
			token = st.w.CreatureValue(ps.tokenBody)
		}
		feed = append(feed, token)
	}
	if left := len(st.manaAvailable(p.manaModel(st))) - manaValue(card.ManaCost, cp.XValue); left > 0 {
		if c := st.cheapestHandCreature(card.InstanceID, left); c != nil {
			feed = append(feed, worth(c))
		}
	}
	taken := func(vals []float64) float64 {
		slices.Sort(vals)
		var v float64
		for _, x := range vals[:min(n, len(vals))] {
			v += x
		}
		return v
	}
	without := taken(slices.Clone(feed))
	return max(0, taken(append(feed, worth(card)))-without)
}

// cheapestHandCreature is the bot's hand creature of the least mana value,
// at most units, other than skip; nil when there is none.
func (st *state) cheapestHandCreature(skip string, units int) *protocol.CardView {
	var best *protocol.CardView
	hand := st.seatHand()
	for i := range hand {
		c := &hand[i]
		if c.InstanceID == skip || !isCreature(c) || manaValue(c.ManaCost, 0) > units {
			continue
		}
		if best == nil || manaValue(c.ManaCost, 0) < manaValue(best.ManaCost, 0) {
			best = c
		}
	}
	return best
}
