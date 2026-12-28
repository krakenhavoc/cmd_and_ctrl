package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// soc_b8_helpers.go — shared pieces for the eighth Secrets of Strixhaven
// Commander batch (#4834).

// socB8FractalWithCounters is "create a 0/0 green and blue Fractal
// creature token. Put N +1/+1 counters on it", N counted by `count` as the
// ability resolves. With N = 0 the Fractal is a 0/0 and dies to CR 704.5f.
//
// `key` is an on-disk identity (createThenCountersSteps).
func SocB8FractalWithCounters(key string, count func(ctx *Context) int) Effect {
	return Do(SocB8FractalWithCountersSteps(key, count)...)
}

// socB8FractalWithCountersSteps are the steps of socB8FractalWithCounters,
// for a spell that writes its OnResolve with ResolveSteps (Fractal Anomaly).
func SocB8FractalWithCountersSteps(key string, count func(ctx *Context) int) []Applier {
	return createThenCountersSteps(key, "0/0 green and blue Fractal", 1, count)
}

// createThenCountersSteps is "create <tokens> of <token>, then put N +1/+1
// counters on each". The counters are PUT on the token once it has entered, as printed,
// rather than entering with it, and they go on every token the creation
// landed, whatever it is called and whoever controls it (WithTheTokens):
// Divine Visitation's Angel, Chatterfang's Squirrel, a Hydra Crafty Cutpurse
// took.
//
// The second step does nothing in a resolution that starts now. Before #9531
// it put the counters on, finding the token by the event cursor and N filed
// under key, and a game saved between the two still finishes that way. It
// also keeps the later steps of these cards at their saved positions.
func createThenCountersSteps(key, token string, tokens int, count func(ctx *Context) int) []Applier {
	return []Applier{
		Instruction(func(ctx *Context) error {
			return CreateToken{
				Template: TokenCard(token), N: tokens,
				Then: WithTheTokens{Counters: count(ctx)}.Then(ctx, ctx.Controller()),
			}.Apply(ctx)
		}),
		Instruction(func(ctx *Context) error {
			rec := ctx.StepRecord(key)
			if len(rec.Ns) < 2 {
				return nil
			}
			return SocB19PutCountersOnNewTokens(ctx, key, rec.Ns[1])
		}),
	}
}

// socB8ExileTokensAtNextEndStep is a token creation's keyed tail that
// schedules "exile that token at the beginning of the next end step" over
// the tokens that landed (CR 603.7). An on-disk key.
func SocB8ExileTokensAtNextEndStep(key, label string) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		if len(o.IDs) == 0 {
			return nil
		}
		return ScheduleDelayedTrigger{
			At:         game.StepEnd,
			Controller: ctx.Controller(),
			Label:      label,
			Cards:      append([]uuid.UUID(nil), o.IDs...),
			Body:       ExileListedCardsBody,
		}.Apply(ctx)
	})
}

// HasteAndExileTokensAtNextEndStep is SocB8ExileTokensAtNextEndStep with
// "they gain haste" first (Rionya, Fire Dancer), `card` naming the card. An
// on-disk key.
func HasteAndExileTokensAtNextEndStep(key, card, label string) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		if len(o.IDs) == 0 {
			return nil
		}
		if err := TokensGainHaste(ctx, o.IDs, card); err != nil {
			return err
		}
		return ScheduleDelayedTrigger{
			At:         game.StepEnd,
			Controller: ctx.Controller(),
			Label:      label,
			Cards:      append([]uuid.UUID(nil), o.IDs...),
			Body:       ExileListedCardsBody,
		}.Apply(ctx)
	})
}

// socB8AttackingAnOpponentOf reports whether the creature is attacking a
// player who is an opponent of `player` — the player, not a planeswalker
// or battle that player controls or protects (CR 508.1b).
func SocB8AttackingAnOpponentOf(g *game.Game, player uuid.UUID, c game.Card) bool {
	if c.AttackingTarget == uuid.Nil || !g.IsOpponent(player, c.AttackingTarget) {
		return false
	}
	return EachOpponent(g, player, func(opp uuid.UUID) bool { return opp == c.AttackingTarget })
}
