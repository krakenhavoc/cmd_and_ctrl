package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Day of the Dragons — Enchantment {4}{U}{U}{U} (Kaldheim Commander, S82 older-set gap c006, #5506):
//
//	"When this enchantment enters, exile all creatures you control. Then create
//	 that many 5/5 red Dragon creature tokens with flying.
//	 When this enchantment leaves the battlefield, sacrifice all Dragons you
//	 control. Then return the exiled cards to the battlefield under your control."
//
// Two linked triggers (CR 607.2a), after Worldgorger Dragon. The enters trigger
// exiles every creature its controller controls in one move and, from the move's
// keyed tail, creates as many Dragons as creatures went (tokens exiled count, and
// cease to exist there). The leaves trigger sacrifices every Dragon its
// controller controls, tokens and Dragon cards alike (read through the layers),
// and then, from the sacrifice's keyed tail, returns the cards that ability
// exiled and that are still in exile, as one entry, under the leaves trigger
// controller's control rather than their owners'. If the enchantment leaves
// before its enters trigger resolves, nothing is linked and the creatures stay
// exiled, as the rules have it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c4df259a-cdd4-420a-8e3d-7b69da5c9f6f",
		Name:         "Day of the Dragons",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(dayOfTheDragonsExileLabel, effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				return effects.ExileAllMatching{
					Match: func(_ *game.Game, caster uuid.UUID, c game.Card) bool {
						return c.Controller == caster && c.IsCreature()
					},
					Linked:   true,
					ThenTail: ctx.ItemTail(dayOfTheDragonsMakeDragons),
				}.Apply(ctx)
			}))),
			effects.WhenThisLeaves("Day of the Dragons — sacrifice all Dragons you control, then return the exiled cards to the battlefield under your control",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					g := ctx.Game
					g.RecomputeLayersIfStaleLocked()
					dragon := ctx.TextSubtype("Dragon")
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == ctx.Controller() && c.IsCreature() && c.HasSubtype(dragon) {
							ids = append(ids, c.InstanceID)
						}
					}
					if len(ids) == 0 {
						return dayOfTheDragonsReturn(ctx)
					}
					return g.SacrificeAllKeyedForEffect(ctx.Source(), ids, ctx.ItemTail(dayOfTheDragonsReturnTail))
				}))),
		},
	})
}

const dayOfTheDragonsExileLabel = "Day of the Dragons — exile all creatures you control, then create that many 5/5 Dragons"

// dayOfTheDragonsMakeDragons is "Then create that many 5/5 red Dragon creature
// tokens with flying", told how many creatures went. An on-disk key: never
// renamed, never reused.
var dayOfTheDragonsMakeDragons = effects.MassTail("then/old-c006-day-of-the-dragons-make-dragons", func(ctx *effects.Context, _ []game.Card, moved int) error {
	if moved == 0 {
		return nil
	}
	return effects.CreateToken{Controller: ctx.Controller(), Template: effects.TokenCard("5/5 red Dragon with flying"), N: moved}.Apply(ctx)
})

// dayOfTheDragonsReturnTail is "Then return the exiled cards", run once the
// Dragons are gone. An on-disk key: never renamed, never reused.
var dayOfTheDragonsReturnTail = effects.CardTail("then/old-c006-day-of-the-dragons-return", func(ctx *effects.Context, _ game.TailOutcome) error {
	return dayOfTheDragonsReturn(ctx)
})

func dayOfTheDragonsReturn(ctx *effects.Context) error {
	return effects.ReturnFromExileTogether{
		Targets:    effects.B27ExiledWith(ctx.Game, ctx.Source(), dayOfTheDragonsExileLabel),
		Controller: ctx.Controller(),
	}.Apply(ctx)
}
