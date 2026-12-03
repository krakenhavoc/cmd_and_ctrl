package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f133_helpers.go — S82 GAP7 batch f133 (#6479): the shared
// vocabulary of the Alchemy Wilds of Eldraine cards that return a card and
// then change it perpetually.

// Gap7SourceWasBargained is "if <this creature> was bargained" read as the
// resolving enters trigger's own rider (not an intervening "if"): the
// bargain cost's index is among those the resolution path carried onto the
// permanent (Diminisher Witch's reading), from the source as it last
// existed.
func Gap7SourceWasBargained(g *game.Game, item *game.StackItem) bool {
	src, ok := g.LookupCardForEffect(item.SourceCardID)
	return ok && DiminisherWitchWasBargained(game.Event{}, &src, game.Characteristic{}, g)
}

// Gap7ReturnSpellOrPermanentThenGrant is "Return up to one target spell or
// nonland permanent to its owner's hand. If <condition>, that card
// perpetually gains '<ability>'": the target is returned (a spell goes back
// to its owner's hand unless it is a copy, a permanent is bounced) and,
// when `then` says so and the card is now in a hand, it perpetually gains
// the bundle `grant` (a key some card declares in Spec.Grants). A target
// that is no longer legal does nothing (CR 608.2b).
func Gap7ReturnSpellOrPermanentThenGrant(grant string, then func(g *game.Game, item *game.StackItem) bool) func(*game.Game, *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, t := range ctx.LegalTargets() {
			if t.Kind != game.TargetCard {
				continue
			}
			z := g.FindCardZoneForEffect(t.ID)
			if z == nil {
				return nil
			}
			var err error
			switch z.Kind {
			case game.ZoneStack:
				err = ReturnSpellToHand{StackID: t.ID}.Apply(ctx)
			case game.ZoneBattlefield:
				err = BounceToHand{Target: t.ID}.Apply(ctx)
			default:
				return nil
			}
			if err != nil {
				return err
			}
			if then(g, item) {
				if now := g.FindCardZoneForEffect(t.ID); now != nil && now.Kind == game.ZoneHand {
					return PerpetuallyModifyCard(ctx, t.ID, game.GrantAbilitiesMod(grant))
				}
			}
			return nil
		}
		return nil
	}
}
