package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Entrails Feaster — Creature — Zombie Cat {B}, 1/1 (Onslaught):
//
//	"At the beginning of your upkeep, you may exile a creature card from a
//	 graveyard. If you do, put a +1/+1 counter on this creature. If you
//	 don't, tap this creature."
//
// Ainok Wayfarer's optional pick with "if you don't" as the empty answer:
// the choice is over every graveyard's creature cards (Dermotaxi's
// AnyOwner pick), and with none to offer the Feaster simply taps.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a1ef35fe-46a7-4456-b194-24779b8fde68",
		Name:         "Entrails Feaster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Entrails Feaster — you may exile a creature card from a graveyard; if you do, put a +1/+1 counter on it, if you don't, tap it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var candidates []uuid.UUID
					for _, p := range g.Seats {
						if p == nil || p.Graveyard == nil {
							continue
						}
						for _, c := range p.Graveyard.Cards {
							if c.IsCreature() {
								candidates = append(candidates, c.InstanceID)
							}
						}
					}
					if len(candidates) == 0 {
						return effects.TapTarget{Target: ctx.Source()}.Apply(ctx)
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:  ctx.Controller(),
						Source:   ctx.Source(),
						Question: "Entrails Feaster — you may exile a creature card from a graveyard (if you don't, tap this creature)",
						Cards:    candidates,
						Min:      0,
						Max:      1,
						ThenKey:  entrailsFeasterPick,
						LiveZone: game.ZoneGraveyard,
						AnyOwner: true,
						Asked:    game.NewAskedItem(ctx.Item),
					})
					return nil
				}),
		},
	})
}

// entrailsFeasterPick is the answer: the card exiled and the counter, or
// the tap. An on-disk key: never renamed, never reused.
var entrailsFeasterPick = effects.AskedPick("choose-cards/entrails-feaster-exile-or-tap", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return effects.TapTarget{Target: ctx.Source()}.Apply(ctx)
	}
	if z := ctx.Game.FindCardZoneForEffect(r.Picked[0]); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	if err := (effects.ExileTarget{Target: r.Picked[0]}).Apply(ctx); err != nil {
		return err
	}
	return effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
})
