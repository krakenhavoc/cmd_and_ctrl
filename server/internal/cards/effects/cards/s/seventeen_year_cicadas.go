package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// 17-Year Cicadas — Sorcery {7}{W} (Unknown Event, S82 gap batch f050, #6479):
//
//	"Create ten 1/1 white Insect creature tokens with flying. Exile 17-Year
//	 Cicadas with seventeen time counters on it.
//	 Suspend 17—{0}
//	 Whenever you cast a spell, if this card is suspended, remove a time
//	 counter from it."
//
// Suspended Sentence's shape: the tokens, then the spell exiles itself with
// seventeen time counters (it is suspended from then, CR 702.62b, and comes back
// at the last counter). The extra clause is a trigger that works from exile:
// whenever its owner casts a spell, if the card is suspended as it triggers and
// again as it resolves (CR 603.4), one time counter comes off, the same removal
// that Greater Gargadon's ability makes, so the last counter cast it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "dcbf8d0d-a5a8-4dc2-828f-25ccfe87fe0f",
		Name:           "17-Year Cicadas",
		Completeness:   effects.CompletenessFull,
		Purpose:        game.Purpose{Tokens: 10},
		SpecialActions: []game.SpecialAction{effects.Suspend(17, "{0}")},
		OnResolve: effects.ResolveSteps(
			effects.CreateToken{Template: effects.TokenCard("1/1 white Insect with flying"), N: 10},
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.Cmdr2S40ExileWithTimeCounters(ctx, 17)
			}),
		),
		Triggered: []game.TriggeredAbility{
			effects.InExile(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventCast && ev.Actor == source.Owner && game.CardIsSuspended(*source)
			}, "17-Year Cicadas — remove a time counter from it", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ref, ok := ctx.SourceRef()
				if !ok {
					return nil
				}
				z := g.FindCardZoneForEffect(ref.ID)
				if z == nil || z.Kind != game.ZoneExile {
					return nil
				}
				c, ok := g.LookupCardForEffect(ref.ID)
				if !ok || c.ObjectEpoch != ref.Epoch || !game.CardIsSuspended(c) {
					return nil
				}
				return g.AddCounterForEffect(ref.ID, game.CounterTime, -1)
			})),
		},
	})
}
