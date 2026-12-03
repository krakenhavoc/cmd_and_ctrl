package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Domesticated Watercourse — Land (Mystery Booster 2 playtest, S82 gap7 f038,
// #6479):
//
//	"Domesticated Watercourse enters tapped.
//	 {T}: Add {U} or {B}.
//	 {U}{B}: Until end of turn, Domesticated Watercourse becomes an Equipment
//	 artifact with equip {2}.
//	 Whenever equipped creature deals combat damage to a player, draw a card."
//
// The Irencrag's change over a duration: a layer-4 set of the type line (CR
// 205.1a: it is an Equipment artifact and no longer a land) and a layer-6 grant of
// the Equip {2} bundle, both until end of turn, from one effect (GrantAbilitiesFor's
// Also). It keeps its own abilities, so it still taps for mana. The draw is the
// printed trigger of the card, which fires for the creature it is attached to
// (Rogue's Gloves' shape), so it only ever does anything while the land is
// attached as an Equipment.
//
// No simplification.
const domesticatedWatercourseEquipGrant = "domesticated-watercourse/equip"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "c11d2241-078f-4f1a-a7c5-d974316f1901",
		Name:         "Domesticated Watercourse",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{U|B}",
			Label:    "Add {U} or {B}",
		}},
		Grants: []effects.AbilityGrant{
			{Key: domesticatedWatercourseEquipGrant, Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")}, Text: "Equip {2}"},
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{U}{B}: Until end of turn, Domesticated Watercourse becomes an Equipment artifact with equip {2}.",
			Cost:  effects.ManaCost("{U}{B}"),
			// It animates the land into an Equipment (ADR 0142).
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.GrantAbilitiesFor{
					Target: item.SourceCardID,
					Keys:   []string{domesticatedWatercourseEquipGrant},
					Also:   []game.Mod{game.SetTypesMod([]string{"Artifact"}, []string{"Equipment"})},
					Label:  "Domesticated Watercourse — becomes an Equipment artifact with equip {2}",
				}.Apply(effects.NewContext(g, item))
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AttachedCreatureDealtCombatDamageToPlayer(ev, source, g)
			}, "Domesticated Watercourse — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
