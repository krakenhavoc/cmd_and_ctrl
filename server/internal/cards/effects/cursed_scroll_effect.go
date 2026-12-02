package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// cursed_scroll_effect.go — "Choose a card name, then reveal a card at random
// from your hand. If that card has the chosen name, this <permanent> deals 2
// damage to any target." Cursed Scroll and Magus of the Scroll print the same
// words (S82 #5628, #5596); each passes its own name for the prompts.

// NameThenRevealForTwoDamage is the effect of that ability. The target is
// chosen as the ability goes on the stack (CR 601.2c); the name is asked as it
// resolves and the random card is revealed to the table.
func NameThenRevealForTwoDamage(name string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		g.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
			name+" — choose a card name", ctx.ItemTail(cursedScrollNamed(name)))
		return nil
	}
}

func cursedScrollNamed(name string) game.TailRef {
	switch name {
	case "Magus of the Scroll":
		return magusOfTheScrollNamed
	}
	return cursedScrollNamedTail
}

var cursedScrollNamedTail = CardTail("card-name/s82-old-b757-cursed-scroll", namedThenReveal("Cursed Scroll"))

var magusOfTheScrollNamed = CardTail("card-name/s82-old-d097-magus-of-the-scroll", namedThenReveal("Magus of the Scroll"))

func namedThenReveal(name string) func(ctx *Context, o game.TailOutcome) error {
	return func(ctx *Context, o game.TailOutcome) error {
		id, ok := OldB639RevealRandomFromHand(ctx, ctx.Controller(), name+" — a card at random from your hand")
		if !ok {
			return nil
		}
		c, found := ctx.Game.LookupCardForEffect(id)
		if !found || !game.CardNameMatches(c, o.Tail.Word) {
			return nil
		}
		for _, t := range ctx.LegalTargets() {
			return DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 2}.Apply(ctx)
		}
		return nil
	}
}
