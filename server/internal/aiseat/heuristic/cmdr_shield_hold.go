package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cmdr_shield_hold.go is #7116's two switches on the shield hold of
// HoldUpMana (holdup.go).
//
// Config.HoldReadsCommanderDamage. The hold read a coming lethal attack
// by life alone (lethalAttackReach). On #3615's precon tables (54206 A
// T8, round data22) mkc-blame-game sat at 17 life with 14 commander
// damage from Morska, a 7/8 nobody could block; the table's 10 power did
// not reach 17, so the hold saw nothing and the seat cast Endbringer,
// tapped out, and died to Morska's 21st point. With the switch on, an
// opposing commander whose next hit kills the bot by commander damage
// (cmdrKills, as cmdr_crack.go reads it for the crack-back) is a lethal
// attack too, when it would connect: the bot has no creatures, or the
// commander is evasive, the half-blocked reading lethalAttackReach
// already makes of power.
//
// Config.FlashShieldHolds. holdCards took instants only, and a shield
// had to be a nonpermanent spell (isShieldSpell), so Selfless Squire
// ({3}{W}, flash, "prevent all damage that would be dealt to you this
// turn", declaring `prevent` and `makes_blocker`) was a plain creature
// cast at +1.68 in that same window, below Endbringer. With the switch
// on, a flash permanent whose purpose declares `prevent` or `survive` is
// a shield hold card, priced like a shield instant against a lethal
// attack (and, for `survive`, a wipe) but without the card's price: cast,
// it stays as a body. And in an opponent's combat, once blockers are
// declared, its cast adds what it saves (shieldSaveOf, the combat damage
// a `prevent` stops), and flash_hold.go does not hold it for the end
// step while it saves something.

// cmdrAttackReach reports whether an opposing commander on the
// battlefield kills the bot by commander damage with its next hit, and
// would connect: the bot has no creatures, or the commander is evasive.
func (st *state) cmdrAttackReach() bool {
	if st.myEval == nil || st.seat == nil {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !isCreature(c) || !st.cmdrKills(c) {
			continue
		}
		if st.myEval.CreatureCount == 0 || evasive(c) {
			return true
		}
	}
	return false
}

// isFlashShield reports whether card is a permanent spell with flash
// whose purpose declares `prevent` or `survive`.
func isFlashShield(card *protocol.CardView) bool {
	if card == nil || !isPermanentSpell(card) || !hasKeyword(card, "flash") || card.Modes != nil {
		return false
	}
	return card.Purpose.Declares("prevent") || card.Purpose.Declares("survive")
}

// flashShieldHoldValue is what a flash shield in hand is expected to save
// before the bot's next turn, as its value when cast and the chance it
// is (shieldHoldValue's reading): a lethal attack for `prevent` and
// `survive`, a wipe of the bot's nonland permanents for `survive` alone.
// The card is not charged: cast, it stays on the battlefield.
func (p *Policy) flashShieldHoldValue(st *state, card *protocol.CardView) (float64, float64) {
	wipe, lethal := 0.0, 0.0
	var board float64
	if card.Purpose.Declares("survive") {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && !isLand(c) {
				board += st.permanentValue(c)
			}
		}
		for _, o := range st.opps {
			if o.Hand >= holdWipeHand {
				wipe = holdWipeChance
			}
		}
	}
	if p.lethalAttackReach(st) {
		lethal = holdLethalChance
	}
	saved := wipe*board + lethal*shieldLethalSave
	chance := wipe + lethal
	if chance <= 0 || saved <= 0 {
		return 0, 0
	}
	return saved / chance, chance
}

// flashShieldSaves reports whether card is a flash shield that saves
// something cast now (Config.FlashShieldHolds).
func (p *Policy) flashShieldSaves(st *state, card *protocol.CardView) bool {
	if !p.cfg.FlashShieldHolds || !isFlashShield(card) || st.shieldOnStack() {
		return false
	}
	v, _ := p.shieldSaveOf(st, card, castParams{})
	return v > 0
}

// flashShieldValue is what cast move m saves when it casts a flash
// shield (Config.FlashShieldHolds): shieldSaveOf's price, on top of the
// cast's own. Zero for any other move.
func (p *Policy) flashShieldValue(st *state, m legal.Move) float64 {
	if !p.cfg.FlashShieldHolds || m.Kind != legal.KindCast {
		return 0
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if !isFlashShield(card) || st.shieldOnStack() {
		return 0
	}
	v, _ := p.shieldSaveOf(st, card, cp)
	return v
}
