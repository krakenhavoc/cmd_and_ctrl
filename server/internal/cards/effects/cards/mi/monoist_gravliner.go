package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Monoist Gravliner — Artifact — Spacecraft {1}{B} (Alchemy: Edge of
// Eternities, S82 GAP8 g049, seam S8-30, #6479):
//
//	"Whenever a creature stations this Spacecraft, that creature
//	 perpetually gains deathtouch and lifelink.
//	 Station (Tap another untapped creature you control: Put charge
//	 counters equal to its power on this. Station only as a sorcery.)
//	 6+ | Flying, Deathtouch, Lifelink   2/3"
//
// A creature stations a permanent when it is tapped to pay that permanent's
// station cost (CR 702.184a), so the trigger watches the station ability
// being activated: the EventActivateAbility this Spacecraft emits under
// StationLabel. The event names the activated item (StackItemID), whose
// station ability's tap-another cost is paid just after that event, as the
// ability is on the stack (#758), and each tap is noted in the turn's
// TappedToPay record against this Spacecraft. The trigger notes how many
// taps this object had paid with before it (Params.Amount) and reads its own
// creature as the next one at resolution, so two stations in one turn each
// name their own creature and a countered station ability still stationed.
// The keywords are perpetual (seam S7-04): they stay with that card wherever
// it goes. A creature that left the battlefield before the trigger resolved
// is a new object (CR 400.7) and gains nothing.
//
// No simplification.
func init() {
	const label = "Monoist Gravliner — that creature perpetually gains deathtouch and lifelink"
	trigger := effects.On(game.EventActivateAbility, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return source != nil && ev.CardID == source.InstanceID && ev.Label == effects.StationLabel
	}, label, func(g *game.Game, item *game.StackItem) error {
		taps := g.TappedToPayRecordsForEffect(item.Params.Object)
		if item.Params.Amount >= len(taps) {
			return nil
		}
		c := taps[item.Params.Amount]
		if !effects.OnBattlefield(g, c.ID) || g.ObjectEpochForEffect(c.ID) != c.Epoch {
			return nil
		}
		for _, kw := range []string{"deathtouch", "lifelink"} {
			if err := g.GainKeywordPerpetuallyForEffect(c.ID, kw); err != nil {
				return err
			}
		}
		return nil
	})
	trigger.Build = func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		ship := game.ObjectRef{ID: source.InstanceID, Epoch: source.ObjectEpoch}
		item.Params.Object = ship
		item.Params.Amount = len(g.TappedToPayRecordsForEffect(ship))
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "53463e9d-fd32-411c-8233-db4ea29427ff",
		Name:         "Monoist Gravliner",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{trigger},
		Activated:    []effects.ActivatedAbility{effects.Station()},
		Static:       append(effects.SpacecraftAt(6, 2, 3), effects.ThresholdKeywords(6, "flying", "deathtouch", "lifelink")),
	})
}
