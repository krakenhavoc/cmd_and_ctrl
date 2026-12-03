package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brave Falconhawk — Creature — Bird {3}{W}, 3/3 (Unknown Event, S82 gap7
// f053, #6479):
//
//	"Flying
//	 When this creature enters, create a Contested Game Ball token. (It's a
//	 card from The Lost Caverns of Ixalan. Look it up!)
//	 Whenever this creature attacks, if you control a Contested Game Ball,
//	 put +1/+1 counters on this creature equal to the number of point
//	 counters among Contested Game Balls you control."
//
// The token is Contested Game Ball itself: it carries the card's oracle ID,
// so its steal and its draw-and-count ability are the card's own. The attack
// trigger's "if" is checked as it triggers and again as it resolves
// (CR 603.4), and counts the point counters as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4739459e-b0b0-42bd-a7be-7a27185011d9",
		Name:            "Brave Falconhawk",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Brave Falconhawk — create a Contested Game Ball token",
				effects.Do(effects.CreateToken{Template: ContestedGameBallToken(), N: 1})),
			effects.InterveningIfYou("you control a Contested Game Ball", func(g *game.Game, you uuid.UUID) bool {
				return len(contestedGameBalls(g, you)) > 0
			}, effects.WheneverThisAttacks("Brave Falconhawk — put +1/+1 counters on this creature equal to the number of point counters among Contested Game Balls you control",
				func(g *game.Game, item *game.StackItem) error {
					n := 0
					for _, c := range contestedGameBalls(g, item.Controller) {
						n += c.Counters["point"]
					}
					if n <= 0 {
						return nil
					}
					return effects.CounterOnThis{Kind: game.CounterPlusOne, N: n}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

const contestedGameBallOracleID = "876c9620-216c-45dd-b8a6-b9e0cba63e3d"

// ContestedGameBallToken is a token that is Contested Game Ball: the card's
// name and type, with its oracle ID so its abilities come with it.
func ContestedGameBallToken() game.Card {
	return game.Card{
		Name:     "Contested Game Ball",
		TypeLine: "Token Artifact",
		OracleID: contestedGameBallOracleID,
	}
}

// contestedGameBalls are the Contested Game Balls `you` control, card or
// token.
func contestedGameBalls(g *game.Game, you uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == you && c.OracleID == contestedGameBallOracleID {
			out = append(out, c)
		}
	}
	return out
}
