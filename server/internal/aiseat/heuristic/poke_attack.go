package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// poke_attack.go is Config.HoldRemovalThroughPokes (#6700): held instant
// removal is not spent because its pick pokes the bot.
//
// hold_removal.go keeps instant creature removal for the end step before
// the bot's turn, and lets it go at once when the pick attacks the bot,
// since the kill then also saves the hit. It did not ask what the hit was
// worth. In judged-199558c5-208-s2 the bot, on 40 life on turn 2, spent
// Infernal Grasp (two mana, a card and 2 life) on a 1/1 Goldvein Hydra to
// stop 1 damage, with two more opponents' turns to come before its own.
//
// So an attack releases the removal only when the hit is worth answering:
// when the life it takes, on the bot's life curve on top of the rest of
// the attack (attackerSaved), is priced above PassThreshold, the least the
// bot acts for. At 12 life or more that is 3 damage. A smaller hit is held
// as the same creature staying home would be, so every other release still
// applies, the end step before the bot's turn first of them.
//
// A hit that does more than its damage is never a poke: poison, a blocker
// of the bot's in the fight, an Aura or Equipment on the attacker, or a
// row of its controller's that fires on combat damage to a player. Nor is
// an attack at one of the bot's planeswalkers. Damage spells are not held
// through one (keep_answers.go's reason: a Gut Shot that kills a 1/1 kills
// no Sheoldred later).
//
// The hold is for a card about to be spent on the poker. When the same card
// has a much better held pick (held_pick.go), the window sends it there as
// before (held-pick-7902cea1-883-s0: Swords to Plowshares at a 12/12 Ghalta
// while a 2/4 attacks), since a held answer often never fires (#6770).

// holdsThroughPoke reports whether m, priced v, is held instant removal
// that only its pick's poke at the bot would let go
// (Config.HoldRemovalThroughPokes).
func (p *Policy) holdsThroughPoke(st *state, m legal.Move, v float64) bool {
	if !p.cfg.HoldRemovalThroughPokes || p.lastWindow(st, m) || !p.holdsCreatureRemoval(st, m, true) {
		return false
	}
	_, better := p.bestPickOf(st, m, v)
	return !better
}

// pokes reports whether c's attack at the bot is too small to spend
// removal on.
func (p *Policy) pokes(st *state, c *protocol.CardView) bool {
	saved, ok := p.attackerSaved(st, c.InstanceID)
	if !ok || saved > p.cfg.PassThreshold || hasKeyword(c, "double strike") {
		return false
	}
	return toxic(c) == 0 && !hasKeyword(c, "infect") && len(blockersOn(st, c.InstanceID)) == 0 && !st.hitPays(c)
}

// hitPays reports whether attacker c's combat damage to a player may do
// more than the damage: an attachment on c, c a Ninja, or a declared
// combat-damage row on anything c's controller has.
func (st *state) hitPays(c *protocol.CardView) bool {
	if hitTriggers(c) > 0 {
		return true
	}
	for i := range st.view.Battlefield.Cards {
		x := &st.view.Battlefield.Cards[i]
		if x.AttachedTo != nil && x.AttachedTo.ID == c.InstanceID {
			return true
		}
		if x.Controller != c.Controller {
			continue
		}
		for _, r := range x.AbilityRows {
			if r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player" {
				return true
			}
		}
	}
	return false
}

// dealsDamage reports whether pick t of a cast is a damage pick.
func dealsDamage(card *protocol.CardView, cp castParams, t targetRef) bool {
	e := castEntryFor(card, cp, t)
	return e != nil && (e.Damage > 0 || e.DamageIsX || e.DamagePerTapped > 0)
}
