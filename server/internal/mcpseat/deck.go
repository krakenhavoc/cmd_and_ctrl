package mcpseat

import (
	"context"
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// deck.go is the `deck` tool: the seat's own list, and what of it the seat
// has not seen yet. A person knows the deck they sat down with; an agent
// that took a pre-built one by id was told its name and nothing else. It
// says nothing a player may not work out: the list is the seat's own, and
// the unseen part is the list less the cards in view, never an order.

// rememberDeck keeps an installed deck's list for `deck` and `card`, on
// the saved session so a restarted binary has it too.
func (s *Seat) rememberDeck(ans *deckAnswer) {
	s.mu.Lock()
	if s.sess == nil {
		s.mu.Unlock()
		return
	}
	// A copy: readers hold the session pointer without the lock.
	next := *s.sess
	next.DeckName, next.Deck = ans.DeckName, ans.Cards
	s.sess = &next
	s.mu.Unlock()
	if err := s.store.save(&next); err != nil {
		s.log.Warn("could not save the deck list; a restart will not know it", "err", err)
	}
}

// deckGroups are the headings, each card under the first that its type
// line holds.
var deckGroups = []string{"Creature", "Planeswalker", "Battle", "Instant", "Sorcery", "Artifact", "Enchantment", "Land"}

// Deck lists the seat's own deck by type, with what is still unseen.
func (s *Seat) Deck(_ context.Context, _ DeckToolInput) (Result, error) {
	s.mu.Lock()
	sess, view := s.sess, s.view
	s.mu.Unlock()
	if sess == nil {
		return errorResult("not seated: call join first"), nil
	}
	if len(sess.Deck) == 0 {
		return errorResult("this seat does not know its deck list: no deck has been set through set_deck or join, or the server is too old to send the list"), nil
	}
	seen, unmatched := seenCopies(view, sess)
	started := view != nil && view.State != "lobby"

	groups := map[string][]string{}
	left := map[string]int{}
	var commanders []string
	for i, d := range sess.Deck {
		if d.Commander {
			commanders = append(commanders, strings.TrimSpace(d.Name+" "+d.ManaCost))
			continue
		}
		n := max(d.Count-seen[i], 0)
		if started && n == 0 {
			continue
		}
		text := d.Name
		if d.ManaCost != "" {
			text += " " + d.ManaCost
		}
		if n > 1 {
			text += fmt.Sprintf(" x%d", n)
		}
		g := deckGroup(d.TypeLine)
		groups[g] = append(groups[g], text)
		left[g] += n
	}
	lines := []string{"your deck: " + untrusted(sess.DeckName, 80)}
	if len(commanders) > 0 {
		lines = append(lines, "commander: "+strings.Join(commanders, ", "))
	}
	if started {
		lines = append(lines, "NOT SEEN YET (your list less every card of yours in view; these are in your library, or hidden face down or in exile). The order is unknown.")
		if unmatched > 0 {
			lines = append(lines, fmt.Sprintf("%d of your cards in view did not match the list by name (a copy, or another face), so a card below may already be out.", unmatched))
		}
	}
	for _, g := range append(append([]string(nil), deckGroups...), "Other") {
		if len(groups[g]) > 0 {
			lines = append(lines, fmt.Sprintf("%s (%d): %s", g, left[g], strings.Join(groups[g], ", ")))
		}
	}
	lines = append(lines, "card(refs: [names]) has the text of any of them.")
	return Result{Text: hardCut(strings.Join(lines, "\n"), budgetDeck)}, nil
}

func deckGroup(typeLine string) string {
	front, _, _ := strings.Cut(typeLine, " // ")
	for _, g := range deckGroups {
		if strings.Contains(front, g) {
			return g
		}
	}
	return "Other"
}

// deckNameIs matches a deck list name to a card's name: the whole name, or
// one face of a card the list writes "Front // Back".
func deckNameIs(deck, name string) bool {
	if strings.EqualFold(deck, name) {
		return true
	}
	for _, face := range strings.Split(deck, " // ") {
		if strings.EqualFold(face, name) {
			return true
		}
	}
	return false
}

// seenCopies counts, per deck entry, the seat's own cards it can see
// anywhere, and how many it sees that match no entry. A card shown by a
// choice (a search's options) is still in the library, so it is not seen.
func seenCopies(v *protocol.GameView, sess *savedSession) (seen map[int]int, unmatched int) {
	seen = map[int]int{}
	if v == nil {
		return seen, 0
	}
	me := sess.PlayerID.String()
	done := map[string]bool{}
	eachCard(v, func(c *protocol.CardView, zone string) bool {
		if c.Owner != me || c.IsToken || c.IsCompanion || c.Name == "" || zone == "library" || zone == "a choice" || done[c.InstanceID] {
			return true
		}
		done[c.InstanceID] = true
		for i := range sess.Deck {
			d := &sess.Deck[i]
			if (c.ScryfallID != "" && c.ScryfallID == d.ScryfallID) || deckNameIs(d.Name, c.Name) {
				seen[i]++
				return true
			}
		}
		unmatched++
		return true
	})
	return seen, unmatched
}
