package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shielded_sacrifice.go is #10388: a creature the bot's own shield spell
// on the stack already saves is not "dying anyway".
//
// sacrificeCost charges a permanent at keep × lost, and keep falls to 0
// under an opponent's exile (exiledAnyway) and to 1 − RemovalConfidence
// under any opposing targeted item (dyingAnyway). Neither read the bot's
// own shield above the threat. In Emperor seed 61962001 the bot cast
// Heroic Intervention over Path to Exile at the Grumgully it controlled,
// then sacrificed that Grumgully to Deadly Dispute on top of its own
// shield (+1.70), as if the exile would still take it.
//
// The shield is read on the stack and after it resolves: seed 61962001
// with the stack read alone passed in the window above, let Heroic
// Intervention resolve, and sacrificed the now-hexproof Grumgully under
// the same Path to Exile. A creature with hexproof or shroud whose only
// threats are targeted items is not lost either.
//
// A shield counts when it is the bot's spell, above every threat to the
// creature (it resolves first), and answers what threatens it as
// shieldSave reads a shield: `protect` (hexproof) against targeted items
// but not a sweep, `survive` (indestructible) against a destroy or
// damage but not an exile, a bounce or −N/−N. It is read under the
// switch that prices the shield's cast, Config.PriceShieldSaves, so the
// cast and the sacrifice after it agree.

// ownShieldSaves reports whether creature c is safe from everything on
// the stack that threatens it: a shield spell of the bot's above the
// threats answers them, or c already has hexproof or shroud against
// targeted ones.
func (p *Policy) ownShieldSaves(st *state, c *protocol.CardView) bool {
	if !p.cfg.PriceShieldSaves || st.view == nil || c == nil || c.Controller != st.me || !isCreature(c) {
		return false
	}
	t, ok := st.threatsTo(c, p.cfg.RemovalConfidence)
	if !ok {
		return false
	}
	if !t.sweep && (untargetable(c) || st.protectedFromEveryThreat(c, t)) {
		// The shield has resolved: every threat is an opponent's item
		// that targets c, and each is countered on resolution for its
		// illegal target (CR 608.2b). data200: protection from every
		// threat's source counts too (shielded_ability.go).
		return true
	}
	for j := t.top + 1; j < len(st.view.StackItems); j++ {
		it := &st.view.StackItems[j]
		if it.Controller != st.me {
			continue
		}
		// data200 (shielded_ability.go): the bot's activated shield too.
		if st.ownAbilityShields(it, c, t) {
			return true
		}
		if it.Kind != "spell" {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil || !p.shieldSpell(card, castParams{}) {
			continue
		}
		if shieldAnswers(card.Purpose, t) {
			return true
		}
	}
	return false
}

// shieldAnswers reports whether a shield's declared answers stop every
// threat t names.
func shieldAnswers(pv *protocol.PurposeView, t threats) bool {
	if pv == nil {
		return false
	}
	survive, protect := pv.Declares("survive"), pv.Declares("protect")
	if survive && pv.SurviveNeedsGift {
		// Dawn's Truce's indestructible comes with its gift, which the
		// stack item doesn't say was promised.
		survive = false
	}
	switch {
	case t.sweep && !survive:
		return false
	case t.sweepBeyondDestroy && !pv.SurvivePhasesOut:
		return false
	case t.beyondDestroy && !protect:
		return false
	}
	return survive || protect
}

// untargetable reports whether c has plain hexproof or shroud, which no
// opponent's spell or ability can target. "Hexproof from" a quality is
// left out: it stops only some sources.
func untargetable(c *protocol.CardView) bool {
	for _, a := range c.Abilities {
		switch strings.ToLower(strings.TrimSpace(a)) {
		case "hexproof", "shroud":
			return true
		}
	}
	return false
}
