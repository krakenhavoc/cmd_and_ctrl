package effects

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d126_helpers.go — S82 gap batch d126 (#5460).
//
//	Perforator Crocodile  "When this creature enters, for each creature your
//	                      opponents control, conjure a card named Stab Wound
//	                      onto the battlefield attached to that creature."
//
// ConjureAttachedToEachOpponentCreature is that clause: one conjured card
// per creature an opponent of the controller controls as the ability
// resolves, all entering together (CR 608.2f, one instruction), each with
// its own host fixed by game.ConjureSpec.AttachTo.

// ConjureAttachedToEachOpponentCreature conjures one card named Name onto
// the battlefield, attached to each creature the controller's opponents
// control.
type ConjureAttachedToEachOpponentCreature struct {
	Name string
}

func (c ConjureAttachedToEachOpponentCreature) Apply(ctx *Context) error {
	opponents := ctx.Opponents()
	var hosts []game.TargetRef
	for _, card := range ctx.Game.BattlefieldCardsForEffect() {
		if !card.IsCreature() || !slices.Contains(opponents, card.Controller) {
			continue
		}
		hosts = append(hosts, game.TargetRef{Kind: game.TargetCard, ID: card.InstanceID})
	}
	if len(hosts) == 0 {
		return nil
	}
	names := make([]string, len(hosts))
	for i := range names {
		names[i] = c.Name
	}
	_, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
		Player:   ctx.Controller(),
		Source:   ctx.Source(),
		Names:    names,
		Zone:     game.ZoneBattlefield,
		AttachTo: hosts,
	})
	return err
}

// CheckConjureAttachedToEach is the boot guard for the effect above: the
// name must have a printed record.
func CheckConjureAttachedToEach(card string, c ConjureAttachedToEachOpponentCreature) ConjureAttachedToEachOpponentCreature {
	registerConjurables()
	if _, ok := game.ConjurableTemplate(c.Name); !ok {
		panic(fmt.Sprintf("effects: %s conjures %q, which has no record in conjurable_cards.go", card, c.Name))
	}
	return c
}
