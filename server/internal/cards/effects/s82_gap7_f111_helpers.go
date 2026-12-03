package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f111_helpers.go — shared pieces for GAP7 batch f111, Alchemy
// seek cards of Streets of New Capenna, Outlaws of Thunder Junction,
// Murders at Karlov Manor and Strixhaven (S82, #6479, seam S7-03).

// S82F111ManaValueIs is the seek quality "a card with mana value n".
func S82F111ManaValueIs(n int) func(c game.Card) bool {
	return func(c game.Card) bool { return c.ManaValue() == n }
}

// S82F111HighestManaValueAtMost is the seek quality "a card with the highest
// mana value among cards in your library with mana value x or less": the
// quality is read off the library as the seek happens, and every card at that
// highest value is a candidate, one chosen at random.
func S82F111HighestManaValueAtMost(g *game.Game, player uuid.UUID, x int) func(c game.Card) bool {
	best := -1
	if p := g.PlayerByIDForEffect(player); p != nil && p.Library != nil {
		for _, c := range p.Library.Cards {
			if mv := c.ManaValue(); mv <= x && mv > best {
				best = mv
			}
		}
	}
	return func(c game.Card) bool { return best >= 0 && c.ManaValue() == best }
}

// S82F111HighestManaValueAtMostSeek is "seek a card with the highest mana
// value among cards in your library with mana value <x> or less".
func S82F111HighestManaValueAtMostSeek(ctx *Context, x int) error {
	return Seek{N: 1, Match: S82F111HighestManaValueAtMost(ctx.Game, ctx.Controller(), x)}.Apply(ctx)
}

// S82F111YourCreatureCount is how many creatures player controls.
func S82F111YourCreatureCount(g *game.Game, player uuid.UUID) int {
	n := 0
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == player && c.IsCreature() {
			n++
		}
	}
	return n
}

// S82F111ExactlyOneCreature is the AppliesTo of Solitary Defiance's two
// grants: the target is a creature its source's controller controls, and it
// is the only creature that player controls.
func S82F111ExactlyOneCreature(target *game.Card, g *game.Game, source *game.Card) bool {
	return target.IsCreature() && target.Controller == source.Controller &&
		S82F111YourCreatureCount(g, source.Controller) == 1
}

// S82F111SoughtThisBatchSharesATypeWith is Diviner of Fates' seek quality:
// "a card that shares a card type with one of the discarded cards", read off
// the discard events of the same batch as the trigger.
func S82F111DiscardedTypes(g *game.Game, item *game.StackItem) []string {
	if item.Trigger == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, ev := range g.Events {
		if ev.Kind != game.EventDiscardCard || ev.Actor != item.Controller || ev.Batch != item.Trigger.Event.Batch {
			continue
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			continue
		}
		for _, t := range []string{"artifact", "battle", "creature", "enchantment", "instant", "land", "planeswalker", "sorcery", "kindred"} {
			if c.HasCardType(t) && !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	return out
}

// S82F111ChoiceOfFortunes is Choice of Fortunes' whole resolution: "Seek two
// cards. You may shuffle them into your library. If you do, seek two cards.
// You have no maximum hand size for the rest of the game."
func S82F111ChoiceOfFortunes(ctx *Context) error {
	if err := ctx.Game.SetMaxHandSizeForEffect(ctx.Controller(), game.NoMaxHandSize); err != nil {
		return err
	}
	ids := SeekPick(ctx, ctx.Controller(), nil, 2)
	if len(ids) == 0 {
		return nil
	}
	return ctx.Game.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, game.KeyedTail{
		Ref: s82F111FortunesSought, Player: ctx.Controller(), Source: ctx.Source(),
	})
}

var s82F111FortunesSought = game.RegisterTail("s82-gap7-f111/choice-of-fortunes-sought", func(g *game.Game, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return MayChoice{
		Player:   o.Tail.Player,
		Question: "Choice of Fortunes — shuffle the sought cards into your library? If you do, seek two cards.",
		Then:     s82F111FortunesAnswer,
		Carry:    o.IDs,
	}.Apply(KeyedContext(g, o.Tail.Player, o.Tail.Source))
})

var s82F111FortunesAnswer = MayYes("confirm/s82-gap7-f111-choice-of-fortunes", func(ctx *Context, r game.ConfirmAnswer) error {
	var inHand []uuid.UUID
	for _, id := range r.Carry {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneHand {
			inHand = append(inHand, id)
		}
	}
	if len(inHand) == 0 {
		return Seek{N: 2}.Apply(ctx)
	}
	return ctx.Game.TuckCardsToLibraryKeyedForEffect(inHand, game.TuckOptions{}, game.KeyedTail{
		Ref: s82F111FortunesShuffled, Player: ctx.Controller(), Source: ctx.Source(),
	})
})

var s82F111FortunesShuffled = CardTail("then/s82-gap7-f111-choice-of-fortunes-shuffled", func(ctx *Context, _ game.TailOutcome) error {
	if err := ctx.Game.ShuffleLibraryForEffect(ctx.Controller()); err != nil {
		return err
	}
	return Seek{N: 2}.Apply(ctx)
})

// CardsInPlayerGraveyard is how many cards are in player's graveyard.
func CardsInPlayerGraveyard(g *game.Game, player uuid.UUID) int {
	if p := g.PlayerByIDForEffect(player); p != nil && p.Graveyard != nil {
		return p.Graveyard.Size()
	}
	return 0
}

// S82F111SeekToGraveyard is Archaeomancer's Spade's "seek two cards with
// flashback and put them into your graveyard": the sought cards go from the
// library to the graveyard, never to the hand.
func S82F111SeekToGraveyard(ctx *Context) error {
	player := ctx.Controller()
	for _, id := range SeekPick(ctx, player, game.HasFlashback, 2) {
		if err := ctx.Game.PutFromLibraryIntoGraveyardForEffect(player, id); err != nil {
			return err
		}
	}
	return nil
}

// S82F111SeekOnto is "seek N <quality> cards and put them onto the
// battlefield" with the entry's own options (tapped, or neither): the pick is
// the seek's keyed random pick, and the cards enter together straight from
// the library as one simultaneous entry (CR 603.6a), never passing through
// the hand.
func S82F111SeekOnto(ctx *Context, match func(c game.Card) bool, n int, opts game.ZoneEntryOptions) error {
	player := ctx.Controller()
	ids := SeekPick(ctx, player, match, n)
	if len(ids) == 0 {
		return nil
	}
	entries := make([]game.BatchEntry, 0, len(ids))
	for _, id := range ids {
		entries = append(entries, game.BatchEntry{CardID: id, From: game.ZoneLibrary})
	}
	if opts.Controller == uuid.Nil {
		opts.Controller = player
	}
	return ctx.Game.PutOntoBattlefieldTogetherKeyedForEffect(entries, opts, game.KeyedTail{})
}

// S82F111YouDiscarded is the When "you discarded a card".
func S82F111YouDiscarded(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return DiscardedByYou(ev, source)
}

// CardSharesATypeWithAny is the quality "a card that shares a card type with one
// of" the named lowercase types (Diviner of Fates).
func CardSharesATypeWithAny(types []string) func(c game.Card) bool {
	return func(c game.Card) bool {
		for _, t := range types {
			if c.HasCardType(t) {
				return true
			}
		}
		return false
	}
}
