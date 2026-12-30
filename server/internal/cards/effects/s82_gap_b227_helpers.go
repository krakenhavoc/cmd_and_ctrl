package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap_b227_helpers.go — shared shapes of the GAP batch 227 cards
// (#5948): Backgrounds that grant an end-step or upkeep trigger gated on
// something that happened this turn. A file of its own, so concurrent
// batches never collide.

// InterveningIfYou narrows a trigger to an intervening "if" (CR 603.4) about
// its controller: it triggers only while `test` holds for the controller and
// does nothing if it has stopped holding as the ability resolves. `name`
// words the condition for the footprint. `test` is a CondBoard's: it never
// reads a life total or a hand, which is what InterveningIfPlayers is for.
func InterveningIfYou(name string, test func(g *game.Game, you uuid.UUID) bool, t game.TriggeredAbility) game.TriggeredAbility {
	return interveningIfYou(CondBoard{Name: name, Test: func(ctx *Context) bool {
		return test(ctx.Game, ctx.Controller())
	}}, test, t)
}

// interveningIfYou checks `test` for the source's controller as the
// ability triggers, and `cond`, the same test, as it resolves.
func interveningIfYou(cond Condition, test func(g *game.Game, you uuid.UUID) bool, t game.TriggeredAbility) game.TriggeredAbility {
	// #8687: the wrapped condition is no longer Self, so the registry could
	// not see that the row is still its own entry's alone.
	t.Enters = IsWhenThisEntersRow(t)
	// trig184: the wrapped condition is an "and", so a row that saw only
	// its own object's damage still does (Kiyomaro, First to Stand).
	t.DamageWatch.BySelf = t.DamageWatch.BySelf || DamageBySelfOf(t)
	when := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return source != nil && test(g, source.Controller) && (when == nil || when(ev, source, lki, g))
	}
	return InterveningIf(cond, t)
}

// ASourceYouControlledDealtAtLeastDamageThisTurn is "a source you controlled
// dealt N or more damage this turn" (Dragon Cultist): one source's damage
// this turn, to anything, added up under the player who controlled it as it
// dealt it (Game.SourceDealtAtLeastThisTurnForEffect).
func ASourceYouControlledDealtAtLeastDamageThisTurn(g *game.Game, you uuid.UUID, n int) bool {
	return g.SourceDealtAtLeastThisTurnForEffect(you, n)
}
