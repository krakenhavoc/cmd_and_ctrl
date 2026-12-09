package game

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// covered_reveal.go — "Reveal a card in your hand, covering the artist
// credit. Target opponent guesses the artist." (Squirrel Farm, S82 gap11
// k015, #6479, owner answer Q32 (a)).
//
// The owner's answer: the revealed card is shown as a text-only card, with
// no image and no artist, and the opponent picks an artist from the S8-35
// artist typeahead. Two pieces carry it:
//
//   - RevealCoveredForEffect reveals the card to the table (CR 701.20a) as
//     one EventRevealCards with no RevealSeq. The game log names the card
//     for every seat, as it names any revealed card, but no reveal frame
//     is projected (it is grouped by RevealSeq) and no seat is made a
//     knower of the card, so no seat's view shows its image, where the
//     credit is printed.
//   - An artist prompt whose WordPrompt.Covered names the card carries it
//     as PendingChoice.WordCovered; the wire projects CoveredCardLocked, a
//     text-only card, on the prompt for every viewer.

// CoveredCard is a card shown with its artist credit covered: its name,
// mana cost, type line, rules text and printed power and toughness, and
// nothing that names its printing (no image, no artist, no set).
type CoveredCard struct {
	Name       string
	ManaCost   string
	TypeLine   string
	OracleText string
	// PT is "2/3" for a creature card whose printed stats are numbers, ""
	// otherwise.
	PT string
}

// CoveredCardLocked returns the text-only card the prompt `c` reveals, and
// false when it reveals none or the card is no longer in a hand (a reveal
// is a look at a card where it is; one that has left shows nothing).
//
// Caller must hold either lock.
func (g *Game) CoveredCardLocked(c *PendingChoice) (CoveredCard, bool) {
	if c == nil || c.WordCovered == uuid.Nil {
		return CoveredCard{}, false
	}
	zone := g.findCardZoneLocked(c.WordCovered)
	if zone == nil || zone.Kind != ZoneHand {
		return CoveredCard{}, false
	}
	for i := range zone.Cards {
		card := &zone.Cards[i]
		if card.InstanceID != c.WordCovered {
			continue
		}
		out := CoveredCard{
			Name:       card.Name,
			ManaCost:   card.ManaCost,
			TypeLine:   card.TypeLine,
			OracleText: RulesTextOf(card),
		}
		if strings.Contains(card.TypeLine, "Creature") && !card.VariableToughness {
			out.PT = fmt.Sprintf("%d/%d", card.Power, card.Toughness)
		}
		return out, true
	}
	return CoveredCard{}, false
}

// RevealCoveredForEffect reveals the card `id` in a hand to the table with
// its artist credit covered: one EventRevealCards (no RevealSeq, so no
// image frame), the log naming the card, and no seat made a knower of its
// image. It reports whether the card was in a hand to reveal.
//
// Caller must hold g.mu.
func (g *Game) RevealCoveredForEffect(player, source, id uuid.UUID, reason string) bool {
	zone := g.findCardZoneLocked(id)
	if zone == nil || zone.Kind != ZoneHand {
		return false
	}
	g.EmitEvent(Event{
		Kind:    EventRevealCards,
		Actor:   player,
		Source:  source,
		CardID:  id,
		Label:   reason,
		OldZone: zone.Kind,
	})
	return true
}
