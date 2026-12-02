package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Squirrel Squatters — Creature — Squirrel {3}{G}{G}, 4/4 (Unfinity):
//
//	"When this creature enters, open an Attraction. (Put the top card of
//	 your Attraction deck onto the battlefield.)
//	 Whenever this creature attacks, create a 1/1 green Squirrel
//	 creature token that's tapped and attacking for each Attraction
//	 you've visited this turn."
//
// The count is read as the ability resolves (CR 608.2b): each Attraction
// once however many times it was visited (AttractionsVisitedThisTurn).
// The tokens attack the player or permanent Squirrel Squatters attacked,
// read off the attack event at trigger time (CR 506.4), and were never
// declared as attackers (CR 508.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7af6b952-9e53-4f5d-ba6f-d31b42e91bbe",
		Name:         "Squirrel Squatters",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOpenAnAttraction("Squirrel Squatters"),
			{
				Watches:   []game.EventKind{game.EventAttack},
				AppliesTo: effects.ThisAttacked,
				Key:       "Squirrel Squatters — create a tapped and attacking Squirrel for each Attraction you've visited this turn",
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, "Squirrel Squatters — create a tapped and attacking Squirrel for each Attraction you've visited this turn")
					item.Params.Player = effects.B17DefendingPlayer(g, ev)
					return item
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					defender := item.Params.Player
					n := effects.AttractionsVisitedThisTurn(g, item.Controller)
					if defender == uuid.Nil || n == 0 {
						return nil
					}
					tmpl := effects.TokenCard("1/1 green Squirrel")
					tmpl.Tapped = true
					tmpl.AttackingTarget = defender
					return effects.CreateToken{Controller: item.Controller, Template: tmpl, N: n}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
