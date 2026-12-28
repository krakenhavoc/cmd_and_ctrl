package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// soc_b15_helpers.go — shared pieces of Secrets of Strixhaven Commander,
// batch 15 (#4834).

// socB15IsPrime reports whether n is a prime number (2, 3, 5, 7, 11, ...).
func SocB15IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

// socB15ModeYouGainLife is the "and you gain N life" step of a mode that
// first made its target player lose life (Collective Brutality, Witherbloom
// Command): a step of its own, so the gain waits for a prompt the life loss
// may ask (CR 608.2c).
func SocB15ModeYouGainLife(n int) Applier {
	return Instruction(func(ctx *Context) error {
		t, ok := ModeTarget(ctx, ctx.Occurrence())
		if !ok || t.Kind != game.TargetPlayer {
			return nil
		}
		return GainLife{Player: ctx.Controller(), Amount: n}.Apply(ctx)
	})
}

// socB15LandEnteredAndPrimeLands is Zimone, All-Questioning's intervening
// "if": a land entered the battlefield under `player`'s control this turn (the
// turn tally, bumped at the entry itself, so a land that has since left still
// counts) and `player` controls a prime number of lands now.
func SocB15LandEnteredAndPrimeLands(g *game.Game, player uuid.UUID) bool {
	return g.TurnTallyFor(player).LandsEntered > 0 && SocB15IsPrime(B03LandsControlled(g, player))
}

// socB15PrimoKey is the step record the ability kept before #9531.
const socB15PrimoKey = "zimone-all-questioning/before-primo"

// socB15PrimoWithLandCounters is "create Primo, the Indivisible, a legendary
// 0/0 green and blue Fractal creature token, then put that many +1/+1
// counters on it", where "that many" is the number of lands the controller
// controls as the ability resolves (CR 608.2h).
func SocB15PrimoWithLandCounters() Effect {
	return Do(createThenCountersSteps(socB15PrimoKey, "0/0 green and blue Fractal named Primo, the Indivisible", 1, func(ctx *Context) int {
		return B03LandsControlled(ctx.Game, ctx.Controller())
	})...)
}
