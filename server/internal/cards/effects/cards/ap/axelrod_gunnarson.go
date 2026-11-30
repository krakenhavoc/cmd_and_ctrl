package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Axelrod Gunnarson — Legendary Creature — Giant {4}{B}{B}{R}{R}, 5/5 (Legends,
// S82 OLD batch 868, #5639):
//
//	"Trample
//	 Whenever a creature dealt damage by Axelrod Gunnarson this turn dies, you
//	 gain 1 life and Axelrod Gunnarson deals 1 damage to target player or
//	 planeswalker."
//
// Sengir Vampire's trigger (the turn's record of damaged objects, read for the
// creature that died; Axelrod's own death is not counted), with a player or
// planeswalker target chosen as the trigger goes on the stack (CR 603.3d). The
// life is gained and the damage dealt as the ability resolves; if the target is
// illegal by then the ability does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c640350b-16a5-4227-87fa-8b24fdb367c7",
		Name:            "Axelrod Gunnarson",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, died := effects.DiedCreature(ev, g)
				return died && ev.CardID != source.InstanceID && effects.DealtDamageByThisTurn(g, source.InstanceID, ev.CardID)
			}, "Axelrod Gunnarson — you gain 1 life and it deals 1 damage to target player or planeswalker",
				func(g *game.Game, item *game.StackItem) error {
					if err := (effects.GainLife{Player: item.Controller, Amount: 1}).Apply(effects.NewContext(g, item)); err != nil {
						return err
					}
					return effects.SourceDealsDamageToEachLegalTarget(1)(g, item)
				}), effects.TargetPlayerOrPlaneswalker()), effects.ForTargets(effects.DamageToTarget(0, 1))),
		},
	})
}
