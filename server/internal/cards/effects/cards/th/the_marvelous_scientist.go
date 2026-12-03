package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Marvelous Scientist — Legendary Creature — Human Wizard {1}{U}{R}, 2/2
// (Unknown Event, S82 gap7 batch f075, #6479):
//
//	"As this creature enters the battlefield, choose cosplay or science.
//	 • Cosplay — Whenever you cast a creature or planeswalker spell, this
//	   creature's base power and toughness each become equal to that spell's
//	   mana value until end of turn.
//	 • Science — Whenever you cast an instant or sorcery spell, this creature
//	   deals 2 damage to each opponent."
//
// The choice is made as it enters (Barrensteppe Siege's AsEnters) and each
// bullet is a trigger that is live only while its word is the chosen one.
// The spell's mana value is read as the trigger resolves, from the spell on
// the stack or as it last existed (X counts as chosen, CR 202.3e); the base
// size is a layer-7b set that counters and pumps still modify.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "258e4da4-e7fd-4049-92df-e5433b9f0ce9",
		Name:         "The Marvelous Scientist",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("The Marvelous Scientist", "Cosplay", "Science"),
		Triggered: []game.TriggeredAbility{
			effects.WhenChosen("Cosplay", effects.On(game.EventCast, effects.YouCast(effects.Or(effects.Creature(), effects.Planeswalker())),
				"The Marvelous Scientist — base power and toughness become that spell's mana value until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					spell, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
					if !ok {
						return nil
					}
					mv, _ := g.ManaValueForEffect(spell)
					return effects.UntilEndOfTurn(effects.NewContext(g, item), item.SourceCardID, nil,
						"The Marvelous Scientist — base power and toughness equal to the spell's mana value",
						game.SetBasePowerMod(mv), game.SetBaseToughnessMod(mv))
				})),
			effects.WhenChosen("Science", effects.On(game.EventCast, effects.YouCast(effects.Or(effects.Instant(), effects.Sorcery())),
				"The Marvelous Scientist — 2 damage to each opponent",
				effects.Do(effects.DamageEachOpponent{N: 2}))),
		},
	})
}
