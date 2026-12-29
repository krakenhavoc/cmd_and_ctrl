package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_keeps_shield.go is Config.LifeKeepsShield (#9985): the life a
// confirm asks to keep a card is paid when that card is the shield that
// keeps the bot alive through the next attack.
//
// Sylvan Library's "pay 4 life to keep it?" was priced by costValue of
// the life, and since #9036 (confirm_life_attack.go) at the life the next
// attack leaves. Nothing read the card. In look24's seed 2424100 (round
// 7) wubrg-dragons sat on 8 life in its draw step, with 16, 15 and 11
// power across the table. Sylvan offered Teferi's Protection, the bot put
// it back on top, and it died to the next swing. Put back, a card is the
// next one drawn, which comes after the attack that kills the bot, so the
// decline saved 4 life the bot was about to lose anyway.
//
// With the switch on, the accept is worth what a shield that stops lethal
// damage saves (shieldLethalSave, as wardSurviveValue prices a ward that
// keeps the bot alive) when all of these hold:
//   - the confirm keeps a card (AcceptKeepsCard), named in its prompt,
//     that is in the bot's hand;
//   - the card is an instant-speed shield that prevents combat damage to
//     the bot, as heldCombatFog reads one: shieldSpell, declaring
//     `prevent`, not stamped `cant_cast`;
//   - the bot's mana pays for it, colour by colour, now: the prompt comes
//     in the bot's draw step, before any of the turn's mana is spent;
//   - the next attack is lethal (heldLethalReach), on the bot's life now;
//   - the life paid leaves the bot alive.
//
// Only the bot's own hand and the battlefield are read.

// lifeKeepsShieldValue is the price of a keep confirm's accept branch when
// the card kept is the shield against a lethal attack. ok is false when
// this rule does not apply.
func (p *Policy) lifeKeepsShieldValue(st *state, ch *protocol.PendingChoiceView, cost legal.MoveCost) (float64, string, bool) {
	if !p.cfg.LifeKeepsShield || ch == nil || !ch.AcceptKeepsCard || cost.Life <= 0 || st.myEval == nil {
		return 0, "", false
	}
	if cost.Life >= st.myEval.Life || st.myEval.CantLoseLife || p.ownTurnNext(st) {
		return 0, "", false
	}
	card := st.keptCard(ch)
	if card == nil || !p.castableShield(st, card) || !p.heldLethalReach(st) {
		return 0, "", false
	}
	return 1 + shieldLethalSave, "confirm: keep the shield, the next attack is lethal", true
}

// keptCard is the card in the bot's hand a keep confirm names in its
// prompt ("Sylvan Library — Teferi's Protection: pay 4 life to keep it?"),
// or nil.
func (st *state) keptCard(ch *protocol.PendingChoiceView) *protocol.CardView {
	_, asked, ok := strings.Cut(ch.Reason, " — ")
	if !ok {
		return nil
	}
	if asked, _, ok = strings.Cut(asked, ": pay "); !ok || asked == "" {
		return nil
	}
	if st.seat == nil {
		return nil
	}
	for i := range st.seat.Hand.Cards {
		if c := &st.seat.Hand.Cards[i]; c.Name == asked {
			return c
		}
	}
	return nil
}

// castableShield reports whether card is an instant-speed shield against
// combat damage to the bot that its mana pays for now.
func (p *Policy) castableShield(st *state, card *protocol.CardView) bool {
	if !instantSpeed(card) || card.CantCast != "" || card.ManaCost == "" {
		return false
	}
	if !p.shieldSpell(card, castParams{}) || !card.Purpose.Declares("prevent") {
		return false
	}
	_, ok := payMana(st.manaAvailable(p.manaModel(st)), parseManaCost(card.ManaCost, 0), nil)
	return ok
}
