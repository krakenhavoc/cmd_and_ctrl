package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f109_helpers.go — shared pieces for GAP7 batches f109 to f112,
// the Alchemy seek cards (S82, #6479, seam S7-03).

// S82F109ManaValueIs is the seek quality "a card with mana value n".
func S82F109ManaValueIs(n int) func(c game.Card) bool {
	return func(c game.Card) bool { return c.ManaValue() == n }
}

// S82F109SeekOnto is "seek N <quality> cards and put them onto the
// battlefield" with the entry's own options: tapped, face down (manifest
// or cloak) or neither. The pick is the seek's keyed random pick; the
// cards enter together straight from the library, as one simultaneous
// entry (CR 603.6a), never passing through the hand.
func S82F109SeekOnto(ctx *Context, player uuid.UUID, match func(c game.Card) bool, n int, opts game.ZoneEntryOptions) error {
	if player == uuid.Nil {
		player = ctx.Controller()
	}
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

// S82F109CreatureCardsMV3OrLessAmongYourCards counts the creature cards with
// mana value 3 or less among the cards in player's graveyard, hand and
// library (Inquisitor Captain's threshold). A token is not a card, and a
// card is counted once, in the one zone it is in.
func S82F109CreatureCardsMV3OrLessAmongYourCards(g *game.Game, player uuid.UUID) int {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return 0
	}
	n := 0
	for _, z := range []*game.Zone{p.Graveyard, p.Hand, p.Library} {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if c.IsCreature() && !c.IsToken() && c.ManaValue() <= 3 {
				n++
			}
		}
	}
	return n
}

// S82F109InquisitorCaptainEnters is Inquisitor Captain's whole enters
// trigger: "When this creature enters, if you cast it and there are twenty
// or more creature cards with mana value 3 or less among cards in your
// graveyard, hand, and library, seek two creature cards with mana value 3
// or less. Put one of them onto the battlefield and shuffle the other into
// your library."
//
// The intervening if (CR 603.4) is read as the ability triggers and again
// as it resolves. Both sought cards go to the hand together; the controller
// then picks which one enters (the other is shuffled in). A seek that finds
// one card puts that one onto the battlefield and shuffles nothing in.
func S82F109InquisitorCaptainEnters(label string) game.TriggeredAbility {
	holds := func(g *game.Game, you uuid.UUID) bool {
		return S82F109CreatureCardsMV3OrLessAmongYourCards(g, you) >= 20
	}
	return On(game.EventETB, AllOf(Self, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return source != nil && source.Provenance.FromZone != "" && holds(g, source.Controller)
	}), label, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		if ctx.CastProvenance().FromZone == "" || !holds(g, ctx.Controller()) {
			return nil
		}
		ids := SeekPick(ctx, ctx.Controller(), func(c game.Card) bool {
			return c.IsCreature() && c.ManaValue() <= 3
		}, 2)
		if len(ids) == 0 {
			return nil
		}
		return g.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, game.KeyedTail{
			Ref: s82F109CaptainSought, Player: ctx.Controller(), Source: item.SourceCardID,
		})
	})
}

// s82F109CaptainSought asks which sought card enters. An on-disk key: never
// renamed, never reused.
var s82F109CaptainSought = game.RegisterTail("s82-gap7-f109/inquisitor-captain-sought", func(g *game.Game, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    o.Tail.Player,
		FromPlayer: o.Tail.Player,
		Source:     o.Tail.Source,
		Question:   "Inquisitor Captain — put one of the sought cards onto the battlefield",
		Cards:      o.IDs,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneHand,
		ThenKey:    s82F109CaptainPick,
		Carry:      o.IDs,
	})
	return nil
})

// s82F109CaptainPick puts the chosen card onto the battlefield, then shuffles
// the other sought card into the library. An on-disk key: never renamed,
// never reused.
var s82F109CaptainPick = game.RegisterChooseCardsThen("choose-cards/s82-gap7-f109-inquisitor-captain-pick", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	var rest []uuid.UUID
	for _, id := range r.Carry {
		if id != r.Picked[0] {
			rest = append(rest, id)
		}
	}
	return g.PutFromHandOntoBattlefieldKeyedForEffect(r.Picked[0], game.HandEntryOptions{}, game.KeyedTail{
		Ref: s82F109CaptainShuffleOther, Player: r.Chooser, Source: r.Source, Carry: rest,
	})
})

// s82F109CaptainShuffleOther tucks the card that did not enter into the
// library and shuffles. An on-disk key: never renamed, never reused.
var s82F109CaptainShuffleOther = game.RegisterTail("s82-gap7-f109/inquisitor-captain-shuffle-other", func(g *game.Game, o game.TailOutcome) error {
	var inHand []uuid.UUID
	for _, id := range o.Tail.Carry {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneHand {
			inHand = append(inHand, id)
		}
	}
	if len(inHand) == 0 {
		return nil
	}
	return g.TuckCardsToLibraryKeyedForEffect(inHand, game.TuckOptions{}, game.KeyedTail{Ref: ThenShuffle, Player: o.Tail.Player, Source: o.Tail.Source})
})

// S82F109AnyPermanentYouControlTurnedFaceUp is "whenever this creature or
// another permanent you control is turned face up": the event names a
// permanent its source's controller controls (CR 708.8).
func S82F109AnyPermanentYouControlTurnedFaceUp(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventTurnedFaceUp || source == nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller
}
