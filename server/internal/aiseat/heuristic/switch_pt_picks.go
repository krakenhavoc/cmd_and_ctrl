package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// switch_pt_picks.go is Config.PriceSwitchPicks (#7295, #3615 judged29).
//
// Inversion Behemoth's "switch the power and toughness of each of any
// number of target creatures until end of turn" is a pick_target the
// engine declares neither Harmful nor Beneficial, so every creature of the
// bot's own took the flat OwnPermanentTarget and every opponent's the
// removal price: the answer naming the most creatures won. judged29 saw the
// bot switch its summoning-sick Ulalek (2/5) and the Behemoth itself (2/9)
// to 5/2 and 9/2, and an opponent's 4/4, at begin combat
// (judged-ccb83300-643-s2). Nothing of its could attack, and the switch
// left both at two toughness before three opponents with open mana.
//
// With the switch, a pick whose wording switches power and toughness is
// priced per creature by what the switch does:
//
//   - the bot's own creature keeps OwnPermanentTarget when it can still
//     attack this turn (the bot's turn before attackers, untapped, not
//     summoning sick unless it has haste, no defender) and its toughness
//     is above its power, so the 2/9 swings as a 9/2; otherwise it costs
//     OwnPermanentTarget, since the switch only weakens it;
//   - an opponent's creature with no power dies to the switch (toughness
//     0, CR 704.5f) and keeps its removal price; any other is worth
//     nothing, since the switch ends with the turn.
//
// A player or a non-creature pick keeps targetsValue's price.

// switchPTText reports wording that switches power and toughness.
func switchPTText(text string) bool {
	return strings.Contains(text, "switch") && strings.Contains(text, "power and toughness")
}

// canStillAttack reports whether c, the bot's own creature, can be
// declared as an attacker later this turn.
func (st *state) canStillAttack(c *protocol.CardView) bool {
	if !st.myTurn || !isCreature(c) || c.Tapped || hasKeyword(c, "defender") {
		return false
	}
	if c.SummoningSick && !hasKeyword(c, "haste") {
		return false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
		return true
	}
	return false
}

// switchPickValue prices one answer to a switch pick. ok is false with the
// switch off or for any other wording.
func (p *Policy) switchPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceSwitchPicks || ch == nil || ch.PickTarget == nil || !switchPTText(st.ownPickText(ch)) {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || !isCreature(c) {
			v += st.targetsValue(p.cfg, []targetRef{t})
			continue
		}
		if c.Controller == st.me {
			if st.canStillAttack(c) && c.Toughness > c.Power {
				v += p.cfg.OwnPermanentTarget
			} else {
				v -= p.cfg.OwnPermanentTarget
			}
			continue
		}
		if c.Power <= 0 {
			v += st.cardTargetValue(p.cfg, c.InstanceID)
		}
	}
	return v, true
}
