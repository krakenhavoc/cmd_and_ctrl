package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Black Lotus Lounge — Plane — MagicCon (Unknown Event):
//
//	"When you planeswalk here and at the beginning of your upkeep, create
//	 a Black Lotus artifact token.
//	 Whenever Chaos ensues, each player draws a card for each artifact
//	 token they control."
//
// One triggered ability with two conditions (the Quicksilver Sea / The
// Maelstrom shape). The chaos ability counts each player's artifact tokens as
// it resolves, every player in turn order, and each draws that many.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ddea0dcf-e8d1-44ea-9ce4-009fa8bbfb95",
		Name:         "Black Lotus Lounge",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Black Lotus Lounge — create a Black Lotus artifact token",
				effects.Do(effects.CreateToken{Template: effects.GapB05BlackLotusToken(), N: 1})),
			effects.WheneverChaosEnsues("Black Lotus Lounge — each player draws a card for each artifact token they control",
				func(g *game.Game, item *game.StackItem) error {
					counts := map[string]int{}
					for _, c := range g.BattlefieldCardsForEffect() {
						if !g.SeesForEffect(item.Controller, &c) {
							continue
						}
						if c.IsToken() && c.IsArtifact() {
							counts[c.Controller.String()]++
						}
					}
					ctx := effects.NewContext(g, item)
					for _, seat := range effects.ApnapLivingSeats(g) {
						if n := counts[seat.String()]; n > 0 {
							if err := (effects.DrawCards{Player: seat, N: n}).Apply(ctx); err != nil {
								return err
							}
						}
					}
					return nil
				}),
		},
	})
}
