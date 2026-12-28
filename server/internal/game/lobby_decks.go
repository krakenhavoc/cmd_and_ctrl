package game

import "github.com/google/uuid"

// LobbyDecks returns, for every seat of a game still in the lobby, a deep
// copy of the deck it would start with: the command-zone cards first, then
// the library in the order they were installed. It is what the lobby keeps
// as a table starts so that a rematch (#3285) can seat the same decks in a
// new game. Each card keeps its printed data and gets a fresh InstanceID,
// so the copy shares nothing with the game it came from, and the new game
// does not reuse the old game's card identities.
//
// At a table of a format that plays matches (ADR 0222 §3) the copy also
// holds the deck's companion and sideboard, stamped as they were
// seated, after the library: the registered list a rematch starts from
// is the whole seventy-five, not the sixty a match's last game happened
// to be played with. A Commander table's copy is what it always was.
//
// Nil once the game has left the lobby: a started game's zones hold the
// shuffled, dealt and played cards, not the deck.
func (g *Game) LobbyDecks() map[uuid.UUID][]Card {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.State != StateLobby {
		return nil
	}
	out := make(map[uuid.UUID][]Card, len(g.Seats))
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		zones := []*Zone{p.Command, p.Library}
		if g.Settings.FormatSpec().Matches {
			zones = append(zones, p.Companion, p.Sideboard)
		}
		deck := make([]Card, 0, len(p.Command.Cards))
		for _, zone := range zones {
			if zone == nil {
				continue
			}
			for _, c := range zone.Cards {
				cp := cloneCard(c)
				cp.InstanceID = uuid.New()
				deck = append(deck, cp)
			}
		}
		out[p.ID] = deck
	}
	return out
}
