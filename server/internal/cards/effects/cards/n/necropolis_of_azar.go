package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Necropolis of Azar — Enchantment {2}{B}{B} (Astral, digital):
//
//	"Whenever a non-black creature is put into any graveyard from play, put a
//	 husk counter on Necropolis of Azar.
//	 {5}, Remove a husk counter from Necropolis of Azar: Put a Spawn of Azar
//	 token into play. Treat this token as a black creature with a random power
//	 and toughness, each no less than 1 and no greater than 3, that has
//	 swampwalk."
//
// The trigger is a dies trigger that reads the creature's colours as it last
// existed on the battlefield (CR 603.10a), anyone's creature, tokens
// included; nothing happens for a black one. The token is made with its power
// and toughness already drawn, each from 1 to 3 and equally likely (two draws
// from the keyed pick stream as the ability resolves), so it never has any
// other size; it is a black creature token named Spawn of Azar with swampwalk.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1c67d3cd-59db-422b-a242-2a6ca51d543d",
		Name:         "Necropolis of Azar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				dead, ok := effects.DiedCreature(ev, g)
				return ok && !effects.LeftAsColor(ev, dead, source.TextColor("B"))
			}, "Necropolis of Azar — put a husk counter on it", effects.Do(effects.CounterOnThis{Kind: "husk", N: 1}))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}, Remove a husk counter from Necropolis of Azar: Put a Spawn of Azar token into play. Treat this token as a black creature with a random power and toughness, each no less than 1 and no greater than 3, that has swampwalk.",
			Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{5}"), effects.RemoveCountersFromThis("husk", 1)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				power := 1 + effects.OldF091RandomIndex(ctx, 3)
				toughness := 1 + effects.OldF091RandomIndex(ctx, 3)
				return effects.CreateToken{Template: game.Card{
					Name:      "Spawn of Azar",
					TypeLine:  "Token Creature",
					Power:     power,
					Toughness: toughness,
					Colors:    []string{"B"},
					Keywords:  []string{"swampwalk"},
				}, N: 1}.Apply(ctx)
			},
		}},
	})
}
