package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Puppet Raiser — Creature — Zombie Wizard {3}{B}, 3/4 (Alchemy:
// Innistrad: Midnight Hunt; S82 GAP7 batch f126, #6479):
//
//	"At the beginning of your end step, exile up to one target creature
//	 card from your graveyard. If you do, seek a creature card with mana
//	 value equal to the mana value of that card plus one. That card
//	 perpetually gains menace."
//
// "If you do" is the card reaching exile (ExileTarget's keyed tail), told
// which card it was; its mana value is read as it is in exile. The seek
// (S7-03) picks one random creature card with that mana value plus one
// from the controller's library; the card put into the hand perpetually
// gains menace (S7-04). Nothing found, nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e15e9024-0f84-4200-8105-c0863b2bfd45",
		Name:         "Puppet Raiser",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{effects.Targeting(
			effects.On(game.EventBeginEndStep, effects.ByYou,
				"Puppet Raiser — exile up to one target creature card from your graveyard, then seek a creature card with one more mana value",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return effects.ExileTarget{Target: t.ID, ThenTail: ctx.Tail(puppetRaiserExiled)}.Apply(ctx)
				}),
			effects.TargetCardInGraveyard("up to one target creature card from your graveyard", effects.YouOwn(), effects.Creature()).WithCount(0, 1),
		)},
	})
}

// puppetRaiserExiled is "If you do, seek a creature card with mana value
// equal to the mana value of that card plus one. That card perpetually gains
// menace", told the exiled card. An on-disk key.
var puppetRaiserExiled = effects.CardTail("s82-gap7-f126/puppet-raiser-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if !effects.OneWentThisWay(o) {
		return nil
	}
	exiled, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !ok {
		return nil
	}
	want := exiled.ManaValue() + 1
	ids := effects.SeekPick(ctx, ctx.Controller(), func(c game.Card) bool {
		return c.IsCreature() && c.ManaValue() == want
	}, 1)
	if len(ids) == 0 {
		return nil
	}
	if err := ctx.Game.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, game.KeyedTail{}); err != nil {
		return err
	}
	return ctx.Game.GainKeywordPerpetuallyForEffect(ids[0], "menace")
})
