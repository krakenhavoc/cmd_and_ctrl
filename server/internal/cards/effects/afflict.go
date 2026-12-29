package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// AfflictDefenderLoses is the body of afflict N (CR 702.130a): "Whenever
// this creature becomes blocked, defending player loses N life." The
// defending player is the becomes-blocked event's Actor, and the loss is
// life loss, not damage. Cyberman Patrol grants it and Neheb, the Eternal
// prints it; each declares its own becomes-blocked condition.
//
// It is a Do of TheBlockedDefenderLosesLife, so the row declares its step
// and the trigger-order check can read it (#8693).
func AfflictDefenderLoses(n int) Effect {
	return Do(TheBlockedDefenderLosesLife{N: n})
}

// TheBlockedDefenderLosesLife is "defending player loses N life" on a
// "whenever this creature becomes blocked" row: the Actor of the item's
// triggering EventBecomesBlocked loses N life, named to the item's source
// and no damage. A player who has left the game loses nothing.
type TheBlockedDefenderLosesLife struct {
	N int
}

func (s TheBlockedDefenderLosesLife) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil {
		return nil
	}
	defender := item.Trigger.Event.Actor
	if defender == uuid.Nil || ctx.Game.PlayerByIDForEffect(defender) == nil {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(item.SourceCardID, defender, -s.N)
}

func (s TheBlockedDefenderLosesLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintBlockedDefenderLosesLife, N: s.N}, s.N > 0
}

// Afflict is "Afflict N" (CR 702.130a) as a triggered ability: "Whenever
// this creature becomes blocked, defending player loses N life." `name`
// heads the stack label, "<card> — afflict N: defending player loses N
// life". It is for an ability given to a creature as a bundle (an ability
// sticker, ADR 0208); a card that prints afflict declares its own row.
func Afflict(n int, name string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventBecomesBlocked},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.Kind == game.EventBecomesBlocked && ev.Target == source.InstanceID
		},
		Key:    name + " — afflict " + strconv.Itoa(n) + ": defending player loses " + strconv.Itoa(n) + " life",
		Effect: AfflictDefenderLoses(n),
	}
}
