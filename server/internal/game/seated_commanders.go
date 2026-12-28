package game

import (
	"slices"

	"github.com/google/uuid"
)

// seated_commanders.go is #9751: which commanders a player's deck was
// seated with, kept for the whole game as plain data.
//
// The lobby's seat line says what each seat plays (ADR 0212 phase B2). It
// used to be read back after a restart from the commander cards in the
// game's zones, and those do not always hold one: a phased-out permanent is
// held apart from them (Game.PhasedOut), a card merged under another is part
// of that permanent (CR 730.2), and a player who left took every card along
// (CR 800.4a).
// The zones also give the cards in the order they are walked, not the
// deck's. So the names and printings are written down as the game begins,
// and nothing that happens in it changes them: a later effect that makes or
// unmakes a commander does not change the deck a seat brought.
//
// They are written only where every player knows each commander as the game
// begins (CR 903.6, CR 400.2). A table that keeps commanders secret has
// none here, and CommandersOf reads that table's cards instead.
//
// No rule reads this.

// SeatedCommander is one commander of a deck as it was seated.
type SeatedCommander struct {
	Name       string `json:"name"`
	ScryfallID string `json:"scryfallId,omitempty"`
}

// recordSeatedCommanders writes p.SeatedCommanders from the command zone,
// in the deck's order. A signature spell is not a commander (#8972). A
// restart and the next game of a match keep the first game's.
func (p *Player) recordSeatedCommanders() {
	if p.SeatedCommanders != nil || p.Command == nil {
		return
	}
	for i := range p.Command.Cards {
		if c := &p.Command.Cards[i]; c.CommanderForEffect() {
			p.SeatedCommanders = append(p.SeatedCommanders, SeatedCommander{Name: c.Name, ScryfallID: c.ScryfallID})
		}
	}
}

// seatedCommanderCards is p.SeatedCommanders as cards: the name, the
// printing and the designation, and nothing else of the card.
func (p *Player) seatedCommanderCards() []Card {
	out := make([]Card, 0, len(p.SeatedCommanders))
	for _, s := range p.SeatedCommanders {
		c := NewCommander(s.Name, p.ID)
		c.ScryfallID = s.ScryfallID
		out = append(out, c)
	}
	return out
}

// CommandersOf returns player's commanders, for the lobby's seat line (ADR
// 0212 phase B2), which reads them again from a game restored after a
// restart. While the game is in the lobby they are the command-zone cards
// the deck installed, in the deck's order, which is also the order
// LobbyDecks gives. Once it is under way they are the ones the deck was
// seated with (SeatedCommanders), also for a player who has left.
//
// A game with none written down (a restore point from before #9751, a
// table that keeps commanders secret) is read from its cards: every zone is
// walked for one marked as the player's commander, since the designation
// stays with the card through every zone change (CR 903.3), and a
// phased-out one counts when every player still in the game knows it. A
// token is never a commander, even one copying a commander: the designation
// is an attribute of the card, not a characteristic (CR 903.3), so a copy
// does not acquire it (CR 707.2). A player who has left has no cards there,
// so that game names none for them.
//
// Nil for a player who is not seated, or who has none.
func (g *Game) CommandersOf(playerID uuid.UUID) []Card {
	g.mu.RLock()
	defer g.mu.RUnlock()
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil
	}
	if g.State != StateLobby && len(p.SeatedCommanders) > 0 {
		return p.seatedCommanderCards()
	}
	var out []Card
	take := func(z *Zone, wanted func(*Card) bool) {
		if z == nil {
			return
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.IsCommander && c.CommanderPlayer() == p.ID && !c.IsToken() && (wanted == nil || wanted(c)) {
				out = append(out, cloneCard(*c))
			}
		}
	}
	if g.State == StateLobby {
		take(p.Command, nil)
		return out
	}
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		take(z, nil)
		return false
	})
	take(g.PhasedOut, g.commanderRevealedLocked)
	return out
}

func cloneSeatedCommanders(in []SeatedCommander) []SeatedCommander { return slices.Clone(in) }
