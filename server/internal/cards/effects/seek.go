package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seek.go — Seek (S7-03, #6479), the MTG Arena keyword action the Alchemy
// and Historic Horizons cards print: "seek a nonland card", "seek two
// instant and/or sorcery cards with mana value 3", "seek X creature cards
// … put those cards onto the battlefield".
//
// Seek is a digital-only action and the Comprehensive Rules have no rule
// for it (the pinned edition never says "seek"). Arena's reminder text and
// its rulings are the definition: to seek a card with a quality, a player
// puts a card with that quality from their library into their hand, chosen
// at random. If their library holds none, nothing happens. Seeking N cards
// seeks them one after the other, so they are N different cards, and fewer
// when fewer match. Nothing is searched, revealed or shuffled: a "whenever
// a player searches their library" payoff does not see a seek, and the
// card stays hidden in the hand as a drawn card would.
//
// The seam is the smallest one the engine allows, and it adds nothing to
// internal/game:
//
//   - the random pick is ChooseAtRandomForEffect over the matching cards
//     of the library, the keyed and persisted pick stream (ADR 0054), so an
//     undo or a restore replays the same card and no private RNG exists;
//   - the move is the ordinary zone door for the destination: a hand is
//     TakeFromLibraryToHandKeyedForEffect (library_to_hand.go, the named
//     "put it into your hand" that is neither a search nor a bounce), the
//     battlefield is PutCardsFromLibraryOntoBattlefieldKeyedForEffect (no
//     search event, no shuffle, every entry replacement). Each emits its
//     own zone-move events, and a card's question on the way (a
//     commander's CR 903.9 choice, an entering permanent's) pauses the
//     resolution, which a Do, ResolveSteps or ModeSteps walk waits on;
//   - the quality is a predicate on the card where it sits in the library,
//     part of the card's effect value as SearchLibrary's Predicate is, so
//     nothing new is stored on Game and the closure census does not move.
//
// "Seek … and exile that card" / "then exile them" (Kardum, Patron of
// Flames; Signature Spells) pick with SeekPick and send the cards to exile
// through the linked exile doors themselves.

// Seek is "seek N <quality> cards", with the cards put into Player's hand,
// or onto the battlefield under Player's control when Dest is
// game.ZoneBattlefield ("put those cards onto the battlefield").
type Seek struct {
	// Player seeks from their own library. Zero is the effect's
	// controller.
	Player uuid.UUID
	// N is how many cards are sought. Zero or less seeks nothing.
	N int
	// Match is the quality the card prints ("a nonland card"), read on
	// the card in the library. Nil is "a card".
	Match func(c game.Card) bool
	// Dest is where the sought cards go: the zero value and
	// game.ZoneHand are the hand, game.ZoneBattlefield the battlefield.
	Dest game.ZoneKind
	// Tapped puts the cards onto the battlefield tapped ("seek a land
	// card and put it onto the battlefield tapped"); it means nothing for
	// a seek into the hand.
	Tapped bool
}

// Apply picks the cards at random and moves them.
func (s Seek) Apply(ctx *Context) error {
	player := s.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	ids := SeekPick(ctx, player, s.Match, s.N)
	if len(ids) == 0 {
		return nil
	}
	if s.Dest == game.ZoneBattlefield {
		return ctx.Game.PutCardsFromLibraryOntoBattlefieldKeyedForEffect(ids, game.LibraryEntryOptions{Controller: player, Tapped: s.Tapped}, game.KeyedTail{})
	}
	return ctx.Game.TakeFromLibraryToHandKeyedForEffect(player, ids, game.KeyedTail{})
}

// SeekPick chooses the cards a seek finds: up to n distinct cards of
// player's library that match, at random, from the effect's keyed pick
// stream. It moves nothing; the caller puts them where the card says.
// Nil when nothing matches.
//
// It is the seek itself, so it also records it: when it finds a card it
// emits game.EventSeek (seek_event.go, S8-30) for "whenever you seek one or
// more cards" (Vexyr, Ich-Tekik's Heir). A random pick from a library that
// is not a seek (a heist, "a random card from your library") is
// RandomLibraryCards, which emits nothing.
func SeekPick(ctx *Context, player uuid.UUID, match func(c game.Card) bool, n int) []uuid.UUID {
	ids := RandomLibraryCards(ctx, player, match, n)
	NoteSeekCards(ctx, player, ids)
	return ids
}

// NoteSeek records that player sought n cards (game.EventSeek). A seek that
// picks its cards itself rather than through SeekPick (from among the top
// cards, one quality per card) calls it once with what it found; n of zero
// or less is no seek and records nothing.
func NoteSeek(ctx *Context, player uuid.UUID, n int) {
	if n > 0 {
		ctx.Game.EmitEvent(game.Event{Kind: game.EventSeek, Actor: player, Source: ctx.Source(), Amount: n})
	}
}

// NoteSeekCards is NoteSeek naming the cards found (S9-14): the event's
// CardIDs are the sought cards, for "conjure a duplicate of each of those
// cards" (Lurker in the Deep). The seek event is engine-internal and never
// on the wire, so the hidden cards stay hidden.
func NoteSeekCards(ctx *Context, player uuid.UUID, ids []uuid.UUID) {
	if len(ids) > 0 {
		ctx.Game.EmitEvent(game.Event{Kind: game.EventSeek, Actor: player, Source: ctx.Source(), Amount: len(ids),
			CardIDs: append([]uuid.UUID(nil), ids...)})
	}
}

// SeekCandidates lists the cards of player's library that a seek with
// this quality could find, in library order.
func SeekCandidates(g *game.Game, player uuid.UUID, match func(c game.Card) bool) []uuid.UUID {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Library == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Library.Cards {
		if match == nil || match(c) {
			ids = append(ids, c.InstanceID)
		}
	}
	return ids
}

// SeekNonland is the quality "a nonland card".
func SeekNonland(c game.Card) bool { return !c.IsLand() }

// YouSought is the trigger condition "whenever you seek one or more cards":
// a game.EventSeek whose seeker is the source's controller.
func YouSought(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventSeek && source != nil && ev.Actor == source.Controller
}
