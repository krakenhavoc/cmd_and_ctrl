package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// attach_named_object.go — an "attach" that names the permanent whose entry
// or attack triggered it, or the ability's own source, names an OBJECT
// (CR 400.7). An instance ID survives most zone changes, so a creature that
// was bounced and recast, or died and was returned, is findable under the same
// ID and is not the creature the ability names. game.AttachForEffect can't ask
// (it is handed an ID, which may be a permanent a player just chose), so these
// do.

// TriggeringObjectStillHere is "it" / "that creature" / "that Equipment" of a
// triggered ability: the permanent its event was about, while that same object
// is on the battlefield.
func TriggeringObjectStillHere(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	ctx := NewContext(g, item)
	info, ok := ctx.TriggeringPermanent()
	if !ok || info.Left {
		return uuid.Nil, false
	}
	return ctx.Trigger().Object.ID, true
}

// AttachThisToTheTriggeringCreature is "attach this Equipment (or Aura) to it":
// to the creature whose entry triggered the ability. The attachment moves as
// one of its own abilities resolves (AttachSourceForEffect), so one that has
// left, or come back as a new object, attaches nothing, and a host it can't
// legally be attached to leaves it where it is (CR 701.3b).
func AttachThisToTheTriggeringCreature(g *game.Game, item *game.StackItem) error {
	host, ok := TriggeringObjectStillHere(g, item)
	if !ok {
		return nil
	}
	return AttachSourceTo(g, item, host)
}

// AttachToThis is "attach that Equipment to this creature": to the ability's
// own source while it is still the permanent the ability came from.
func AttachToThis(g *game.Game, item *game.StackItem, attachment uuid.UUID) error {
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	return g.AttachForEffect(attachment, game.TargetRef{Kind: game.TargetCard, ID: item.SourceCardID})
}
