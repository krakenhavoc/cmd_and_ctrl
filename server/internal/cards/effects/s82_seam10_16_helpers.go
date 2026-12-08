package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_16_helpers.go — shared bodies for S82 GAP10 seam S10-16
// (#6479), extracted from the cards that first wrote them.

// APlayerCastsInstantOrSorcery is "whenever a player casts an instant or
// sorcery spell" (Hive Mind, Niv-Mizzet's Diary).
func APlayerCastsInstantOrSorcery(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor == uuid.Nil {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	return ok && (spell.IsInstant() || spell.IsSorcery())
}

// CardsExiledWithSource is the cards exiled with the resolving item's source
// object (CR 607.2a; Purgatory, Niv-Mizzet's Diary).
func CardsExiledWithSource(ctx *Context) []uuid.UUID {
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	return ids
}
