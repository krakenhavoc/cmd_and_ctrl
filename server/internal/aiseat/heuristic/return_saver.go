package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// return_saver.go is Config.ReturnPricesSaver (#6699): a creature card a
// graveyard return brings back is priced for the creature its {T}
// activation can save, not only for its body.
//
// #3615's judged22 found `judged-aa250e96-1445-s1`: a "return target
// permanent card with mana value 3 or less" pick between Esper Sentinel
// (+5.65), Knight of the White Orchid (+4.50) and Mother of Runes
// (+1.85). Mother of Runes was priced as a bare 1/1: nothing read her
// "{T}: Target creature you control gains protection from the color of
// your choice until end of turn", so the return could not see that from
// the next turn she keeps Sun Titan out of reach of the azorius seat's
// Path and Pongify, once every turn cycle. The judge picked her.
//
// A saver is read as attack_keeps_savers.go reads one on the battlefield
// (savesPurpose: the row's declared protection, hexproof, shroud or
// indestructible grant, or its `protect` or `survive` answer), on an
// activated row whose cost is {T} alone, so it is free each turn cycle.
// A graveyard card's rows carry no parsed cost, so the cost is the
// label's text before its ": ".
//
// With the switch on, such a creature's return adds returnSaverShare of
// the bot's best creature it could protect: the most valuable other
// creature the bot controls that is not already hexproof or shroud. It
// adds nothing when the bot has no such creature, no live opponent, or
// a saver of its own already on the battlefield (a second one protects
// the same creature).

// returnSaverShare is the share of the protected creature's value a
// returned saver is worth: the chance an opponent spends removal on the
// bot's best creature in the engineTurns turn cycles its protection
// covers, about one in five a cycle.
const returnSaverShare = 0.2 * engineTurns

// returnedSaverValue is what returning creature c adds for the creature
// its {T} save can protect. Zero with the switch off.
func (p *Policy) returnedSaverValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.ReturnPricesSaver || st.view == nil || c == nil || !isCreature(c) || !rowSaver(c) || len(st.opps) == 0 {
		return 0
	}
	best := 0.0
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me || b.InstanceID == c.InstanceID {
			continue
		}
		if tapSaver(b) {
			return 0
		}
		if !isCreature(b) || hasKeyword(b, "hexproof") || hasKeyword(b, "shroud") || st.passesAway(b) {
			continue
		}
		best = max(best, st.w.permanentValue(b))
	}
	return returnSaverShare * best
}

// rowSaver reports whether a card off the battlefield has an activated
// row whose cost is {T} alone and whose declared purpose saves a
// creature (savesPurpose).
func rowSaver(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "activated" || r.Purpose == nil {
			continue
		}
		cost, _, ok := strings.Cut(r.Label, ": ")
		if ok && cost == "{T}" && savesPurpose(r.Purpose) {
			return true
		}
	}
	return false
}
