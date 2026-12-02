package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d098_helpers.go — helpers shared by the cards of gap batch d098
// (Time Spiral, #5596).

// EnteredCreatureGetsUntilEOT is "that creature gets +P/+T until end of turn"
// for the creature whose entry triggered the ability (Ambuscade Shaman, Primal
// Forcemage), applied only while it is still on the battlefield as the ability
// resolves (Ogre Battledriver's read).
func EnteredCreatureGetsUntilEOT(name string, power, toughness int) Effect {
	label := name + " — " + fmt.Sprintf("%+d/%+d", power, toughness) + " until end of turn"
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		info, ok := ctx.TriggeringPermanent()
		if !ok || info.Left {
			return nil
		}
		return BoostUntilEOT{Target: ctx.Trigger().Object.Ref().ID, Power: power, Toughness: toughness, Label: label}.Apply(ctx)
	}
}

// EnteredSinceYourLastTurnEnded is the target predicate "that entered since
// your last turn ended" (Premature Burial), "your" being the player the clause
// is chosen for. A turn ends as the next one begins, so the boundary is the
// first EventTurnBegan after the last turn the player took that has since
// ended (the turn in progress, theirs or not, has not ended); a permanent
// qualifies when its latest entry event is after that point. The game's first turn has no begin event and ends as the first logged turn begins. A player with no
// finished turn yet has no boundary: everything has entered since. A permanent
// that left and came back is a new object whose entry is its latest one
// (CR 400.7). Read under the game lock, from the event log.
func EnteredSinceYourLastTurnEnded() CardPredicate {
	return func(g *game.Game, you uuid.UUID, c game.Card) bool {
		var boundary uint64
		var later uint64
		found := false
		for i := len(g.Events) - 1; i >= 0; i-- {
			ev := g.Events[i]
			if ev.Kind != game.EventTurnBegan {
				continue
			}
			if ev.Actor == you && later != 0 {
				boundary, found = later, true
				break
			}
			later = ev.Seq
		}
		// The game's first turn begins with no EventTurnBegan: it is the
		// starting seat's, and it ended as the first logged turn began.
		if !found && later != 0 && g.StartingSeat >= 0 && g.StartingSeat < len(g.Seats) && g.Seats[g.StartingSeat].ID == you {
			boundary = later
		}
		for i := len(g.Events) - 1; i >= 0; i-- {
			ev := g.Events[i]
			if ev.Kind == game.EventETB && ev.CardID == c.InstanceID {
				return ev.Seq > boundary
			}
		}
		return false
	}
}

// AddTimeCounterToThisSuspended is "that player may put a time counter on this
// card" for a card that is suspended (Pardic Dragon): the counter goes on the
// same exiled object the trigger came from (CR 400.7), and only while it is
// still suspended (CR 702.62b). Nihilith's removal, reversed.
func AddTimeCounterToThisSuspended(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	z := g.FindCardZoneForEffect(ref.ID)
	if z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	c, ok := g.LookupCardForEffect(ref.ID)
	if !ok || c.ObjectEpoch != ref.Epoch || !game.CardIsSuspended(c) {
		return nil
	}
	return g.AddCounterForEffect(ref.ID, game.CounterTime, 1)
}
