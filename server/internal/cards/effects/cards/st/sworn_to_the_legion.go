package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sworn to the Legion — Enchantment {4}{W}{W} (Alchemy Horizons: Baldur's
// Gate; S82 GAP7 batch f190, #6479):
//
//	"When Sworn to the Legion enters the battlefield, nontoken creatures
//	 you control perpetually gain double team. (When a creature with double
//	 team attacks, conjure a duplicate into your hand, then both of them
//	 perpetually lose double team.)
//	 Whenever you cast a creature spell, it perpetually gains double team."
//
// "Perpetually gains" is Card.PerpetualKeywords (GainKeywordPerpetually-
// ForEffect), which follows the card into every zone; a card that had
// perpetually lost double team gains it back as a timestamped grant the
// earlier loss does not take (S7-15). The entry set is the nontoken
// creatures you control as it resolves (CR 611.2c). The cast trigger notes
// the spell as it triggers and marks it only while it is still that spell
// (CR 400.7). Double team itself is the engine keyword
// (game/double_team.go).
//
// No simplification.
func init() {
	const name = "Sworn to the Legion"
	effects.Register(effects.Spec{
		OracleID:     "128bf227-c9a2-4712-a285-9b4a5efcab2a",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — nontoken creatures you control perpetually gain double team",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					var ids []game.Card
					for _, c := range ctx.Game.Battlefield.Cards {
						if c.IsCreature() && !c.IsToken() && c.Controller == ctx.Controller() {
							ids = append(ids, c)
						}
					}
					for _, c := range ids {
						if err := ctx.Game.GainKeywordPerpetuallyForEffect(c.InstanceID, game.KeywordDoubleTeam); err != nil {
							return err
						}
					}
					return nil
				}))),
			effects.CreatureSpellPerpetuallyGainsKeyword(name+" — that creature spell perpetually gains double team", game.KeywordDoubleTeam),
		},
	})
}
