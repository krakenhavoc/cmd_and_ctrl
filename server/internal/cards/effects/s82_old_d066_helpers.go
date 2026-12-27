package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d066_helpers.go — GAP5 batch d066 (Darksteel, #5605): the Pulse
// cycle's "Then if <an opponent> has more <life, cards, creatures> than you,
// return this to its owner's hand."
//
// The comparison is made as the spell's last instruction, after whatever the
// spell asked first has settled, and the spell is marked to go to its owner's
// hand instead of its graveyard as the resolution ends
// (game.MarkResolvingSpellReturnsToHandForEffect, Unexpected Results' exit).
// The spell is not in its owner's hand while it resolves, so the count of
// "your" cards never includes it.

// OldD066LiveOpponents are the seats other than `you` still in the game.
func OldD066LiveOpponents(g *game.Game, you uuid.UUID) []*game.Player {
	var out []*game.Player
	for _, p := range g.Seats {
		if p != nil && PlayerIsAnOpponent(g, you, p.ID) && !p.Eliminated {
			out = append(out, p)
		}
	}
	return out
}

// OldD066AnOpponentHasMoreLife is "an opponent has more life than you".
func OldD066AnOpponentHasMoreLife(g *game.Game, you uuid.UUID) bool {
	me := g.PlayerByIDForEffect(you)
	if me == nil {
		return false
	}
	for _, p := range OldD066LiveOpponents(g, you) {
		if p.Life > me.Life {
			return true
		}
	}
	return false
}

// OldD066PlayerHasMoreCardsInHand is "<that player> has more cards in hand
// than you".
func OldD066PlayerHasMoreCardsInHand(g *game.Game, other, you uuid.UUID) bool {
	a, b := g.PlayerByIDForEffect(other), g.PlayerByIDForEffect(you)
	if a == nil || b == nil || a.Hand == nil || b.Hand == nil {
		return false
	}
	return len(a.Hand.Cards) > len(b.Hand.Cards)
}

// OldD066AnOpponentHasMoreCardsInHand is "an opponent has more cards in hand
// than you".
func OldD066AnOpponentHasMoreCardsInHand(g *game.Game, you uuid.UUID) bool {
	for _, p := range OldD066LiveOpponents(g, you) {
		if OldD066PlayerHasMoreCardsInHand(g, p.ID, you) {
			return true
		}
	}
	return false
}

// OldD066AnOpponentControlsMoreCreatures is "an opponent controls more
// creatures than you".
func OldD066AnOpponentControlsMoreCreatures(g *game.Game, you uuid.UUID) bool {
	mine := CreaturesControlledBy(g, you)
	for _, p := range OldD066LiveOpponents(g, you) {
		if CreaturesControlledBy(g, p.ID) > mine {
			return true
		}
	}
	return false
}

// OldD066ReturnSpellToHand marks the resolving spell `spell` to go to its
// owner's hand instead of its graveyard as its resolution ends.
func OldD066ReturnSpellToHand(g *game.Game, spell uuid.UUID) {
	g.MarkResolvingSpellReturnsToHandForEffect(spell)
}

// OldD066PulseOfTheGridDone is the end of Pulse of the Grid's discard: "Then
// if an opponent has more cards in hand than you, return Pulse of the Grid to
// its owner's hand." An on-disk key: never renamed, never reused.
var OldD066PulseOfTheGridDone = game.RegisterDiscardThen("discard-then/old-d066-pulse-of-the-grid",
	func(g *game.Game, r game.DiscardsDone) error {
		if OldD066AnOpponentHasMoreCardsInHand(g, r.Player) {
			OldD066ReturnSpellToHand(g, r.Source)
		}
		return nil
	})

// OldD066PulseOfTheGrid is "Draw two cards, then discard a card. Then if an
// opponent has more cards in hand than you, return this to its owner's hand."
func OldD066PulseOfTheGrid(item *game.StackItem, ctx *Context) error {
	if err := (DrawCards{Player: ctx.Controller(), N: 2}).Apply(ctx); err != nil {
		return err
	}
	g := ctx.Game
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player:   ctx.Controller(),
		Source:   ctx.Source(),
		N:        1,
		Question: "Pulse of the Grid — discard a card",
		Asked:    game.NewAskedItem(item),
	}, OldD066PulseOfTheGridDone, nil)
}

// OldD066DiscardRevealedThenCompare is the end of the reveal-three-and-pick: the chosen
// card is discarded, then "if that player has more cards in hand than you,
// return this to its owner's hand".
func OldD066DiscardRevealedThenCompare(ctx *Context, owner, card uuid.UUID) error {
	if err := OldD039DiscardRevealedCard(ctx, owner, card); err != nil {
		return err
	}
	if OldD066PlayerHasMoreCardsInHand(ctx.Game, owner, ctx.Controller()) {
		OldD066ReturnSpellToHand(ctx.Game, ctx.Source())
	}
	return nil
}

// OldD066MirrorImprint is Panoptic Mirror's "You may exile an instant or sorcery
// card with mana value X from your hand": x is the value announced, the pick is
// over the matching cards (none asks nothing), and the card picked is exiled
// linked to the object that asked (CR 607.2a).
func OldD066MirrorImprint(g *game.Game, item *game.StackItem, x int) error {
	if _, ok := g.SourceObjectForEffect(item); !ok {
		return nil
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Hand == nil {
		return nil
	}
	var candidates []uuid.UUID
	for _, c := range p.Hand.Cards {
		if (c.IsInstant() || c.IsSorcery()) && c.ManaValue() == x {
			candidates = append(candidates, c.InstanceID)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Panoptic Mirror — you may exile an instant or sorcery card with mana value X from your hand",
		Cards:    candidates,
		Min:      0,
		Max:      1,
		ThenKey:  oldD066MirrorImprintPick,
		LiveZone: game.ZoneHand,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// oldD066MirrorImprintPick is the picked card exiled linked to the object that
// asked. An on-disk key: never renamed, never reused.
var oldD066MirrorImprintPick = AskedPick("choose-cards/old-d066-panoptic-mirror-imprint", func(ctx *Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	ref, ok := ctx.Game.SourceObjectForEffect(ctx.Item)
	if !ok {
		return nil
	}
	return ctx.Game.ExileLinkedForEffect(ref, r.Picked[0])
})
