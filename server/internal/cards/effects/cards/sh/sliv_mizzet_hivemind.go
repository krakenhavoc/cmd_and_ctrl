package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const slivMizzetHivemindGrant = "sliv-mizzet-hivemind/pinger-and-drawer"

// Sliv-Mizzet, Hivemind — Legendary Creature — Dragon Sliver {2}{U}{U}{R}{R}, 4/4 (Mystery Booster 2
// playtest, S82 gap7 batch f042, #6479):
//
//	"Slivers you control have flying and "Whenever you draw a card, this creature deals 1 damage to
//	 any target" and "{T}: Draw a card.""
//
// A lord of Slivers its controller controls, itself included (it is a Sliver): a layer-6 flying grant
// and one ability grant carrying a triggered ability and an activated one (Crypt Sliver's and
// Mesmeric Sliver's shapes). Each Sliver draws for its controller and pings from itself, so with
// several Slivers a draw triggers once per Sliver; the {T} is a creature's, so summoning sickness
// applies to each (CR 302.6).
//
// No simplification.
func init() {
	ping := effects.Targeting(
		effects.WheneverYouDraw("Sliv-Mizzet, Hivemind — this creature deals 1 damage to any target", effects.DamageToFirstTargetEffect(1)),
		effects.TargetAny())
	effects.Register(effects.Spec{
		OracleID:     "6168fab8-ca10-4720-80b3-f910a87a1155",
		Name:         "Sliv-Mizzet, Hivemind",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       slivMizzetHivemindGrant,
			Triggered: []game.TriggeredAbility{ping},
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: Draw a card.",
				Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
				Cost:    effects.TapCost(),
				Effect:  effects.Do(effects.DrawCards{N: 1}),
			}},
			Text: "Whenever you draw a card, this creature deals 1 damage to any target. {T}: Draw a card.",
		}},
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Sliver"}, YoursOnly: true}, "flying"),
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}, YoursOnly: true}, slivMizzetHivemindGrant),
		},
	})
}
