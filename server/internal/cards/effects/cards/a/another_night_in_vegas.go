package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Another Night in Vegas — Enchantment {2}{B}{B} (Unknown Event, S82 gap batch
// f051, #6479):
//
//	"At the beginning of your upkeep, choose one that hasn't been chosen —
//	 • Wake Up! — Return target creature card from a graveyard to its owner's
//	   hand.
//	 • VIP Line Access — Search your library for a card, then shuffle and put
//	   that card on top.
//	 • Life of the Party — Whenever a spell is cast this turn, you gain 2 life.
//	 • Breakfast at Dawn — Create two Food tokens. Sacrifice this enchantment."
//
// "Hasn't been chosen" with no duration is ChooseOneNotChosen (ADR 0097): each
// bullet once for as long as this object is on the battlefield, the engine
// keeping the memory and removing an instance with none left (CR 700.2b). Wake
// Up! is Raise Dead's return from any graveyard to its owner's hand; VIP Line
// Access is Imperial Seal's search to the top; Life of the Party is a repeating
// delayed trigger that lasts the turn and fires on every spell anyone casts
// (CR 603.7b); Breakfast at Dawn makes the tokens and then sacrifices the
// enchantment if it is still there.
//
// No simplification.
func init() {
	t := effects.AtYourUpkeep("Another Night in Vegas — choose one that hasn't been chosen", func(_ *game.Game, _ *game.StackItem) error { return nil })
	t.Modes = effects.ChooseOneNotChosen(
		effects.ModeDoing("Wake Up! — Return target creature card from a graveyard to its owner's hand.",
			effects.TargetCardInGraveyard("target creature card in a graveyard", effects.Creature()),
			effects.NeoB08ReturnTheModesTargetToHand),
		effects.ModeDoing("VIP Line Access — Search your library for a card, then shuffle and put that card on top.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.TutorToTop(ctx, "Another Night in Vegas — VIP Line Access, any card", false, nil)
			}),
		effects.ModeDoing("Life of the Party — Whenever a spell is cast this turn, you gain 2 life.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.DelayedOnEvent{
					Label:   "Another Night in Vegas — you gain 2 life",
					On:      []game.EventKind{game.EventCast},
					Body:    vegasLifeOfTheParty,
					Repeats: true,
				}.Apply(ctx)
			}),
		effects.ModeDoing("Breakfast at Dawn — Create two Food tokens. Sacrifice this enchantment.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				if err := (effects.CreateToken{Template: effects.FoodToken(), N: 2}).Apply(ctx); err != nil {
					return err
				}
				return effects.SacrificeThisIfStillOnBattlefield(ctx.Game, item)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "fb64fa37-64c7-4968-85e5-fa01725b1c9f",
		Name:         "Another Night in Vegas",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}

// vegasLifeOfTheParty is "you gain 2 life" for the delayed trigger's controller.
// An on-disk key.
var vegasLifeOfTheParty = game.SimpleDelayedBody("gain-life/s82-gap-f051-another-night-in-vegas", func(g *game.Game, item *game.StackItem) error {
	return effects.GainLife{Player: item.Controller, Amount: 2}.Apply(effects.NewContext(g, item))
})
