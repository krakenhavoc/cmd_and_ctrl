package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f145_helpers.go — shared bodies for the Contraptions of S82
// GAP7 batch f145 (#6479).

// TargetCreatureOfThePlayerHit is the TargetsFrom clause for "target
// creature that player controls", where "that player" is the player a
// creature just dealt combat damage to (Deadly Poison Sampler's grant): a
// fact about what happened, so it is read off the trigger's own event (CR
// 603.10), not off the caster. A context with no player drops the clause
// (CR 603.3d).
func TargetCreatureOfThePlayerHit(tc game.TriggerContext, _ *game.Card, _ *game.Game) *game.TargetSpec {
	hit := tc.Event.Target
	if hit == uuid.Nil {
		return nil
	}
	return &game.TargetSpec{
		Mode: "creature", Label: "target creature that player controls",
		Zones: []game.ZoneKind{game.ZoneBattlefield},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
			return c.IsCreature() && c.Controller == hit
		},
		Min: 1, Max: 1,
	}
}
