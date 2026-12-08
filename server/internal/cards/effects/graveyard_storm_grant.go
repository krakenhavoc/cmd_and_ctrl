package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_storm_grant.go — "Until end of turn, instant and sorcery cards
// in your graveyard gain flashback {1} and storm" (Ral, Smitten with
// Order's −8; S82 Q23 on #6479).
//
// The flashback half is Past in Flames' shape (GrantCastFromYourGraveyard)
// at a fixed {1}. The storm half follows the owner's Q23 reading
// (docs/rulings/un-readings.md): the granted storm stays with each card as
// it is cast from the graveyard and works on the stack, the way the granted
// flashback does. CR 611.2c locks the set as the ability resolves, so the
// cards are written down then; a delayed trigger that repeats until end of
// turn watches their casts from the graveyard by the same player and
// queues storm's own trigger for the cast spell (CR 702.40a, stormCopies):
// a copy for each other spell cast before it this turn.

// GrantStormToGraveyardCasts schedules storm for the instant and sorcery
// cards `cards` (read from the controller's graveyard as the effect
// resolved) when the controller casts one of them from a graveyard this
// turn.
func GrantStormToGraveyardCasts(ctx *Context, cards []uuid.UUID, label string) error {
	if len(cards) == 0 {
		return nil
	}
	return DelayedOnEvent{
		Label:     label,
		On:        []game.EventKind{game.EventCast},
		Condition: graveyardStormCast,
		Cards:     cards,
		Body:      graveyardStormBody,
		Repeats:   true,
	}.Apply(ctx)
}

// InstantAndSorceryCardIDsInGraveyard is the instant and sorcery cards in
// `player`'s graveyard, now.
func InstantAndSorceryCardIDsInGraveyard(g *game.Game, player uuid.UUID) []uuid.UUID {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Graveyard == nil {
		return nil
	}
	var out []uuid.UUID
	for _, c := range p.Graveyard.Cards {
		if c.IsInstant() || c.IsSorcery() {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// graveyardStormCast is a cast by the trigger's controller, from a
// graveyard, of one of the cards the grant wrote down. An on-disk key:
// never renamed, never reused.
var graveyardStormCast = game.DelayedCondition("granted-storm/cast-from-graveyard", func(ev game.Event, dt *game.DelayedTrigger, _ *game.Game, _ game.EffectParams) bool {
	return ev.Kind == game.EventCast && ev.Actor == dt.Controller &&
		ev.OldZone == game.ZoneGraveyard && slices.Contains(dt.Cards, ev.CardID)
})

// graveyardStormBody is storm for the cast spell. An on-disk key: never
// renamed, never reused.
var graveyardStormBody = game.SimpleDelayedBody("granted-storm/copy", func(g *game.Game, item *game.StackItem) error {
	spells := NewContext(g, item).PayloadCards()
	if len(spells) == 0 {
		return nil
	}
	return stormCopies(g, item, spells[0])
})
