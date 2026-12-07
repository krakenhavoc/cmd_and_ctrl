package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Izzet Steam Maze — Plane — Ravnica (Planechase, S82 seam S8-08, #6479):
//
//	"Whenever a player casts an instant or sorcery spell, that player copies
//	 it. The player may choose new targets for the copy.
//	 Whenever chaos ensues, instant and sorcery spells you cast this turn cost
//	 {3} less to cast."
//
// A plane (ADR 0216 slice 4). The cast trigger is the planar controller's,
// but the caster makes and controls the copy and chooses its new targets
// (effects.ThatPlayerCopiesIt, CR 707.10). The chaos ability is a turn-long
// promise for the planar controller (Spellbinding Soprano's shape), a CR
// 601.2f reduction of generic mana that outlives the plane for the turn.
//
// No simplification.
const izzetSteamMazeName = "Izzet Steam Maze"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "e5f8b2bb-e9bb-4a0a-aa88-7fa0299f52a9",
		Name:         izzetSteamMazeName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.AnyPlayerCastAnInstantOrSorcery, izzetSteamMazeName+" — that player copies it and may choose new targets for the copy",
				effects.ThatPlayerCopiesIt),
			effects.WheneverChaosEnsues(izzetSteamMazeName+" — instant and sorcery spells you cast this turn cost {3} less to cast",
				effects.Do(effects.GrantNextSpellPromise{From: izzetSteamMazeName, Promise: game.NextSpellPromise{
					Filter:             game.PermissionFilter{InstantOrSorceryOnly: true},
					Reduce:             3,
					EveryMatchingSpell: true,
					Text:               "Instant and sorcery spells you cast this turn cost {3} less to cast.",
				}})),
		},
	})
}
