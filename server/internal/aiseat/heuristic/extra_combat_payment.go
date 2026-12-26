package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_combat_payment.go is Config.PriceExtraCombatPayments (#8300): the
// bot's own "you may pay … for an additional combat" prompt, read by the
// attacks the added combat gives.
//
// Hellkite Charger's "whenever this creature attacks, you may pay
// {5}{R}{R}. If you do, untap all attacking creatures and after this
// phase, there is an additional combat phase" reached choices.go's default
// answer, which pays whenever the mana is there. Its row now declares
// Purpose{ExtraCombat: 1, ExtraCombatAttackers: attacked}, and the
// prompt's Source names the Charger, so the payment is priced as
// extraCombatValue prices a spell's added combat: each creature attacking
// now, untapped, attacks again at the opponent it is worth most against,
// with LethalBonus when the added swing makes the kill the turn's own
// swing doesn't.
//
// The payment is declined when those attacks are worth no more than
// PassThreshold: every attacker would only bounce off blockers, or none
// is left. Otherwise the prompt falls through to the tax readers after
// it (a held answer's mana, the turn's plan) and the default, as before.
// Another player's prompt, a prompt whose source declares nothing, and
// one outside the bot's own combat keep today's answer.

// extraCombatPayment returns decline true, with the reason, when the
// added combat a "may pay" of the bot's own buys is worth nothing. ok is
// false for every other prompt and whenever the payment is worth taking.
func (p *Policy) extraCombatPayment(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.PriceExtraCombatPayments || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me || ch.AnyPlayerOffer != nil {
		return false, "", false
	}
	if !st.myTurn || !inCombatStep(st.step) {
		return false, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return false, "", false
	}
	extra := 0
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.ExtraCombat > 0 && r.Purpose.ExtraCombatAttackers == extraCombatAttacked {
			extra = r.Purpose.ExtraCombat
			break
		}
	}
	if extra == 0 {
		return false, "", false
	}
	var attackers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.AttackingTarget != "" && isCreature(c) && combatPower(c) > 0 {
			attackers = append(attackers, readied(c))
		}
	}
	// The turn's own swing is still to deal its damage.
	v := 0.0
	if len(attackers) > 0 {
		v = p.extraCombatAttacks(st, attackers, extra, true)
	}
	if v > p.cfg.PassThreshold {
		return false, "", false
	}
	return true, fmt.Sprintf("may pay: decline, the added combat's attacks are worth %+.2f", v), true
}

// inCombatStep reports whether step is one of the combat phase's steps.
func inCombatStep(step string) bool {
	switch step {
	case "begin_combat", "declare_attackers", "declare_blockers", "first_strike_damage", "combat_damage", "end_combat":
		return true
	}
	return false
}
