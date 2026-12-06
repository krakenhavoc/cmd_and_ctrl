package game

import (
	"github.com/google/uuid"
)

// starting_deck.go is S82 seam S7-06 (#6479): a card's provenance (did it
// begin the game in its owner's starting deck?), "cards you own named X"
// in every zone, and the one start-of-game rule a card asks before the
// opening hand is drawn ("you may start the game with this in your
// opening hand", Rift).
//
//	103.2a If any players are using sideboards (see rule 100.4) or cards
//	       being represented by substitute cards (see rule 713), those
//	       cards are set aside. After this happens, each player's deck is
//	       considered their starting deck.
//	702.139b If a companion ability refers to your starting deck, it refers
//	       to your deck after you've set aside any sideboard cards. In a
//	       Commander game, this is also before you've set aside your
//	       commander.
//	727.2  All Magic cards involved in the game that was restarted when it
//	       ended, ... are involved in the new game, even if those cards were
//	       not originally involved in the restarted game.
//
// # Provenance
//
// A card is from its owner's starting deck unless it is marked otherwise,
// so the mark is the exception (Card.NotFromStartingDeck): a card set
// aside outside the game as the deal begins (the sideboard, the companion,
// an Attraction deck, all stamped by stampStartingDecksLocked), a card a
// conjure made (mintConjuredLocked) and a card minted from the card
// database into the outside-the-game pool (mintFromCollectionLocked). The
// commander is from the starting deck (CR 702.139b). The mark travels
// with the card through every zone, and a restart clears it (CR 727.2: the
// new game's deck is every card in it).
//
// A game that began before this file existed stamped nothing. Its player
// has StartingDeckSet false, and for its cards the older marks are read
// instead: Card.Conjured, IsSideboard and IsCompanion, which the snapshot
// has always carried.
//
// Not a card at all: a token (CR 111.1), a copy of a card (CR 707.12) and
// a prepare copy (CR 722.3c) were in no deck.

// StartInOpeningHand is a card's "Before drawing your hand, you may start
// the game with this in your opening hand. If you do, draw one fewer
// card." (Rift). Catalog data (CardDef.StartInOpeningHand).

// openingHandStartChosen is the owner's answer to that question: option 0
// starts the game with the card (Carry[0]) in the opening hand. Dropped
// unanswered (its owner left), nothing moves. An on-disk key.
var openingHandStartChosen OptionPickThen

func init() {
	openingHandStartChosen = RegisterOptionPickThen("starting-deck/start-in-opening-hand", openingHandStartAnswered)
}

func openingHandStartAnswered(g *Game, r OptionPicked) error {
	if r.Option != nil && r.Index == 0 && len(r.Carry) > 0 {
		if p := g.playerByIDLocked(r.Chooser); p != nil && p.Library != nil && p.Library.Contains(r.Carry[0]) {
			p.OpeningHandStarts = append(p.OpeningHandStarts, r.Carry[0])
		}
	}
	g.dealIfAgendasChosenLocked()
	return nil
}

// stampStartingDecksLocked sets each player's starting deck as the deal
// begins (CR 103.2a), once a game: the cards set aside outside the game
// are marked as not from it, and each card that may start the game in the
// opening hand asks its owner. Reports whether a question is waiting, so
// the deal waits for it as it waits for a hidden agenda's name.
//
// Caller must hold g.mu (write).
func (g *Game) stampStartingDecksLocked() bool {
	waiting := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.StartingDeckSet {
			continue
		}
		p.StartingDeckSet = true
		p.OpeningHandStarts = nil
		// S7-22: a legendary partner's other commander is promoted to
		// legendary (commander_variants.go).
		g.promoteCommanderPartnersLocked(p)
		for _, z := range []*Zone{p.Sideboard, p.Companion, p.AttractionDeck} {
			if z == nil {
				continue
			}
			for i := range z.Cards {
				z.Cards[i].NotFromStartingDeck = true
			}
		}
		if p.Library == nil {
			continue
		}
		for _, c := range p.Library.Cards {
			if d := catalogDef(CatalogKey(c)); d == nil || !d.StartInOpeningHand {
				continue
			}
			g.QueueOptionPickForEffect(OptionPickPrompt{
				Chooser:  p.ID,
				Source:   c.InstanceID,
				Question: c.Name + ": before drawing your hand, you may start the game with it in your opening hand. If you do, draw one fewer card.",
				Options: []ChoiceOption{
					{Label: "Start the game with " + c.Name + " in your opening hand"},
					{Label: "Leave it in your library"},
				},
				ThenKey: openingHandStartChosen,
				Carry:   []uuid.UUID{c.InstanceID},
			})
			waiting = true
		}
	}
	return waiting
}

// openingHandStartsLocked puts the cards p chose to start the game with
// into its hand, after the library is shuffled and before the draw, and
// reports how many: the opening hand is that many cards fewer. A card no
// longer in the library is skipped.
//
// Caller must hold g.mu (write).
func (g *Game) openingHandStartsLocked(p *Player) int {
	n := 0
	for _, id := range p.OpeningHandStarts {
		c, err := p.Library.Remove(id)
		if err != nil {
			continue
		}
		p.Hand.PushTop(c)
		n++
	}
	p.OpeningHandStarts = nil
	return n
}

// FromStartingDeckOf reports whether c began the game in `player`'s
// starting deck (CR 103.2a): "a spell that isn't from your starting deck"
// is its negation. A card another player owns is not from yours.
//
// Caller must hold g.mu.
func (g *Game) FromStartingDeckOf(c Card, player uuid.UUID) bool {
	if c.Owner != player || c.CardCopy || c.PrepareCopy || c.IsToken() {
		return false
	}
	if c.NotFromStartingDeck {
		return false
	}
	if p := g.playerByIDLocked(player); p != nil && !p.StartingDeckSet {
		// A game begun before the stamp: the marks it did keep.
		return !c.Conjured && !c.IsSideboard && !c.IsCompanion
	}
	return true
}

// OwnedCardsNamedForEffect is every card `owner` owns named `name` in the
// game: on the battlefield and the stack, in exile, and in every player's
// library, hand, graveyard and command zone ("cards you own named X",
// "all cards you own named X perpetually ..."). Cards outside the game
// are not in it (CR 400.11), nor is a phased-out permanent (CR 702.26b),
// a token or a copy of a card, which are not cards. A permanent's name is
// its current one (CR 201.2); elsewhere the card's printed name, either
// half of a split card (CR 709.4a).
//
// Caller must hold g.mu.
func (g *Game) OwnedCardsNamedForEffect(owner uuid.UUID, name string) []uuid.UUID {
	var out []uuid.UUID
	g.eachIndexedZoneLocked(func(slot cardSlot, _ int, z *Zone) bool {
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.Owner != owner || c.CardCopy || c.PrepareCopy || IsTokenPtr(c) {
				continue
			}
			if slot == slotBattlefield {
				got := c.Effective().Name
				if got == "" {
					got = c.Name
				}
				if got != name {
					continue
				}
			} else if !HasName(*c, name) {
				continue
			}
			out = append(out, c.InstanceID)
		}
		return false
	})
	return out
}

// SpellsNotFromStartingDeckCastForEffect is how many spells `player` has
// cast this game that were not from their starting deck (Echogoyfs'
// actualize count, S82 GAP7 batch f191). Caller must hold g.mu.
func (g *Game) SpellsNotFromStartingDeckCastForEffect(player uuid.UUID) int {
	if p := g.playerByIDLocked(player); p != nil {
		return p.NonDeckSpellsCast
	}
	return 0
}
