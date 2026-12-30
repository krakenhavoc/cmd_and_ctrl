package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_untap_trigger.go: an attack in the turn's first combat under a
// free attack trigger that untaps every attacker keeps no blocker home
// (#8300, under Config.PriceExtraCombatRows).
//
// Karlach, Fury of Avernus reads "Whenever you attack, if it's the first
// combat phase of the turn, untap all attacking creatures. They gain first
// strike until end of turn. After this phase, there is an additional
// combat phase." Its row declares Purpose{ExtraCombat: 1,
// ExtraCombatAttackers: "attacking"}. The trigger is mandatory and costs
// nothing, so each creature that attacks in that combat is untapped as the
// trigger resolves, before blockers are declared (CR 508.2, 509.1): it is
// home again, as a vigilant attacker would be, and the added combat is a
// fresh choice the planner makes then. The planner priced the first
// combat's attack by the blocker it took from home (keepValue, the
// reserve gate), so it held back creatures that would have untapped.
//
// Read off the wire only: the row's declaration on a permanent the bot
// controls, the turn's combat ordinal (protocol.TurnView.PhaseOrdinal),
// and that no attack has been declared this turn. A trigger the bot may
// pay for (Hellkite Charger) declares "attacked" and is not read here. In
// the added combat the intervening if is false (CR 603.4), so the planner
// prices it as before. Off, every attacker is priced as before.

// untapsAsItAttacks reports whether atk, attacking now, is untapped by a
// free attack trigger of the bot's own as the attack is declared.
func (p *Policy) untapsAsItAttacks(st *state, atk *protocol.CardView) bool {
	if !p.cfg.PriceExtraCombatRows || atk == nil || st.view == nil || !st.myTurn || atk.Controller != st.me {
		return false
	}
	if st.view.Turn.Phase != "combat" || st.view.Turn.PhaseOrdinal > 1 || len(st.attackedThisTurn()) > 0 {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.ExtraCombat > 0 &&
				r.Purpose.ExtraCombatAttackers == extraCombatAttacking {
				return true
			}
		}
	}
	return false
}
