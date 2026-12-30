package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// attack_tax_held.go is Config.AttackTaxKeepsRemoval (#8101): an attack
// whose CR 508.1h tax leaves the bot's held instant removal uncastable is
// charged the hold it throws away.
//
// holdUp keeps mana in the bot's main phase for instant removal it means
// to cast on an opponent's turn (hold_removal.go). #7617's TaxKeepsRemoval
// (tax_held_removal.go) keeps that mana from a card tax on the bot's own
// turn, and #7083's held_spend.go keeps it from a tax on an opponent's
// turn. An attack tax was the one spend that neither saw: decideAttack
// charged it AttackTaxPenalty a mana and nothing else. data84's seed
// 8484302, round 9: heads-up against Summon: Yojimbo's "pays {2} for each
// of those creatures", otc-desert-bloom held 3 of its 5 mana for Beast
// Within (+7.56 at the Yojimbo) over its Rampant Growth and Cultivate,
// then attacked with Evolution Sage and Yuma for {2} each. One mana was
// left, Beast Within was dead for the opponent's whole turn, and the
// cleanups discarded Finale of Promise and Rampant Growth.
//
// With the switch, a taxed attack that is not part of an all-in kill is
// charged, for each instant in hand that the bot can cast now and could
// not after this tax (costLeavesHeld), its best removal of an opposing
// creature (heldRemovalPrice) at holdRemovalShare, the share holdUp gives
// held removal; the dearest such card counts. A whole swing (attack_wide.go,
// which prices no tax at all) is charged the same for its members' taxes
// together, unless it kills. The first {2} in 8484302
// leaves three mana and Beast Within payable, so Evolution Sage still
// attacks; the second would strand it, so Yuma's swing of 3 into 43 life
// has to beat 3.78 to go.

// With Config.KeepAnswersForLethalCommander (#10322) an instant answer
// kept for a commander in the command zone whose next hit kills the bot
// is priced at LethalBonus, with or without a creature to aim it at now.
// In data187's seed 18710409 selesnya-tokens kept Generous Gift for
// Aurelia, then paid Propaganda's {2} for each of seven attackers and had
// no mana left for the Gift on boros-voltron's turn.

// attackTaxHeldCost is what attack move m's tax costs the bot's held
// instant removal, and the card it strands.
func (p *Policy) attackTaxHeldCost(st *state, m legal.Move) (float64, string) {
	if m.Cost == nil || m.Cost.Mana == "" {
		return 0, ""
	}
	return p.taxHeldCost(st, parseManaCost(m.Cost.Mana, 0))
}

// swingTaxHeldCost is attackTaxHeldCost for a whole swing (attack_wide.go):
// n more attackers at def, each paying def's tax, as many as the untapped
// mana pays for. A tax the bot can't read charges nothing.
func (p *Policy) swingTaxHeldCost(st *state, def string, n int) float64 {
	if !p.cfg.AttackTaxKeepsRemoval || n <= 0 {
		return 0
	}
	per, known := st.seatAttackTax(def)
	if !known || per <= 0 {
		return 0
	}
	// The engine offers each declaration only while its tax is payable,
	// so the swing pays for as many members as the mana covers.
	if n = min(n, len(st.manaAvailable(p.manaModel(st)))/per); n <= 0 {
		return 0
	}
	k, _ := p.taxHeldCost(st, parseManaCost(fmt.Sprintf("{%d}", per*n), 0))
	return k
}

// taxHeldCost is the dearest hold a tax of tax strands: holdRemovalShare of
// the best removal pick of each instant the bot can cast now and could not
// after paying it.
func (p *Policy) taxHeldCost(st *state, tax manaCost) (float64, string) {
	if !p.cfg.AttackTaxKeepsRemoval || !p.cfg.HoldInstantRemoval || !st.myTurn || st.seat == nil || st.view == nil {
		return 0, ""
	}
	base := st.manaAvailable(p.manaModel(st))
	best, name := 0.0, ""
	// #10322 (keep_answers_commanders.go): an instant answer kept for a
	// commander in the command zone whose next hit kills the bot has no
	// creature on the battlefield to price it by. It is the bot's game.
	reserve := p.cfg.KeepAnswersForLethalCommander && st.lethalCommanderWaiting()
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		v, mana, ok := p.heldRemovalPrice(st, c)
		if reserve && instantAnswer(c) && c.ManaCost != "" {
			if !ok {
				mana, ok = parseManaCost(c.ManaCost, 0), true
			}
			v = max(v, p.cfg.LethalBonus)
		}
		if !ok || v <= 0 || !costLeavesHeld(base, tax, mana) {
			continue
		}
		if k := holdRemovalShare * v; k > best {
			best, name = k, c.Name
		}
	}
	return best, name
}
