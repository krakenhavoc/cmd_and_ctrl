package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Critter, Behind the Camera — {G}{U}{R} Legendary Creature — Critter 2/2
// (Unknown Event, gap7 f280, #6479):
//
//	"When Critter enters, create an Equipment token named Camera with
//	 "Whenever equipped creature attacks, surveil 1" and equip {1}. Attach it to
//	 Critter.
//	 Whenever an equipped creature you control deals combat damage to a player,
//	 exile target card from that player's graveyard with a recording counter on
//	 it.
//	 {T}, Sacrifice an Equipment: You may cast a card from exile with a
//	 recording counter on it without paying its mana cost."
//
// (The dump's Oracle text misprints "create" as "ereate".) The Camera is a token
// template of its own (s82_gap7_f280_helpers.go) attached through the keyed
// creation, as U.S.Agent's Sturdy Shield is. The second ability targets a card
// in the damaged player's graveyard and exiles it with a recording counter once
// it has really reached exile. The third is Goliath Daydreamer's cast: one
// permission over every nonland card in exile with a recording counter, whoever
// owns it, free, offered during the resolution (CR 608.2g).
//
// No simplification.
func init() {
	const name = "Critter, Behind the Camera"
	effects.Register(effects.Spec{
		OracleID:     "65a5c950-5e53-4560-882a-e574155223f7",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — create a Camera Equipment token and attach it to Critter",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenAttachedToSource(g, item, effects.CameraEquipmentToken())
				}),
			{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{CombatOnly: true},
				AppliesTo:   effects.EquippedCreatureYouControlDealtCombatDamageToAPlayer,
				TargetsFrom: func(tc game.TriggerContext, _ *game.Card, _ *game.Game) *game.TargetSpec {
					return effects.TargetCardInGraveyard("target card from that player's graveyard", effects.OwnedBy(tc.Event.Target))
				},
				Key: name + " — exile target card from that player's graveyard with a recording counter on it",
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.ExileWithCounterOnIt{Target: id, Kind: effects.RecordingCounter}.Apply(ctx)
				},
			},
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice an Equipment: You may cast a card from exile with a recording counter on it without paying its mana cost.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeN(1, "an Equipment", effects.Subtype("Equipment"))),
			Effect: func(g *game.Game, item *game.StackItem) error {
				effects.CastFromExileWithCounterFree(g, item, name, effects.RecordingCounter)
				return nil
			},
		}},
	})
}
