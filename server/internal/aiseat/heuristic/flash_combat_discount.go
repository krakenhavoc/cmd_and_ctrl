package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_combat_discount.go is Config.FlashHoldReleasesCombatDiscount
// (#8218): the flash hold does not pass a card that only this combat
// makes affordable.
//
// holdsFlash (flash_hold.go, #6680) holds a flash creature in every
// instant-speed window for the end step before the bot's turn, on the
// premise that the end step offers it again. A cost that drops only while
// creatures attack breaks that premise: Ancient Stone Idol costs {1} less
// for each attacking creature, whoever controls it, and the end step
// offers it at its printed {10}. data91's seed 9191202, rounds 10 and 11:
// at 21 and then 18 life with 4 of 8 lands untapped, the Idol was offered
// at {4} through another seat's six-creature attack, priced +16.12 in
// every combat step, and held each time. After combat it was never on
// offer again, and the seat died in round 12 with it in hand.
//
// So with the switch on, a held flash card offered below its printed
// mana cost by exactly the number of creatures attacking, at least two,
// is not held when the bot's available mana pays the offered cost but not
// the printed one: no later window offers it. The bot's view carries no
// cost modifier, so the count is what tells a discount per attacker from
// a standing one: Stonybrook Banneret's {1} off a Merfolk spell lasts
// past combat (data91's 9191201 replay cast Singer of Swift Rivers in
// combat on that until the count was required). A discount the bot could
// pay past (its mana covers the printed cost too) keeps the hold, and so
// does any discount outside combat. Off (BaselineConfig, and
// `heuristic-without:FlashHoldReleasesCombatDiscount` in the arena) the
// hold stands, as before.

// flashCombatDiscount reports whether the flash cast m of card is
// affordable only at this combat's discount (see the file comment).
func (p *Policy) flashCombatDiscount(st *state, m legal.Move, card *protocol.CardView) bool {
	if !p.cfg.FlashHoldReleasesCombatDiscount || card == nil || m.Cost == nil || m.Cost.Mana == "" || card.ManaCost == "" {
		return false
	}
	now, printed := parseManaCost(m.Cost.Mana, 0), parseManaCost(card.ManaCost, 0)
	off := printed.total() - now.total()
	if off < 2 || off != st.attackingCreatures() {
		return false
	}
	base := st.manaAvailable(p.manaModel(st))
	return canPay(base, now) && !canPay(base, printed)
}

// attackingCreatures is how many creatures on the battlefield are
// attacking.
func (st *state) attackingCreatures() int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		if st.view.Battlefield.Cards[i].AttackingTarget != "" {
			n++
		}
	}
	return n
}
