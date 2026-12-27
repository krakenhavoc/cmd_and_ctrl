package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_sacrifice.go is Config.PriceAttackSacrifices (#8698): what a
// creature's own "whenever this attacks, you may sacrifice X; if you do,
// <payoff>" is worth to its attack.
//
// sacrifice_payoff.go (#6984) prices the prompt once the trigger resolves.
// The attack that sets it off was priced without it, so in
// judged-20dcac85-1830-s2 nothing in Yuma, Proud Protector's price said its
// attack also turned a tapped Shefet Dunes into a card and a 4/2 Plant
// Warrior with reach. Two parts:
//
//   - attackTriggerValue adds the best answer to the prompt the attack
//     will raise, over the permanents of the class the row names
//     (SacrificePayoff.Of), never below nothing: the sacrifice is a "may".
//   - Every answer counts what the bot's own your_card_binned rows make of
//     the card that goes (binnedCardValue). The prompt is priced by the
//     same function, so the bot gives up the land the attack was priced on.
//
// race_trigger_extra.go sends such an attacker beside a committed race.

// attackSacrificeValue is the best answer to the optional sacrifice row pp
// of c offers as it fires, 0 when none pays, when the row does not say
// what it takes, or with the switch off. A creature already attacking is
// not counted: its attack was priced on its staying.
func (p *Policy) attackSacrificeValue(st *state, c *protocol.CardView, pp *protocol.PurposeView) float64 {
	sp := pp.SacrificePayoff
	if !p.cfg.PriceAttackSacrifices || !p.cfg.PriceSacrificePayoffs || sp == nil || sp.Of == "" {
		return 0
	}
	best := 0.0
	for i := range st.view.Battlefield.Cards {
		g := &st.view.Battlefield.Cards[i]
		if g.Controller != st.me || g.InstanceID == c.InstanceID || g.AttackingTarget != "" || !ofSacrificeClass(g, sp.Of) {
			continue
		}
		best = max(best, p.sacrificePayoffGain(st, sp, c, g)-p.sacrificePayoffCost(st, g, []string{g.InstanceID}))
	}
	return best
}

// ofSacrificeClass reports whether c is of the class a SacrificePayoff's
// Of names. A class this build doesn't know matches nothing.
func ofSacrificeClass(c *protocol.CardView, of string) bool {
	switch of {
	case "land":
		return isLand(c)
	case "creature":
		return isCreature(c)
	case "artifact":
		return isArtifact(c)
	case "creature_or_artifact":
		return isCreature(c) || isArtifact(c)
	}
	return false
}

// binnedCardValue is what the bot's your_card_binned rows give it when its
// permanent gone goes to the graveyard, one firing each. A token is no
// card, and a card another player owns goes to that player's graveyard.
func (p *Policy) binnedCardValue(st *state, gone *protocol.CardView) float64 {
	if !p.cfg.PriceAttackSacrifices || st.view == nil || gone == nil || gone.IsToken || gone.Owner != st.me {
		return 0
	}
	var v float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented || c.InstanceID == gone.InstanceID {
			continue
		}
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "your_card_binned" || !spellOfFiresSubtype(gone, r.Purpose.FiresSubtype) {
				continue
			}
			v += st.castFiring(p.cfg, r.Purpose)
		}
	}
	return v
}
