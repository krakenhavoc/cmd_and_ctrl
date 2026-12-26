package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f243_helpers.go — GAP7 batch f243 (#6479): The Zassacre Zirl.

// DestroyCommanderThenMaybeStopBeingOne is The Zassacre Zirl's "destroy
// target commander an opponent controls. If its owner has two or more
// commanders, that card stops being a commander.": destroy the target, then,
// when its owner has two or more commanders (counted in every zone, so the
// target counts itself), take the designation off it. The second sentence is
// not conditional on the destruction (an indestructible commander still stops
// being one), and a target that has left the battlefield is still a card whose
// owner can be asked. A target that is no longer legal does nothing (CR 608.2b).
func DestroyCommanderThenMaybeStopBeingOne(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	t, ok := FirstLegalTarget(ctx)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	if err := (DestroyTarget{Target: t.ID}).Apply(ctx); err != nil {
		return err
	}
	// The card is in some zone now (graveyard, command zone, or still on the
	// battlefield if it was not destroyed); its owner does not change.
	if target, found := g.LookupCardForEffect(t.ID); found && len(g.OwnedCommandersForEffect(target.Owner)) >= 2 {
		g.StopBeingCommanderForEffect(target.Owner, t.ID)
	}
	return nil
}

// AnotherCommanderDied is "whenever another Commander dies": a commander
// other than the trigger's source, anyone's, that left the battlefield for the
// graveyard. The commander designation is read from the card as it is now
// (CR 903.3: it belongs to the card), so a commander that stopped being one
// before dying is not counted.
func AnotherCommanderDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard || ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.CommanderForEffect()
}
