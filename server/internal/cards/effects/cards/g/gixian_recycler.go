package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gixian Recycler — Artifact Creature — Phyrexian Horror {2}, 3/1 (Year of the
// Brothers' War, Arena Alchemy; #6479):
//
//	"When Gixian Recycler dies or is put into your graveyard from your hand or
//	 library, conjure a card named Gixian Recycler into your graveyard.
//	 Unearth {1}{B}"
//
// One printed ability with three conditions, one row working from the graveyard
// (the card is there by the time it is looked at): dying is a zone move from the
// battlefield, a discard and a mill each reach the graveyard through their own
// event, and only the owner's count ("your graveyard"). A card conjured into the graveyard arrives from no zone, so it
// does not trigger another conjure. An unearthed Recycler that dies is exiled
// instead (unearth's own replacement), and so conjures nothing.
//
// No simplification.
func init() {
	const label = "Gixian Recycler — conjure a card named Gixian Recycler into your graveyard"
	body := effects.Do(effects.CheckConjure("Gixian Recycler", effects.Conjure{Names: []string{"Gixian Recycler"}, Zone: game.ZoneGraveyard}))
	effects.Register(effects.Spec{
		OracleID:     "7d0c3826-1a54-458f-9665-d34c6e1ed304",
		Name:         "Gixian Recycler",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Unearth("{1}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.OnAny([]game.EventKind{game.EventZoneMove, game.EventMill, game.EventDiscardCard},
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					if ev.CardID != source.InstanceID {
						return false
					}
					switch ev.Kind {
					case game.EventZoneMove:
						return ev.OldZone == game.ZoneBattlefield && ev.NewZone == game.ZoneGraveyard
					case game.EventMill, game.EventDiscardCard:
						return ev.Actor == source.Owner
					}
					return false
				}, label, body)),
		},
	})
}
