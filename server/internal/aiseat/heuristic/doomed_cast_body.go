package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_cast_body.go — #7461 (#3615 judged44): Config.DoomedCastBodies.
//
// judged-d1c33589-1332-s3 (seed 7501510, round 9): with its own
// Marauding Raptor out ("Whenever another creature you control enters,
// this creature deals 2 damage to it"), the bot cast Malcolm, Keen-Eyed
// Navigator (2/2) and then Benthic Biomancer (1/1), and both died as
// they entered, while Pitiless Plunderer (1/4) and Seafloor Oracle (2/3)
// survive the 2 and were castable.
//
// #7183 taught the bot that a creature token the bot's own entering
// damage kills is worth nothing (doomedTokenBody, empty_activations.go);
// a creature spell's body was still priced as if it stayed. A nontoken
// creature cast whose toughness, counting its entry counters and every
// anthem on the battlefield, the bot's own declared entering damage
// reaches, and which is not indestructible and has no protection, is
// priced without its lasting body (purposeSet.doomedBody: resolvedValueFor
// prices no body, as temporary_body.go takes back an evoked one's), and
// the yields a permanent that stays is worth (landfall payoffs, engine
// rows, a damage amplifier) are not added. Its enters effect rides its
// purpose and keeps its price, as do its commander bonus and anything
// its targets are worth.

// doomedCastBody reports that card, cast by the bot under cp, is a
// nontoken creature the bot's own entering damage kills as it enters.
func (p *Policy) doomedCastBody(st *state, card *protocol.CardView, cp castParams) bool {
	if !p.cfg.DoomedCastBodies || card == nil || !isCreature(card) || card.IsToken {
		return false
	}
	// An evoked, warped, dashed or blitzed body is priced as one that
	// does not stay already (temporary_body.go).
	if p.cfg.PriceTemporaryBodies && temporaryBodyKind(cp.AlternativeCost) != "" {
		return false
	}
	if hasKeyword(card, "indestructible") {
		return false
	}
	for _, k := range card.Abilities {
		if strings.HasPrefix(strings.ToLower(k), "protection") {
			return false
		}
	}
	d := st.enteringDamage()
	if d <= 0 || card.Toughness <= 0 {
		return false
	}
	return d >= enteringToughness(st, card, cp.XValue)
}

// enteringToughness is card's toughness as it enters: its printed
// toughness, its declared +1/+1 and -1/-1 entry counters, and, as an
// upper bound, every positive toughness anthem on the battlefield.
func enteringToughness(st *state, card *protocol.CardView, x int) int {
	t := card.Toughness
	if card.Purpose != nil && card.Purpose.EntryCounters != nil {
		for _, e := range *card.Purpose.EntryCounters {
			n := e.Amount
			if e.AmountIsX {
				n = x
			}
			switch e.Kind {
			case "+1/+1":
				t += n
			case "-1/-1":
				t -= n
			}
		}
	}
	for _, c := range st.bfCards() {
		for _, a := range c.Anthems {
			if a.Toughness > 0 {
				t += a.Toughness
			}
		}
	}
	return t
}
