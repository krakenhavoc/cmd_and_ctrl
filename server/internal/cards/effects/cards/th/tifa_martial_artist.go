package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tifa, Martial Artist — Legendary Creature — Human Monk {1}{R}{G}{W},
// 4/4 (#3656):
//
//	"Melee (Whenever this creature attacks, it gets +1/+1 until end of
//	 turn for each opponent you attacked this combat.)
//	 Whenever one or more creatures you control with power 7 or greater
//	 deal combat damage to a player, untap all creatures you control. If
//	 it's the first combat phase of your turn, there is an additional
//	 combat phase after this phase."
//
// Melee is the engine keyword (CR 702.121), so it counts the opponents
// attacked as declared this combat: a token put onto the battlefield
// attacking adds nobody, and an attacker that has since left still counts
// (#9647). The damage trigger is the shared one-per-player shape over power
// 7 or greater, read off the damage source. The extra combat is added only
// in the turn's first combat phase, so an added phase does not add another.
//
// The first row is the melee trigger she had before #9647, kept in its place
// only because a saved game may hold it on the stack
// (effects.RetiredMeleeRow). It never triggers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0836c8d1-c453-4a3a-a52a-eb66839b8542",
		Name:            "Tifa, Martial Artist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordMelee},
		Triggered: []game.TriggeredAbility{
			effects.RetiredMeleeRow("Tifa, Martial Artist — Melee: +1/+1 until end of turn for each opponent you attacked this combat"),
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(effects.PowerGE(7),
				"Tifa, Martial Artist — untap all creatures you control; if it's the first combat phase of your turn, an additional combat phase",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.UntapAllCreaturesYouControl{}).Apply(ctx); err != nil {
						return err
					}
					if !g.IsFirstCombatPhaseForEffect() {
						return nil
					}
					return effects.ExtraCombatAfterThisPhase().Apply(ctx)
				}),
		},
	})
}
