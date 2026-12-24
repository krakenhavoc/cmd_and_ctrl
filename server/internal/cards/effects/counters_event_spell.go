package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// CountersThatSpell marks cast-trigger row t as one that counters the
// spell whose cast triggered it (game.TriggeredAbility.CountersEventSpell,
// #7855), so the stack view names that spell.
func CountersThatSpell(t game.TriggeredAbility) game.TriggeredAbility {
	t.CountersEventSpell = true
	return t
}
