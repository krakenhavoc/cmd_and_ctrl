package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// half_life_fog.go is #6770's Config.FogSavesHalfLife: a fog such as Take
// the Bait is cast against an attack that costs the bot half its life, and
// its mana is kept for one.
//
// combatDamageSave (shield_save.go) prices a prevention spell at the game
// when the damage kills the bot and at Weights.Life a point otherwise. At
// that rate 20 damage is 2.40, less 1.20 for the card, under
// InstantThreshold, so a fog was cast only against a lethal attack. The
// owner's decision of 2026-12-24: the bot casts Take the Bait against an
// attack that isn't lethal and costs it about half its life.
//
// "Half its life" is one test, costsHalfLife, in both windows:
//
//   - the life is the bot's life total as that window sees it, not its
//     starting life;
//   - the attack counts when its damage is at least halfLifeShare of that;
//   - CAST: the damage is the combat damage that reaches the bot once
//     blockers are declared: the unblocked attackers', and what tramples
//     over a block (combatDamageComing). Nothing is counted before blocks;
//   - HELD: nothing has attacked yet, so the damage is attackReach's
//     estimate (declared_life.go): the most that one opponent's creatures
//     deal the bot, with half of their non-evasive power blocked when the
//     bot has a creature. Attacks by two opponents are not added up.
//
// Damage to the bot's planeswalkers and commander damage short of lethal
// are not counted.
//
// By the owner's second decision that day it covers every such fog, not
// only Take the Bait. They are fullShieldSpell's: a spell that declares
// `prevent` and ShieldsController. Neither `survive` nor `protect` may be declared, so
// Teferi's Protection is still kept for a wipe or a lethal attack. A fog
// that can't be cast in the bot's main phase (Take the Bait: "only during
// combat on an opponent's turn") is not on offer there, so holdCards reads
// it from the hand, as it reads a counterspell. Until now it was held in no
// main phase, not even against a lethal board.

// halfLifeShare is the part of the bot's life total an attack must cost
// for a fog to be worth its card and its mana.
const halfLifeShare = 0.5

// halfLifeSave is what a fog saves against such an attack that does not
// kill the bot. Less the card it is 2.80: over InstantThreshold, so it is
// cast. Held at holdLethalChance it is 1.12: more than a mana sink's or an
// equip's flat price, less than a play that develops the board.
const halfLifeSave = 4.0

// costsHalfLife reports whether dmg is at least halfLifeShare of the bot's
// life total.
func (st *state) costsHalfLife(dmg int) bool {
	return dmg > 0 && st.myEval != nil && !st.myEval.CantLoseLife && float64(dmg) >= halfLifeShare*float64(st.myEval.Life)
}

// halfLifeFog reports whether card is a spell Config.FogSavesHalfLife
// prices: a fullShieldSpell, and with Config.HalfLifePlainFogs a plain
// fog too (plainFog).
func (p *Policy) halfLifeFog(card *protocol.CardView, cp castParams) bool {
	if !p.cfg.FogSavesHalfLife || !p.cfg.PriceShieldSaves || !p.shieldSpell(card, cp) ||
		card.Purpose.Declares("survive") || card.Purpose.Declares("protect") {
		return false
	}
	return fullShieldSpell(card, cp) || p.cfg.HalfLifePlainFogs && plainFog(card, cp)
}

// plainFog reports whether card is a fog that declares nothing beside its
// defensive answers (#8145): isShieldSpell's, declaring `prevent`. Fog,
// Holy Day, Moment's Peace and Riot Control declare `prevent` and no
// ShieldsController, which the catalog sets only on a fog that also
// declares something else (Take the Bait's `combat_grant`), so
// fullShieldSpell turned them away and the owner's half-life price never
// reached them. In data88's seed 8888100 the bot held Riot Control at 26
// life against 18 damage (+0.90, under InstantThreshold), at 8 against 7,
// and died at 1. combatDamageSave already reads such a spell's `prevent`
// as preventing the combat damage coming at the bot.
func plainFog(card *protocol.CardView, cp castParams) bool {
	return isShieldSpell(card, cp) && card.Purpose.Declares("prevent")
}

// halfLifeFogHold is a fog's hold: its value when cast and the chance it
// is, against the largest attack one opponent can make before the bot's
// next turn. Zero when that costs less than half the bot's life.
func (p *Policy) halfLifeFogHold(st *state) (float64, float64) {
	if p.heldLethalReach(st) {
		return shieldLethalSave - st.w.Hand, holdLethalChance
	}
	if st.costsHalfLife(p.heldAttackReach(st)) {
		return halfLifeSave - st.w.Hand, holdLethalChance
	}
	return 0, 0
}
