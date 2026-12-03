package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// conjure_duplicate.go — the catalog side of S82 GAP7 seam S7-13 (#6479):
// "conjure a duplicate of <object> into <zone>". The engine half is
// game/conjure_duplicate.go: a new card with the object's own printed
// characteristics and its perpetual changes, landed as a conjure by name
// lands, with no conjurable record needed.

// ConjureDuplicates is "<who> conjures a duplicate of <each of `of`> into
// <zone>" for the resolving effect's source. `then` runs with the IDs of
// the duplicates once they have landed (a battlefield entry may pause on
// a prompt): pass PerpetualOnDuplicates' tail for "the duplicate
// perpetually …", or the zero KeyedTail for none. It returns the IDs that
// landed by the time it returned.
func ConjureDuplicates(ctx *Context, who uuid.UUID, zone game.ZoneKind, then game.KeyedTail, of ...uuid.UUID) ([]uuid.UUID, error) {
	return ctx.Game.ConjureDuplicateForEffect(game.ConjureSpec{
		Player: who,
		Source: ctx.Source(),
		Zone:   zone,
		Then:   then,
	}, of...)
}

// PerpetualOnDuplicates registers the keyed "then" of a duplicate
// conjure whose text goes on "The duplicate perpetually <mods>" (Legion
// Reconsecrator, Prototype X-8): every card that landed gets the mods,
// attributed to the tail's source by name. Call it once, from a
// package-level var; the key is on-disk (ledgered "tail <key>").
func PerpetualOnDuplicates(key string, mods ...game.Mod) game.TailRef {
	for _, m := range mods {
		if !game.PerpetualModKindAllowed(m.Kind) {
			panic("effects: PerpetualOnDuplicates " + key + ": " + string(m.Kind) + " is not a perpetual change")
		}
	}
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := PerpetuallyModifyCard(ctx, id, mods...); err != nil {
				return err
			}
		}
		return nil
	})
}
