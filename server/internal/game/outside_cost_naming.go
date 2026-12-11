package game

import (
	"strings"

	"github.com/google/uuid"
)

// outside_cost_naming.go — naming the cards an outside-the-game additional
// cost will exile, for a player whose pool is the card database (S82 GAP12,
// #6479; ADR 0198).
//
// Greatest Show in the Multiverse's "exile five instant and/or sorcery
// cards you own with the same artist and different names from outside the
// game" is paid on cast_spell's exile_ids from the caster's container
// (outside_exile_cost.go). A seated sideboard (ADR 0191) already holds its
// cards. A deck with none owns every card in the database, which mints a
// card into the container only when one is named, and naming one has
// always been a prompt (the collection pick). So, as Wish's right names its
// card with the outside_play action (ADR 0198's 2026-10-16 amendment), the
// cost names its cards with outside_cost_name, before the cast:
//
//  1. the player picks the artist (the artist vocabulary, Q17 (a));
//  2. a collection pick of up to N cards follows, filtered by the spell's
//     own clause (the catalog's ExileCost.Match, read by catalog key) and
//     by having a printing credited to that artist, with different names
//     ("distinct_names" on the wire);
//  3. each card named is minted into the container AS THAT PRINTING
//     (OutsideArtistPrintingSource), so its artist credit is the one the
//     cost reads.
//
// Naming spends nothing and changes no game state a rule reads: the cards
// are outside the game, where CR 400.11c leaves them unaffected until the
// cast's cost brings them into exile. Nothing is stored about the player
// (ADR 0149): the minted cards are ordinary game state.
//
// All of it is data: the pick's filter is a registered key with the spell's
// catalog key and the artist as its word, and the step between the two
// prompts is a registered tail. No route from Game to a func is added.

// OutsideArtistPrintingSource is the optional half of an
// OutsideCollectionSource that knows each card's printings: the card named
// `name` as its printing credited to `artist`. deck.Collection implements
// it; a source without it (a test collection) offers a card only when its
// own printing credits the artist.
type OutsideArtistPrintingSource interface {
	PrintingByArtist(name, artist string) (Card, bool)
}

// outsideCostNamingCap bounds the outside-the-game container a player may
// grow by naming: a naming action is refused once it holds this many cards,
// so a stuck client cannot mint without end.
const outsideCostNamingCap = 60

// outsideCostArgSep joins the spell's catalog key and the artist in the
// pick's word (PendingChoice.PickMatchArg, never on the wire).
const outsideCostArgSep = "|"

// artistPrintingOf is `template` as its printing by `artist`, or false
// when the card has none.
func artistPrintingOf(template Card, artist string) (Card, bool) {
	if src, ok := OutsideCollection.(OutsideArtistPrintingSource); ok {
		return src.PrintingByArtist(template.Name, artist)
	}
	if ArtBy(&template, artist) {
		return template, true
	}
	return Card{}, false
}

// splitOutsideCostArg parses outsideCostArtistPick's word.
func splitOutsideCostArg(arg string) (key, artist string) {
	key, artist, _ = strings.Cut(arg, outsideCostArgSep)
	return key, artist
}

// outsideCostClause is the outside-the-game exile clause the catalog
// declares for the card under `key`, or nil.
func outsideCostClause(key string) *ExileCost {
	ac := AdditionalCostFor(key)
	if ac == nil || !ac.ExileCards.FromOutside() {
		return nil
	}
	return ac.ExileCards
}

// outsideCostArtistPick is the collection pick of step 2: a card the
// spell's clause accepts that has a printing by the artist, different
// names. The answer is the effect (the minted cards stay outside the game),
// so the continuation does nothing. An on-disk key: never renamed, never
// reused.
var outsideCostArtistPick = registerArtistPrintingPick("engine/outside-cost-artist-pick",
	func(c Card, arg string) bool {
		key, artist := splitOutsideCostArg(arg)
		ec := outsideCostClause(key)
		if ec == nil || !ec.Matches(c) {
			return false
		}
		_, ok := artistPrintingOf(c, artist)
		return ok
	})

// registerArtistPrintingPick registers a keyed pick "with different names"
// whose database answer is minted as each card's printing by the artist
// its word names.
func registerArtistPrintingPick(key string, match OutsideMatchFunc) OutsidePick {
	pick := RegisterOutsidePickDistinctNames(key, match, nil, func(*Game, CardsChosen) error { return nil })
	effectRegistryMu.Lock()
	defer effectRegistryMu.Unlock()
	e := outsidePicks[key]
	e.artistPrinting = true
	outsidePicks[key] = e
	return pick
}

// collectionPrintingLocked is the card a collection pick mints for the
// template `c`: c itself, or, for a pick by artist, c's printing by the
// artist its word names (false when it has none).
func collectionPrintingLocked(choice *PendingChoice, c Card) (Card, bool) {
	if choice == nil || choice.PickThen == "" {
		return c, true
	}
	effectRegistryMu.RLock()
	byArtist := outsidePicks[choice.PickThen].artistPrinting
	effectRegistryMu.RUnlock()
	if !byArtist {
		return c, true
	}
	_, artist := splitOutsideCostArg(choice.PickMatchArg)
	return artistPrintingOf(c, artist)
}

// outsideCostArtistChosen is step 1's answer: the artist (Tail.Word) for
// the spell (Tail.Source) of the player (Tail.Player). It opens step 2, or
// does nothing when the spell has left its owner's hand, the pool has
// closed, or no card fits. An on-disk key: never renamed, never reused.
var outsideCostArtistChosen = RegisterTail("engine/outside-cost-artist-chosen", func(g *Game, o TailOutcome) error {
	player, spell, artist := o.Tail.Player, o.Tail.Source, strings.TrimSpace(o.Tail.Word)
	p := g.playerByIDLocked(player)
	if artist == "" || p == nil || p.Hand == nil {
		return nil
	}
	card := findZoneCard(p.Hand, spell)
	if card == nil {
		return nil
	}
	key := CatalogKey(*card)
	ec := outsideCostClause(key)
	if ec == nil {
		return nil
	}
	g.QueueOutsidePickForEffect(OutsidePickPrompt{
		Player:   player,
		Source:   spell,
		Question: card.Name + " — name cards by " + artist + " for its cost: " + ec.Label,
		Min:      0,
		Max:      ec.N,
		Keyed:    outsideCostArtistPick,
		MatchArg: key + outsideCostArgSep + artist,
	})
	return nil
})

// CanNameOutsideCostCardsLocked reports whether `player` may name cards
// from the card database for the outside-the-game additional cost of the
// card `cardID` in their hand: their pool is the database (no seated
// sideboard), it is open (ADR 0167 §5), a database is installed, the
// card's catalog cost is an outside clause with the "same artist and
// different names" rule, no naming prompt of theirs is open, and their
// container is under outsideCostNamingCap.
//
// Caller must hold g.mu (read or write).
func (g *Game) CanNameOutsideCostCardsLocked(player, cardID uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	if p == nil || p.HasSideboard || p.Hand == nil || OutsideCollection == nil || !g.outsidePoolOpenLocked(player) {
		return false
	}
	card := findZoneCard(p.Hand, cardID)
	if card == nil {
		return false
	}
	ec := outsideCostClause(CatalogKey(*card))
	if ec == nil || !ec.SameArtist || !ec.DistinctNames {
		return false
	}
	if p.Sideboard != nil && p.Sideboard.Size() >= outsideCostNamingCap {
		return false
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == player && c.Source == cardID &&
			(c.Kind == PendingChoiceWord || c.Kind == PendingChoiceOutsideCollection) {
			return false
		}
	}
	return true
}

// NameOutsideCostCards is the outside_cost_name action: `player` starts
// naming the cards the outside-the-game additional cost of `cardID` (a card
// in their hand) will exile. It opens the artist prompt; the collection
// pick follows the answer, and the cards named are minted into the
// player's container, from where cast_spell's exile_ids pays with them.
// ErrNoPlayPermission when CanNameOutsideCostCardsLocked says no.
//
// Caller must NOT hold g.mu.
func (g *Game) NameOutsideCostCards(player, cardID uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	if !g.CanNameOutsideCostCardsLocked(player, cardID) {
		return ErrNoPlayPermission
	}
	card := findZoneCard(g.playerByIDLocked(player).Hand, cardID)
	ec := outsideCostClause(CatalogKey(*card))
	if g.QueueWordPromptForEffect(WordPrompt{
		Chooser:    player,
		Source:     cardID,
		Reason:     card.Name + " — choose the artist of the cards its cost exiles: " + ec.Label,
		Vocabulary: WordVocabularyArtist,
		Then:       KeyedTail{Ref: outsideCostArtistChosen, Player: player, Source: cardID},
	}) == uuid.Nil {
		return ErrNoPlayPermission
	}
	g.noteActionTakenLocked(player)
	return nil
}
