package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OneOrMoreDamagedYourOpponents is "whenever one or more [creatures] you
// control deal damage to your opponents, … each of those opponents":
// Malcolm, Keen-Eyed Navigator and Breeches, Brazen Plunderer. The clause
// names no single player, so all the damage dealt at one time is ONE trigger
// (CR 603.2c, #9065), and the body gets every opponent that was hit.
//
// `hit` says whether one damage event counts. The opponents are recorded as
// the ability triggers, while the creatures are still there to ask about.
func OneOrMoreDamagedYourOpponents(label string, hit When, body func(ctx *Context, opponents []uuid.UUID) error) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			return g.IsOpponent(source.Controller, ev.Target) && hit(ev, source, lki, g)
		},
		Key: label,
		// Asked once the damage is all in; the count itself is not used.
		AtBatchEnd: ThatManyEvents(),
		Build: func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			for _, e := range g.EventsThisTurn() {
				if e.Kind != game.EventDealDamage || e.Batch != ev.Batch || !g.IsOpponent(source.Controller, e.Target) || !hit(e, source, lki, g) {
					continue
				}
				ref := game.ObjectRef{ID: e.Target} // a player, so no epoch
				if !slices.Contains(item.Params.Objects, ref) {
					item.Params.Objects = append(item.Params.Objects, ref)
				}
			}
			return item
		},
		Effect: func(g *game.Game, item *game.StackItem) error {
			var opponents []uuid.UUID
			for _, ref := range item.Params.Objects {
				opponents = append(opponents, ref.ID)
			}
			if len(opponents) == 0 && item.Trigger != nil {
				// A game saved before the list was recorded.
				opponents = []uuid.UUID{item.Trigger.Event.Target}
			}
			return body(NewContext(g, item), opponents)
		},
	}
}
