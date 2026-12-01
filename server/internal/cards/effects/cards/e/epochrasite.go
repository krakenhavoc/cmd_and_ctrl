package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Epochrasite — Artifact Creature — Construct {2}, 1/1 (Commander 2014, S82 gap
// batch c013, #5553):
//
//	"This creature enters with three +1/+1 counters on it if you didn't cast
//	 it from your hand.
//	 When this creature dies, exile it with three time counters on it and it
//	 gains suspend."
//
// The entry counters are a self-replacement (CR 614.1c) that applies unless
// the permanent was cast from its owner's hand (Venser's read of the cast
// provenance; an entry with no cast at all, such as a suspend cast from exile
// or a reanimation, counts as not cast from hand). The dies trigger exiles the
// card from the graveyard, then puts three time counters on it and gives it
// suspend (Sibylline Soothsayer's tail, CR 702.62a); a card that left the
// graveyard in response is left alone (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "54e2d2ff-51d2-48a5-ab2e-7d9de8c78b7e",
		Name:         "Epochrasite",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			RowLabel:  "Enters with three +1/+1 counters on it if you didn't cast it from your hand.",
			EntryOnly: true,
			Watches:   []game.EventKind{game.EventZoneMove},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventMove && ev.NewZone == game.ZoneBattlefield &&
					src != nil && ev.CardID == src.InstanceID && !g.EntryCastFromHandForEffect(ev)
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.AddCounterAtETB(game.CounterPlusOne, 3)
				return nil
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Epochrasite — exile it with three time counters on it; it gains suspend", func(g *game.Game, item *game.StackItem) error {
				dead := item.Trigger.Event.CardID
				if dead == uuid.Nil {
					return nil
				}
				if z := g.FindCardZoneForEffect(dead); z == nil || z.Kind != game.ZoneGraveyard {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return effects.ExileTarget{Target: dead, ThenTail: ctx.TailN(effects.GapB88SuspendedWithTimeCounters, 3)}.Apply(ctx)
			}),
		},
	})
}
