package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pursued by Something — Plane — Duskmourn (Unknown Event):
//
//	"At the beginning of your second main phase, if you control a tapped
//	 creature, manifest dread. (Look at the top two cards of your library.
//	 Put one onto the battlefield face down as a 2/2 creature and the other
//	 into your graveyard. Turn it face up any time for its mana cost if it's
//	 a creature card.)
//	 Whenever Chaos ensues, exile target creature. If it's an instant or
//	 sorcery, cast it without paying its mana cost. Otherwise put it onto the
//	 battlefield under its owner's control."
//
// The first ability is an intervening "if" (CR 603.4) on the planar
// controller, read again as it resolves. The chaos ability exiles, and the
// rest runs once the card has reached exile (the exile can pause on a CR 614
// window): the card is judged as it sits in exile, so a creature that is an
// instant or sorcery card there is cast free and anything else returns under
// its owner's control (a token can't, CR 111.8, and stays gone).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d5b01af8-c1b4-41b9-83f6-6d51258dc96d",
		Name:         "Pursued by Something",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("you control a tapped creature", effects.YouControlATappedCreature,
				effects.AtYourStep(game.StepPostcombatMain, "Pursued by Something — manifest dread", effects.Do(effects.ManifestDread{}))),
			effects.Targeting(effects.WheneverChaosEnsues("Pursued by Something — exile target creature; cast it free if it's an instant or sorcery, otherwise put it onto the battlefield under its owner's control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.ExileTarget{Target: t, ThenTail: ctx.Tail(pursuedBySomethingAfterExile)}.Apply(ctx)
				}),
				effects.TargetCreature("target creature")),
		},
	})
}

// pursuedBySomethingAfterExile is the rest of the chaos ability, told the card
// that reached exile. An on-disk key: never renamed, never reused.
var pursuedBySomethingAfterExile = effects.CardTail("pursued-by-something/after-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok {
			continue
		}
		if c.IsInstant() || c.IsSorcery() {
			effects.GrantFreeCasts(ctx.Game, ctx.Controller(), ctx.Source(), "Pursued by Something",
				game.TimingFlash, game.LapseStaysInExile, []uuid.UUID{id})
			continue
		}
		if err := (effects.ReturnFromExile{Target: id}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
