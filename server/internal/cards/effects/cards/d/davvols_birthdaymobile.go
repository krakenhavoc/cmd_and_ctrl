package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Davvol's Birthdaymobile — Artifact — Vehicle {2}{B}, 4/4 (Unknown Event,
// S82 gap7 f055, #6479):
//
//	"This spell costs {2} less to cast if an Elf died this turn or a Soldier
//	 entered this turn.
//	 Whenever this Vehicle enters or attacks, target opponent creates a
//	 Carnival of Souls token.
//	 Crew 2"
//
// The discount reads the turn's tallies for any player's Elf that died and any
// player's Soldier that entered. The token is Carnival of Souls itself, made
// under the targeted opponent's control: it carries the card's oracle ID, so
// its "whenever a creature enters, you lose 1 life and add {B}" comes with it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a024bd25-dfe8-410e-837a-294b3e6c5af4",
		Name:         "Davvol's Birthdaymobile",
		Completeness: effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLess(2, "This spell costs {2} less to cast if an Elf died this turn or a Soldier entered this turn.",
				func(q game.CostQuery) bool { return effects.ElfDiedOrSoldierEnteredThisTurn(q.Game, &q.Card) }),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEntersOrAttacks("Davvol's Birthdaymobile — target opponent creates a Carnival of Souls token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp, ok := effects.FirstLegalPlayerTarget(ctx)
					if !ok {
						return nil
					}
					return effects.CreateToken{Controller: opp, Template: effects.CarnivalOfSoulsToken(), N: 1}.Apply(ctx)
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 2",
			Cost:    effects.CrewCost(2),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Davvol's Birthdaymobile"),
		}},
	})
}
