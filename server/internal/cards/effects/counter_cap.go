package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// counter_cap.go — builders for the S82 counter-cap-and-turn-start-untapped
// seam (Rasputin Dreamweaver).

// CounterCap is "<this permanent> can't have more than n <kind> counters on
// it": a layer-6 static of the permanent on itself that writes
// Characteristic.CounterCapKind / CounterCap. The engine removes the excess
// as a state-based action (CR 122.4, 704.5r); a permanent that loses its
// abilities loses the cap with them.
func CounterCap(kind string, n int, label string) game.StaticAbility {
	return game.StaticAbility{
		Label:     label,
		Layer:     game.Layer6Ability,
		AppliesTo: SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.CounterCapKind = kind
			c.CounterCap = n
		},
	}
}

// SourceStartedTheTurnUntapped is the intervening "if <this permanent>
// started the turn untapped" (CR 603.4): the source is on the battlefield as
// the same object that was there, untapped, as the turn began, before its
// untap step (game.StartedTurnUntappedForEffect).
var SourceStartedTheTurnUntapped = CondBoard{
	Name: "this permanent started the turn untapped",
	Test: func(ctx *Context) bool {
		return ctx.Game.StartedTurnUntappedForEffect(ctx.Source())
	},
}
