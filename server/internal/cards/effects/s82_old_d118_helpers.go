package effects

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD118CreaturesOfTypeThatDiedThisTurn counts the creatures with the creature
// type `subtype` that died this turn, any controller, read off each exit's
// last-known characteristics (CR 603.10a): Silent-Chant Zubera's "each Zubera
// that died this turn". A changeling that died counts as every type.
func OldD118CreaturesOfTypeThatDiedThisTurn(g *game.Game, subtype string) int {
	n := 0
	for _, ev := range g.EventsThisTurn() {
		c, died := DiedCreature(ev, g)
		if !died {
			continue
		}
		if ev.LastKnownAllCreatureTypes || slices.Contains(ev.LastKnownSubtypes, subtype) || c.HasSubtypeWord(subtype) && len(ev.LastKnownSubtypes) == 0 {
			n++
		}
	}
	return n
}

// OldD118BounceTheTarget is "Return target creature to its owner's hand" as an
// ability's effect: the first legal target goes to its owner's hand.
func OldD118BounceTheTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	targets := ctx.LegalTargets()
	if len(targets) == 0 || targets[0].Kind != game.TargetCard {
		return nil
	}
	return BounceToHand{Target: targets[0].ID}.Apply(ctx)
}
