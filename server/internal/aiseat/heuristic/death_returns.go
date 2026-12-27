package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// death_returns.go is Config.RemovalSeesDeathReturns (#8665): a kill of an
// opposing creature that comes back after it dies is worth only a share of
// the creature.
//
// keptPickPrice (destroy_kept_picks.go, #8222) discounted a destroy at a
// creature that returns by itself, but read only a triggered row that
// declares returns_source (Bloodghast). Undying (CR 702.93a) and persist
// (CR 702.79a) are keywords the engine derives its triggers from, not rows,
// so Murder at Geralf's Messenger was priced at the whole body, and above
// an equal creature, since CreatureValue adds the keyword's bonus. A
// declared damage pick that kills (damageCardValue) read no return at all:
// Lightning Bolt at Kitchen Finks, or at Bloodghast.
//
// With the switch, a creature returnsAfterDeath reads (clamp_host.go:
// undying with no +1/+1 counter, persist with no -1/-1 counter, or a
// returns_source row; never a token) keeps at most IndestructibleShare of
// a destroy's or a damage kill's price. An exile or a bounce is no death
// and keeps the whole price, as before.

// returnsAfterDeathFor is returnsAfterDeath behind the switch, and
// returnsByItself without it, which is what keptPickPrice read before.
func returnsAfterDeathFor(cfg Config, c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	if cfg.RemovalSeesDeathReturns {
		return returnsAfterDeath(c)
	}
	return returnsByItself(c)
}

// killKeptValue is a damage kill's price v at opposing creature c:
// IndestructibleShare of it when c comes back after it dies (#8665), or
// when a shield takes the kill (killShielded, kill_shields.go, #8667).
func killKeptValue(cfg Config, c *protocol.CardView, v float64) float64 {
	if v <= 0 || c == nil {
		return v
	}
	if cfg.RemovalSeesDeathReturns && returnsAfterDeath(c) || cfg.RemovalSeesShields && killShielded(c) {
		return indestructibleShare * v
	}
	return v
}
