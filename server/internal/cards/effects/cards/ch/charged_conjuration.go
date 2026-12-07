package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Charged Conjuration — Enchantment {2}{R} (Alchemy: Bloomburrow, Arena;
// S82 gap7 batch f207, #6479):
//
//	"At the beginning of your upkeep, instant and sorcery cards in your hand
//	 perpetually gain "This spell costs {1} less to cast."
//	 Sacrifice this enchantment: Conjure a card of your choice from Charged
//	 Conjuration's spellbook into your hand. Activate only as a sorcery."
//
// The upkeep trigger puts the S7-04 perpetual cost reduction
// (game.PerpetualCostLessMod, read by the cast pricer) on every instant and
// sorcery card in the controller's hand as it resolves; the sacrifice
// offers the whole three-card spellbook (S7-18, spellbooks.go) and conjures
// the pick into the hand, at sorcery speed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c235c226-815d-491b-8cfb-d2053349a5cb",
		Name:         "Charged Conjuration",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Charged Conjuration — instant and sorcery cards in your hand perpetually gain \"This spell costs {1} less to cast.\"",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
					if p == nil || p.Hand == nil {
						return nil
					}
					var ids []game.Card
					for _, c := range p.Hand.Cards {
						if c.IsInstant() || c.IsSorcery() {
							ids = append(ids, c)
						}
					}
					for _, c := range ids {
						if err := effects.PerpetuallyModifyCard(ctx, c.InstanceID, game.PerpetualCostLessMod(1)); err != nil {
							return err
						}
					}
					return nil
				}))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "Sacrifice this enchantment: Conjure a card of your choice from Charged Conjuration's spellbook into your hand. Activate only as a sorcery.",
			Cost:         effects.SacrificeThis(),
			SorcerySpeed: true,
			Effect: effects.Do(effects.ConjureFromSpellbookOfYourChoice{
				Book: effects.CheckSpellbook("Charged Conjuration"), Zone: game.ZoneHand,
			}),
		}},
	})
}
