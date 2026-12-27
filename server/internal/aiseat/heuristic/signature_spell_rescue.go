package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// signature_spell_rescue.go is Config.SignatureSpellBeforeItsOathbreaker
// (#8647, #3615 judged104): a held signature spell is cast before the
// stack takes the Oathbreaker it needs.
//
// At an Oathbreaker table (ADR 0249 rule 7, official rule 906.11) the
// signature spell can be cast only while its Oathbreaker is on the
// battlefield. hold_removal.go (#6596) keeps instant removal for an
// opponent's turn, and with an opponent's spell on the stack it lets the
// removal go only where that spell touches the removal's own pick
// (stack_hold.go). In judged104's Oathbreaker games on develop 7a5b0cf71
// (seed 10430001):
//
//   - round 4: two red spells were on the stack at Elspeth,
//     Knight-Errant, and the bot passed with Swords to Plowshares
//     castable ("hold for an opponent's turn … targeting Syr Konrad, the
//     Grim", +9.60). Elspeth died, and Swords was locked in the command
//     zone until Elspeth came back at her higher tax;
//   - round 6: the same with Infernal Grasp behind Liliana, Death's
//     Majesty.
//
// So with an opponent's item on the stack that destroys, exiles or deals
// at least its loyalty in damage to the bot's Oathbreaker (stackHarmTo,
// stack_doom.go), the bot's signature spell is not held: this window is
// the last one it has. A partner pair (ADR 0249 §8) is read as one: any
// doomed Oathbreaker of the bot's releases its signature spells.
//
// Off (the baseline and the arena's
// `heuristic-without:SignatureSpellBeforeItsOathbreaker`) it is held as
// before. Outside an Oathbreaker table no card is a signature spell, so
// nothing changes there.

// signatureSpellLosesItsWindow reports whether m casts the bot's
// signature spell from the command zone while the stack is about to take
// the bot's Oathbreaker.
func (p *Policy) signatureSpellLosesItsWindow(st *state, m legal.Move) bool {
	if !p.cfg.SignatureSpellBeforeItsOathbreaker || m.Kind != legal.KindCast || st.view == nil {
		return false
	}
	cp := decode[castParams](m.Params)
	if cp.FromZone != "command" {
		return false
	}
	if card := st.castCard(cp); card == nil || !card.IsSignatureSpell {
		return false
	}
	return st.oathbreakerDoomed(p.cfg)
}

// oathbreakerDoomed reports whether an opponent's item on the stack
// destroys, exiles or deals lethal damage to one of the bot's
// Oathbreakers: a commander planeswalker it controls.
func (st *state) oathbreakerDoomed(cfg Config) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !c.IsCommander || c.IsSignatureSpell || !isType(c, "planeswalker") {
			continue
		}
		h, ok := st.stackHarmTo(c, cfg.PriceStackRemoval, cfg.AbilitiesOnStack)
		if ok && (h.exiled || h.removed || (c.Counters["loyalty"] > 0 && h.damage >= c.Counters["loyalty"])) {
			return true
		}
	}
	return false
}
