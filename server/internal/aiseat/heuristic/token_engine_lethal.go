package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// token_engine_lethal.go is Config.PriceLethalTokenEngine (#6719): an
// opposing token maker whose next activation kills the bot through its
// controller's own creature-enter damage is priced as what kills the bot.
//
// In judged-155507c1-1321-s1 the bot was at 6 life facing Krenko, Mob
// Boss beside Purphoros, God of the Forge and Witty Roastmaster: four
// Goblins next turn, 3 damage for each. Krenko was priced as a 3/3 and the
// bot cast Garruk's Uprising.
//
// Only what is certain without mana counts: a {T} activation with no mana,
// life, discard or sacrifice cost, the creature tokens it declares
// (creature_tokens, or the count of tokens_per_controlled on the board
// now), and the declared damage_each_opponent of each creature_enter_payoff
// row that controller has. When that damage reaches the bot's life the
// source is priced at least tokenEngineFloor times LethalClockFloor, the
// price of a commander one hit from lethal (removal_threat.go): a blocker
// stops the commander's hit, and nothing on the board stops this. The payoffs are not: any one of them may
// leave the rest lethal, and the maker is what they share. Instant removal
// at the maker is not held for an opponent's turn (hold_removal.go): the
// hold weighs only half its price against what the mana develops.

// tokenEngineFloor is the multiple of LethalClockFloor a lethal token
// engine's removal is worth at least.
const tokenEngineFloor = 1.5

// enterDamageOf is the declared damage each creature entering under seat's
// control deals to each of its opponents.
func (st *state) enterDamageOf(seat string) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.CreatureEnterPayoff != nil {
				n += r.Purpose.CreatureEnterPayoff.DamageEachOpponent
			}
		}
	}
	return n
}

// freeTokensOf is the most creature tokens one free {T} activation of c
// makes with the board as it is.
func (st *state) freeTokensOf(c *protocol.CardView) int {
	best := 0
	for i := range c.ActivatedAbilities {
		a := &c.ActivatedAbilities[i]
		if a.Purpose == nil || !a.TapCost || a.ManaCost != "" || a.SacrificeSelf || a.LifeCost > 0 || a.EnergyCost > 0 || a.MillCost > 0 ||
			a.DiscardCostN > 0 || a.SacrificeLabel != "" {
			continue
		}
		n := a.Purpose.CreatureTokens
		if sub := a.Purpose.TokensPerControlled; sub != "" {
			for j := range st.view.Battlefield.Cards {
				x := &st.view.Battlefield.Cards[j]
				if x.Controller == c.Controller && isCreature(x) && isType(x, sub) {
					n++
				}
			}
		}
		best = max(best, n)
	}
	return best
}

// tokenEngineLethal reports whether opposing permanent c kills the bot
// with its next activation.
func (st *state) tokenEngineLethal(cfg Config, c *protocol.CardView) bool {
	if !cfg.PriceLethalTokenEngine || c == nil || c.Controller == st.me || st.seat == nil || st.seat.Life <= 0 || c.Unimplemented {
		return false
	}
	n := st.freeTokensOf(c)
	return n > 0 && n*st.enterDamageOf(c.Controller) >= st.seat.Life
}
