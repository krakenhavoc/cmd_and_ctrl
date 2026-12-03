package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f112_helpers.go — shared pieces for GAP7 batch f112, the Alchemy
// seek cards of Tarkir: Dragonstorm, Wilds of Eldraine and Murders at
// Karlov Manor (S82, #6479, seam S7-03).

// S82F112SeekOnto is "seek N <quality> cards and put them onto the
// battlefield" (or "and manifest it") with the entry's own options: the pick
// is the seek's keyed random pick and the cards enter together straight from
// the library as one simultaneous entry (CR 603.6a), never passing through
// the hand.
func S82F112SeekOnto(ctx *Context, match func(c game.Card) bool, n int, opts game.ZoneEntryOptions) error {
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

// S82F112LandOrNonland is the quality "a card of the chosen kind": a land
// card, or a nonland card.
func S82F112LandOrNonland(land bool) func(c game.Card) bool {
	return func(c game.Card) bool { return c.IsLand() == land }
}

// S82F112SecretLandOrNonland asks the controller to secretly choose land or
// nonland (a one-voter secret choice round, ADR 0180 amendment) and runs then
// with the choice.
func S82F112SecretLandOrNonland(ctx *Context, question string, then game.VoteThen) error {
	return SecretChoices{
		Question: question,
		Words:    []string{"Land", "Nonland"},
		Asks:     []game.VoteAsk{{Voter: ctx.Controller()}},
		Then:     then,
	}.Apply(ctx)
}

// S82F112ChoseLand reads the secret choice's answer: true for land.
func S82F112ChoseLand(r game.VoteResult) (land, ok bool) {
	b, found := r.AnswerTo(0)
	if !found {
		return false, false
	}
	return b.Option == 0, true
}

// S82F112CerisePicksTheHighest is Cerise's seek: "a card with the highest
// mana value among cards in your library with mana value less than or equal
// to the amount of life you gained this turn".
func S82F112CerisePicksTheHighest(ctx *Context, gained int) error {
	best := -1
	if p := ctx.Game.PlayerByIDForEffect(ctx.Controller()); p != nil && p.Library != nil {
		for _, c := range p.Library.Cards {
			if mv := c.ManaValue(); mv <= gained {
				best = max(best, mv)
			}
		}
	}
	if best < 0 {
		return nil
	}
	return Seek{N: 1, Match: func(c game.Card) bool { return c.ManaValue() == best }}.Apply(ctx)
}

// S82F112LifeGainedThisTurn is how many life points player gained this turn.
func S82F112LifeGainedThisTurn(g *game.Game, player uuid.UUID) int {
	return g.TurnTallyFor(player).LifeGained
}

// S82F112SongOfSeasons is Song of Seasons' resolution: "Seek a Mountain
// card, a Forest card, and a non-Mountain, non-Forest land card. Put one of
// them onto the battlefield and put one of them into your graveyard."
//
// The three seeks happen one after the other and never find the same card
// twice (a Mountain Forest found for the first is not found again); the
// found cards go to the hand together; the controller then chooses which one
// enters, and, of the others, which one goes to the graveyard; a third stays
// in the hand.
func S82F112SongOfSeasons(ctx *Context) error {
	mountain, forest := ctx.TextSubtype("Mountain"), ctx.TextSubtype("Forest")
	player := ctx.Controller()
	var found []uuid.UUID
	taken := func(c game.Card) bool {
		for _, id := range found {
			if id == c.InstanceID {
				return true
			}
		}
		return false
	}
	for _, q := range []func(c game.Card) bool{
		func(c game.Card) bool { return c.IsLand() && c.HasSubtype(mountain) },
		func(c game.Card) bool { return c.IsLand() && c.HasSubtype(forest) },
		func(c game.Card) bool { return c.IsLand() && !c.HasSubtype(mountain) && !c.HasSubtype(forest) },
	} {
		q := q
		found = append(found, SeekPick(ctx, player, func(c game.Card) bool { return !taken(c) && q(c) }, 1)...)
	}
	if len(found) == 0 {
		return nil
	}
	return ctx.Game.TakeFromLibraryToHandKeyedForEffect(player, found, game.KeyedTail{
		Ref: s82F112SongSought, Player: player, Source: ctx.Source(),
	})
}

var s82F112SongSought = game.RegisterTail("s82-gap7-f112/song-of-seasons-sought", func(g *game.Game, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser: o.Tail.Player, FromPlayer: o.Tail.Player, Source: o.Tail.Source,
		Question: "Song of Seasons — put one of them onto the battlefield",
		Cards:    o.IDs, Min: 1, Max: 1, LiveZone: game.ZoneHand,
		ThenKey: s82F112SongPickBattlefield, Carry: o.IDs,
	})
	return nil
})

var s82F112SongPickBattlefield = game.RegisterChooseCardsThen("choose-cards/s82-gap7-f112-song-of-seasons-battlefield", func(g *game.Game, r game.CardsChosen) error {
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
		Ref: s82F112SongEntered, Player: r.Chooser, Source: r.Source, Carry: rest,
	})
})

var s82F112SongEntered = game.RegisterTail("s82-gap7-f112/song-of-seasons-entered", func(g *game.Game, o game.TailOutcome) error {
	var inHand []uuid.UUID
	for _, id := range o.Tail.Carry {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneHand {
			inHand = append(inHand, id)
		}
	}
	if len(inHand) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser: o.Tail.Player, FromPlayer: o.Tail.Player, Source: o.Tail.Source,
		Question: "Song of Seasons — put one of them into your graveyard",
		Cards:    inHand, Min: 1, Max: 1, LiveZone: game.ZoneHand,
		ThenKey: s82F112SongPickGraveyard,
	})
	return nil
})

var s82F112SongPickGraveyard = game.RegisterChooseCardsThen("choose-cards/s82-gap7-f112-song-of-seasons-graveyard", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return g.PutIntoGraveyardForEffect(r.Picked[0])
})
