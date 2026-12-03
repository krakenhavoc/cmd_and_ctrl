package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const karlovsCrossbowForecast = "Forecast — {0}, Reveal Karlov's Crossbow from your hand: For the remainder of the game, spells you cast named Karlov's Crossbow cost {1} less to cast. (Activate only during your upkeep and only once each turn.)"

// Karlov's Crossbow — Artifact — Equipment {5} (Unknown Event playtest, gap7
// f061, #6479):
//
//	"Whenever equipped creature attacks, sacrifice Karlov's Crossbow and
//	 destroy target creature an opponent controls.
//	 Equip {1}
//	 Forecast — {0}, Reveal Karlov's Crossbow from your hand: For the
//	 remainder of the game, spells you cast named Karlov's Crossbow cost {1}
//	 less to cast. (Activate only during your upkeep and only once each
//	 turn.)"
//
// The attack trigger is Moonsilver Spear's watch on the equipped creature; the
// target is chosen as it goes on the stack, the Crossbow is sacrificed first as
// it resolves, and the destruction does not depend on that sacrifice having
// happened (they are two instructions, CR 608.2c). Forecast (CR 702.57a) works
// from the hand (Proclamation of Rebirth's shape) and registers a scoped cost
// record with no end (game.NamedSpellsCostLessForPlayerMod), a CR 601.2f
// reduction of generic mana that applies to the activating player's own casts
// of any card of that name and outlives the card that made it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2559d821-2c6d-4d58-92e1-fac90ac811b2",
		Name:         "Karlov's Crossbow",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverEnchantedCreatureAttacks("Karlov's Crossbow — sacrifice it and destroy target creature an opponent controls",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.SacrificePermanent{Target: item.SourceCardID}).Apply(ctx); err != nil {
						return err
					}
					return effects.DestroyFirstLegalTarget(g, item)
				}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{1}"),
			{
				Label:     karlovsCrossbowForecast,
				Zones:     []game.ZoneKind{game.ZoneHand},
				Purpose:   game.Purpose{Answers: game.AnswerValue},
				Cost:      game.AbilityCost{RevealThis: true},
				Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(karlovsCrossbowForecast)),
				Effect: func(g *game.Game, item *game.StackItem) error {
					g.RegisterScopedRuleEffectForEffect(item.SourceCardID, game.ScopeGame, item.Controller,
						[]game.Mod{game.NamedSpellsCostLessForPlayerMod(item.Controller, "Karlov's Crossbow", 1)}, game.IndefiniteDuration(),
						"Karlov's Crossbow — spells you cast named Karlov's Crossbow cost {1} less to cast")
					return nil
				},
			},
		},
	})
}
