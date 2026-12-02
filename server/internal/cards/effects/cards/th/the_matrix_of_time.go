package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Matrix of Time — Plane — Gallifrey (Doctor Who, S82 #5473):
//
//	"When you planeswalk to The Matrix of Time, each player exiles the top
//	 card of their library.
//	 During your turn, you may play lands and cast spells from among cards
//	 exiled with The Matrix of Time.
//	 Whenever you play a land or cast a spell from among cards exiled with
//	 The Matrix of Time, that card's owner loses 3 life and exiles the top
//	 card of their library.
//	 Whenever chaos ensues, create two Treasure tokens."
//
// A plane (ADR 0216 §6). Every exile is linked to the plane OBJECT (CR
// 607.2a, ExileLinkedForEffect), so a plane that was planeswalked away from
// and back is a new object with no claim on the old cards (CR 901.7a). The
// play permission is Colfenor's Plans' standing cast permission over exile
// for the cards exiled with this object, gated to the planar controller's own
// turn; the standing walk reads a face-up plane's permissions as it reads a
// permanent's (CR 901.7). The third ability reads the play off the event's
// exiled-with link (any row of the plane's: both exiling abilities count),
// and "that card's owner" is the owner of the card played or cast.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ed44d47b-2eea-4cb2-a091-07583bdf390f",
		Name:         "The Matrix of Time",
		Completeness: effects.CompletenessFull,
		GatedCastPermissions: []game.CastPermissionGate{{
			Permission: game.CastPermission{
				Zone:   game.ZoneExile,
				Filter: game.PermissionFilter{ExiledWithSource: true},
				Label:  "During your turn, you may play lands and cast spells from among cards exiled with The Matrix of Time",
			},
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				// Read under the permission walk's lock: ActivePlayer would lock again.
				seat := g.Turn.ActiveSeat
				return seat >= 0 && seat < len(g.Seats) && g.Seats[seat] != nil && g.Seats[seat].ID == controller
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("The Matrix of Time — each player exiles the top card of their library", theMatrixOfTimeEachExiles),
			effects.OnAny([]game.EventKind{game.EventCast, game.EventZoneMove}, theMatrixOfTimePlayedACardExiledWithIt,
				"The Matrix of Time — that card's owner loses 3 life and exiles the top card of their library", theMatrixOfTimeOwnerPays),
			effects.WheneverChaosEnsues("The Matrix of Time — create two Treasure tokens", effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 2})),
		},
	})
}

// theMatrixOfTimeExileTop exiles the top card of `owner`'s library linked to
// the plane object `ref`, if there is one.
func theMatrixOfTimeExileTop(g *game.Game, ref game.ObjectRef, owner uuid.UUID) error {
	p := g.PlayerByIDForEffect(owner)
	if p == nil || p.Library == nil {
		return nil
	}
	top, err := p.Library.Top()
	if err != nil {
		return nil
	}
	return g.ExileLinkedForEffect(ref, top.InstanceID)
}

func theMatrixOfTimeEachExiles(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if err := theMatrixOfTimeExileTop(g, ref, p.ID); err != nil {
			return err
		}
	}
	return nil
}

// theMatrixOfTimePlayedACardExiledWithIt is "whenever you play a land or cast
// a spell from among cards exiled with The Matrix of Time": the planar
// controller cast a spell from exile, or played a land from exile, and the
// card carried this plane object's link.
func theMatrixOfTimePlayedACardExiledWithIt(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	if ev.OldZone != game.ZoneExile || ev.ExiledWith == nil || ev.Actor != source.Controller {
		return false
	}
	switch {
	case ev.Kind == game.EventCast:
	case ev.Kind == game.EventZoneMove && ev.NewZone == game.ZoneBattlefield && ev.Played:
	default:
		return false
	}
	return *ev.ExiledWith == (game.PermissionCardRef{ID: source.InstanceID, Epoch: source.ObjectEpoch})
}

func theMatrixOfTimeOwnerPays(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if item.Trigger == nil {
		return nil
	}
	played, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok {
		return nil
	}
	ref, hasRef := ctx.SourceRef()
	if err := g.ChangePlayerLifeForEffect(item.SourceCardID, played.Owner, -3); err != nil {
		return err
	}
	if !hasRef {
		return nil
	}
	return theMatrixOfTimeExileTop(g, ref, played.Owner)
}
