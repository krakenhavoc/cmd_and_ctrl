package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_shield.go is #7116's Config.HoldCommanderShields: a shield is
// held against commander damage, and a flash creature can be one.
//
// lethalAttackReach (attack_bounce_hold.go) read an opponent's attack by
// the bot's life alone. At 17 life with 14 commander damage from an
// unblockable 7/8 Morska, mkc-blame-game tapped out for Endbringer with
// Selfless Squire in hand and died to the 21st point (54206 A, T8). Two
// things kept the Squire's mana from being held: Morska's 10 power did
// not reach 17 life, and holdCards took instants only.
//
// With the switch on, an opposing commander whose next hit reaches the
// lethal commander damage (cmdrKills, cmdr_crack.go) and that the bot's
// untapped creatures cannot block is a lethal attack, and a flash
// permanent that declares ShieldsController is a hold card worth the game
// it saves at holdLethalChance. Such a creature is then released, and
// credited with shieldLethalSave, once the combat damage coming at the
// bot kills it.

// cmdrHitReach reports whether an opposing commander can connect next
// turn for lethal commander damage. Life the bot can't lose does not
// help it (CR 903.10a counts the damage dealt).
func (st *state) cmdrHitReach() bool {
	var home []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && !c.Tapped {
			home = append(home, c)
		}
	}
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if !isCreature(a) || hasRestriction(a, "cant_attack") || !st.cmdrKills(a) {
			continue
		}
		if st.cmdrCrackLethal([]*protocol.CardView{a}, home) {
			return true
		}
	}
	return false
}

// flashShield reports whether card is a flash permanent that keeps combat
// damage from killing its controller as it enters.
func (p *Policy) flashShield(card *protocol.CardView) bool {
	return p.cfg.HoldCommanderShields && card != nil && card.Purpose != nil && card.Purpose.ShieldsController &&
		isPermanentSpell(card) && hasKeyword(card, "flash")
}

// flashShieldSaves reports whether cast m is a flash shield and the
// combat damage coming at the bot kills it.
func (p *Policy) flashShieldSaves(st *state, m legal.Move) bool {
	if !p.cfg.HoldCommanderShields || !p.cfg.FlashShieldPricesBigHits || m.Kind != legal.KindCast || !st.blocksKnown(false) {
		return false
	}
	cp := decode[castParams](m.Params)
	return p.flashShield(st.castCard(cp)) && st.combatKills(nil, 0)
}

// flashShieldValue is flashShieldSaves' credit on a cast's price, or
// flashShieldPrevents' when the hit doesn't kill.
func (p *Policy) flashShieldValue(st *state, m legal.Move) float64 {
	if p.flashShieldSaves(st, m) {
		return shieldLethalSave
	}
	return p.flashShieldPrevents(st, m)
}

// flashShieldPrevents is #10373: a flash shield cast after blocks
// against combat damage that doesn't kill the bot.
//
// The credit above was the game or nothing. On 21 life, taking 10 from
// Zinnia and two first-strike Phyrexian Golems with Selfless Squire and
// four lands open, mkc-deep-clue-sea held the Squire at +1.68 ("hold for
// an opponent's turn"), took all 10, flashed it in at the next end step
// as a 1/1, and died the round after to 5 and 5 (seed 16010001, F1
// table, round 8, seq 1480). Cast after blocks, the Squire keeps the 10
// life and, by its second ability, becomes an 11/11.
//
// So under Config.FlashShieldPricesBigHits, once blocks are known and the combat damage
// coming at the bot (combatDamageComing) is at least the shield's mana
// value, the cast is credited with the life it keeps, at the life curve
// (Weights.LifeCostValue), and, for a creature that declares
// GrowsFromPreventedDamage, with the body it grows into: a +1/+1 counter
// a point. A smaller hit keeps the hold, so the Squire still waits for a
// bigger attack later in the round or the end step before the bot's
// turn. Zero when the hit kills (flashShieldSaves prices that) or the bot
// can't lose life.
func (p *Policy) flashShieldPrevents(st *state, m legal.Move) float64 {
	if !p.cfg.HoldCommanderShields || !p.cfg.FlashShieldPricesBigHits || m.Kind != legal.KindCast || !st.blocksKnown(false) || st.myEval.CantLoseLife {
		return 0
	}
	card := st.castCard(decode[castParams](m.Params))
	if !p.flashShield(card) {
		return 0
	}
	dmg, lethal := st.combatDamageComing()
	if lethal || dmg <= 0 || dmg < manaValue(card.ManaCost, 0) {
		return 0
	}
	v := st.w.LifeCostValue(st.myEval.Life, dmg)
	if card.Purpose.GrowsFromPreventedDamage && isCreature(card) {
		body := *card
		body.Power += dmg
		body.Toughness += dmg
		v += st.w.CreatureValue(&body) - st.w.CreatureValue(card)
	}
	return v
}
