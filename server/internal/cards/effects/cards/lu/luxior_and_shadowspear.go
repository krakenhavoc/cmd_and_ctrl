package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Luxior and Shadowspear — Legendary Artifact — Equipment {3} (Unknown Event
// playtest, gap7 f062, #6479):
//
//	"Equipped creature gets +1/+1 for each counter on it, and has trample and
//	 lifelink.
//	 {1}: Permanents your opponents control lose hexproof and indestructible
//	 until end of turn.
//	 Equipped permanent isn't a planeswalker and is a creature in addition to its
//	 other types.
//	 Equip creature or planeswalker {3}"
//
// Luxior, Giada's Gift's two statics (the layer-4 type change and the layer-7c
// bonus for each counter, loyalty included) plus Shadowspear's trample and
// lifelink grant and its turn-scoped removal of hexproof and indestructible from
// the permanents the controller's opponents control as it resolves (CR 611.2c:
// the set is fixed then). The one equip ability may target a creature or a
// planeswalker its controller controls, at sorcery speed like every equip.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8329c5c5-230b-4db8-9316-ae6c83d0c904",
		Name:         "Luxior and Shadowspear",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.EquippedPermanentIsACreatureStatic(),
			effects.EquippedGetsPlusOnePerCounterStatic(),
			effects.GrantToAttached("trample", "lifelink"),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}: Permanents your opponents control lose hexproof and indestructible until end of turn",
				Purpose: game.Purpose{Answers: game.AnswerValue, StripsProtection: true},
				Cost:    effects.ManaCost("{1}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.UntilEndOfTurn(effects.NewContext(g, item), uuid.Nil, effects.OpponentControls(),
						"Luxior and Shadowspear — opponents' permanents lose hexproof and indestructible",
						game.RemoveKeywordsMod("hexproof", "indestructible"))
				},
			},
			effects.EquipOnlyAbility("Equip creature or planeswalker {3}", "{3}",
				effects.TargetPermanent("target creature or planeswalker you control", effects.Or(effects.Creature(), effects.Planeswalker()), effects.YouControl())),
		},
	})
}
