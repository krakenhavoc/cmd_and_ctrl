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
// permanent (Diminisher Witch's reading). CapturingBargained recorded the
// answer as the trigger went on the stack, so it survives the creature leaving
// in response (CR 400.7d); the live read is for a trigger saved before that.
func Gap7SourceWasBargained(g *game.Game, item *game.StackItem) bool {
	if item.Params.Amount > 0 {
		return true
	}
	src, ok := g.LookupCardForEffect(item.SourceCardID)
	return ok && DiminisherWitchWasBargained(game.Event{}, &src, game.Characteristic{}, g)
}

// CapturingBargained makes an enters trigger record in Params.Amount, as it is
// put on the stack, whether its permanent was bargained (CR 702.166b). It is
// S82OldB491WhenThisEntersCapturingKicked for bargain.
func CapturingBargained(t game.TriggeredAbility) game.TriggeredAbility {
	label := t.Key
	t.Build = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if DiminisherWitchWasBargained(ev, source, lki, g) {
			item.Params.Amount = 1
		}
		return item
	}
	return t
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
