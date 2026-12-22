package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Woe Strider — Creature — Horror {2}{B}, 3/2:
//
//	"When this creature enters, create a 0/1 white Goat creature
//	 token.
//	 Sacrifice another creature: Scry 1.
//	 Escape—{3}{B}{B}, Exile four other cards from your graveyard.
//	 (You may cast this card from your graveyard for its escape
//	 cost.)
//	 This creature escapes with two +1/+1 counters on it."
//
// A free sac outlet (Viscera Seer's shape) stapled to a body that
// recurs itself: hard-cast it for the Goat and the scry engine, and
// when it dies it is back in the graveyard, four cards away from
// returning as a 5/4. EscapeWithCounters (Voracious Typhon's
// constructor) carries the cost, the exile clause and the counters
// together so the card can't ship as a vanilla 4/3 that forgets its
// own bonus.
//
// "ANOTHER creature" is object identity (effects.Another, CR 109.1): a second
// Woe Strider, or a token copy of it, can be sacrificed to it.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "3adbd963-e85d-4569-963a-4472594f06f9",
		Name:          "Woe Strider",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Tokens: 1, CreatureTokens: 1, CreatureTokenToughness: 1},
		CastableZones: []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{
			effects.EscapeWithCounters("{3}{B}{B}", 4, 2),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Woe Strider — create a 0/1 white Goat",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("0/1 white Goat"), N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice another creature: Scry 1.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost: game.AbilityCost{
				SacrificeOther: effects.Another(effects.SacrificeSpec("another creature", effects.Creature())),
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.Scry{Player: item.Controller, N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
