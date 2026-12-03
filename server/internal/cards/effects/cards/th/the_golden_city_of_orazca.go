package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Golden City of Orazca — Plane — Ixalan (March of the Machine
// Commander, S82 gap7 f004, #6479):
//
//	"Ascend (If you control ten or more permanents, you get the city's
//	 blessing for the rest of the game.)
//	 Whenever one or more creatures you control deal combat damage to a
//	 player, create a Treasure token. Then draw a card if you have the
//	 city's blessing.
//	 Whenever chaos ensues, you may put a permanent card from your hand onto
//	 the battlefield tapped."
//
// A plane (ADR 0216 §6). Ascend is the permanent's static (CR 702.131b)
// read off the face-up plane for the planar controller
// (game/planar_ascend.go). The combat trigger fires once per player the
// planar controller's creatures connect with in a damage step, and the
// draw reads the blessing as it resolves. The chaos ability (CR 311.7) is
// an optional put from hand, tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3c200cc0-02b1-4a32-a910-5cd3c4d716b7",
		Name:            "The Golden City of Orazca",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordAscend},
		Triggered: []game.TriggeredAbility{
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(nil,
				"The Golden City of Orazca — create a Treasure token, then draw a card if you have the city's blessing",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.CreateToken{Template: effects.TreasureToken(), N: 1}).Apply(ctx); err != nil {
						return err
					}
					if !effects.YouHaveTheCitysBlessing(g, ctx.Controller()) {
						return nil
					}
					return effects.DrawCards{N: 1}.Apply(ctx)
				}),
			effects.WheneverChaosEnsues("The Golden City of Orazca — you may put a permanent card from your hand onto the battlefield tapped",
				effects.Do(effects.PutFromHandOntoBattlefield{Optional: true, Tapped: true,
					Label: "The Golden City of Orazca — you may put a permanent card from your hand onto the battlefield tapped"})),
		},
	})
}
