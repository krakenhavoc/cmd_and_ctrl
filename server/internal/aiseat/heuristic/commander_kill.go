package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// commander_kill.go is Config.CommanderKillByRecast (#7316): an opposing
// commander the bot's combat damage division can kill counts at what the
// death costs its owner.
//
// damage_kills.go priced each killed blocker as a removal target, and
// net_removal.go caps an opposing commander there at 2 × CommanderTax and
// one turn of its body, because it comes back. That cap suits the choice it
// was written for, whether to spend a card on it. A division spends
// nothing: it only says which blockers die, and the cap put a 13/15 Mirko
// below a 2/1 and a Zombie token (judged-41d8b2be-2253-s3), and a Meren
// whose next cast costs ten mana below a Warren Soultrader
// (judged-54a793ea-2392-s2).
//
// With the switch on, such a commander counts at
//
//	SpellPerMana × (mana value + 2 × casts so far) + the worth of its
//	counters + one turn of it
//
// on the removal's scale, never above its uncapped price nor below its
// capped one. The next cast costs {2} more for each earlier cast from the
// command zone (CR 903.8), and counters do not follow a card that changes
// zones (CR 122.2). A cheap commander cast once can still be worth less
// than the other blocker.

// commanderCastsOf is how many times commander c has been cast from the
// command zone by its owner.
func (st *state) commanderCastsOf(c *protocol.CardView) int {
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == c.Owner {
			return st.view.Seats[i].CommanderCasts[c.InstanceID]
		}
	}
	return 0
}

// blockerKillValue is what killing opposing blocker b is worth in a
// division of the bot's combat damage: its removal price, or for a
// commander that comes back what the recast costs its owner, plus what its
// own destroy ability threatens.
func (st *state) blockerKillValue(cfg Config, b *protocol.CardView) float64 {
	capped := st.cardTargetValue(cfg, b.InstanceID)
	// #7641 (kill_ability_threat.go): the bot's permanent it threatens.
	threat := st.abilityThreat(cfg, b)
	if !cfg.CommanderKillByRecast || !cfg.NetRemoval || !b.IsCommander || b.Owner != b.Controller {
		return capped + threat
	}
	open := cfg
	open.NetRemoval = false
	full := st.cardTargetValue(open, b.InstanceID)

	fresh := copyBody(b)
	back := cfg.SpellPerMana * float64(manaValue(b.ManaCost, 0)+2*st.commanderCastsOf(b))
	back += max(st.w.CreatureValue(b)-st.w.CreatureValue(&fresh), 0)
	back += cfg.DamageToOpponent*float64(max(b.Power, 0)) + st.commanderEngineTurn(cfg, b)
	back *= cfg.RemovalConfidence * st.removalBoost(cfg, b)
	return max(capped, min(full, back)) + threat
}
