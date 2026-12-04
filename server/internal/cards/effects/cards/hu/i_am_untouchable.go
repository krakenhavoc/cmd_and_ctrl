package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Am Untouchable — Ongoing Scheme (Duskmourn Commander, GAP7 batch f215,
// seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 You and permanents you control have hexproof.
//	 When combat damage is dealt to you, create a 4/4 colorless Scarecrow
//	 artifact creature token with vigilance, then abandon this scheme."
//
// "You have hexproof" is a player keyword read from the archenemy's face-up
// schemes as from their permanents (CR 314.4, game.playerAbilityTokensLocked);
// "permanents you control" is a layer-6 grant over every permanent they
// control. The combat damage trigger fires once per combat damage step
// however many creatures dealt it (one event per creature, so OncePerBatch),
// creates the Scarecrow, then abandons the scheme (CR 701.33). Once
// abandoned it is face down, so a later damage step triggers nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "9694dfb6-21db-44a1-93ef-3871c0d51b8a",
		Name:           "I Am Untouchable",
		Completeness:   effects.CompletenessFull,
		PlayerKeywords: []string{game.KeywordHexproof},
		Static: []game.StaticAbility{
			effects.KeywordGrant(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.Controller == source.Controller
			}, "hexproof"),
		},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventDealDamage, effects.F215CombatDamageDealtToYou,
				"I Am Untouchable — create a 4/4 Scarecrow, then abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.CreateToken{Template: effects.F215ScarecrowToken(), N: 1}).Apply(ctx); err != nil {
						return err
					}
					effects.AbandonThisScheme(g, item)
					return nil
				})),
		},
	})
}
