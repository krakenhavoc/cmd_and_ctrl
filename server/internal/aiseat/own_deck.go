package aiseat

import (
	"slices"
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// own_deck.go is ADR 0247 §1 (#8362): a bot seat is told its own
// decklist, once, the way a player who sleeved the deck knows it.
//
// A policy reads the seat's filtered view and nothing else (ADR 0033 §3),
// and the view shows the library as a count. A human in the seat knows
// more than that: they built the deck, so they know which cards are
// still in the library by taking the ones they can see away from the
// list. OwnDeckReader is the one channel that carries that knowledge to
// a policy, and it carries exactly the list:
//
//   - only the cards the seat OWNS (CR 108.3), never another seat's;
//   - as a multiset sorted by name, so the library's order, and which
//     cards are in the library rather than elsewhere, cannot be read
//     from it;
//   - once, at the seat's first decision, so it says nothing about how
//     the game has moved the cards since.
//
// Tokens are not part of a deck and are left out. The policy works out
// what its library still holds from the list and its own view
// (heuristic/own_library.go); nothing here is re-read during the game.

// DeckCard is one distinct card of a seat's own deck: its name as the
// view shows it, whether it is a land, its mana value, whether it is a
// wipe, and how many copies the deck holds. A strength-suite position
// may carry a seat's list as JSON (suite.Position.OwnDeck, #8457);
// nothing else serialises it.
type DeckCard struct {
	Name      string `json:"name"`
	Land      bool   `json:"land,omitempty"`
	ManaValue int    `json:"mana_value,omitempty"`
	// Wipe is set when the card, or one of its modes, declares a sweep
	// (ADR 0126 §4) that is not of attacking creatures only (#8470): a
	// card the deck's builder knows clears a board. It is read off the
	// card's own catalog row, the text a player knows of their own deck.
	Wipe bool `json:"wipe,omitempty"`
	// TutorsAnyCard is set when the card declares a search for any card
	// into its controller's hand or onto the top of their library
	// (game.Purpose.TutorsAnyCard, #8588): Demonic Tutor. Read off the
	// card's own catalog row, as Wipe is.
	TutorsAnyCard bool `json:"tutors_any_card,omitempty"`
	// Miracle is the card's printed miracle cost (CR 702.94a), "" for a
	// card without one (#9590): Terminus's {W}. A player knows what their
	// own deck's miracles cost, and orders the top of their library to
	// draw one first. Read off the card's own catalog row, as Wipe is. A
	// miracle another card of the deck grants is in MiracleBy.
	Miracle string `json:"miracle,omitempty"`
	// MiracleBy is the miracle cost each card of the seat's own deck that
	// grants miracle to the cards in its controller's hand would give this
	// one, by the granting card's name (#9590): Aminatou, Veil Piercer's
	// "{U}{U}" for Archetype of Imagination. Read off the granting card's
	// catalog row (game.GrantedMiraclePriceForEffect); nil when none does.
	MiracleBy map[string]string `json:"miracle_by,omitempty"`
	// EntersSelfMills is the cards the card's own enters triggers declare
	// they mill from its controller's library (the rows' Purpose.SelfMills,
	// #8375), and RecurringSelfMills those its upkeep and end-step rows
	// mill each time (#10127). Read off the card's own catalog row, as
	// Wipe is (#10201): a card cast from exile shows the seat no rows, and
	// a hideaway card is face down there, but its owner knows what it does.
	EntersSelfMills    int `json:"enters_self_mills,omitempty"`
	RecurringSelfMills int `json:"recurring_self_mills,omitempty"`
	// Creature is set for a creature card one of the deck's own spells
	// could return from its owner's graveyard (#8549), with its printed
	// body: what a player who built a reanimator deck knows its targets
	// are worth. ReturnedBy names those spells, sorted
	// (game.ReanimationsAmongForEffect).
	Creature   bool     `json:"creature,omitempty"`
	Power      int      `json:"power,omitempty"`
	Toughness  int      `json:"toughness,omitempty"`
	Keywords   []string `json:"keywords,omitempty"`
	ReturnedBy []string `json:"returned_by,omitempty"`
	Count      int      `json:"count"`
}

// OwnDeckReader is an optional Policy extension (ADR 0247 §1): a policy
// that implements it is handed its seat's own decklist before its first
// decision. A policy that does not implement it is never told.
type OwnDeckReader interface {
	SetOwnDeck(seat uuid.UUID, deck []DeckCard)
}

// OwnDeckOf is the decklist of the cards seat owns in g: every non-token
// card it owns, in any zone, grouped by name and sorted. It takes the
// game's read lock.
//
// It reads the zones the game holds, not the deck the lobby was given,
// so a seat installed mid-game (a stand-in) is told the same list. A
// card another seat owns is never counted, wherever it is: the
// fairness tests in own_deck_test.go hold that.
func OwnDeckOf(g *game.Game, seat uuid.UUID) []DeckCard {
	if g == nil {
		return nil
	}
	byName := map[string]*DeckCard{}
	var owned []*game.Card
	add := func(z *game.Zone) {
		if z == nil {
			return
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.Owner != seat || c.IsToken() || c.Name == "" {
				continue
			}
			owned = append(owned, c)
			d := byName[c.Name]
			if d == nil {
				d = &DeckCard{Name: c.Name, Land: c.IsLand(), ManaValue: c.ManaValue(), Wipe: deckCardWipes(c), TutorsAnyCard: game.CardPurposeOfPtr(c).TutorsAnyCard > 0, Miracle: printedMiracle(c)}
				d.EntersSelfMills, d.RecurringSelfMills = deckCardSelfMills(c)
				byName[c.Name] = d
			}
			d.Count++
		}
	}
	g.ReadSnapshot(func() {
		for _, p := range g.Seats {
			if p == nil || p.ID != seat {
				continue
			}
			add(p.Library)
			add(p.Hand)
			add(p.Graveyard)
			add(p.Command)
		}
		add(g.Battlefield)
		add(g.Stack)
		add(g.Exile)
		add(g.PhasedOut)
		grantedMiracles(g, seat, owned, byName)
		returned := g.ReanimationsAmongForEffect(seat, owned)
		for _, c := range owned {
			d := byName[c.Name]
			if by := returned[c.Name]; len(by) > 0 && !d.Creature {
				d.Creature, d.ReturnedBy = true, by
				d.Power, d.Toughness = c.Power, c.Toughness
				d.Keywords = slices.Clone(c.Keywords)
			}
		}
	})
	out := make([]DeckCard, 0, len(byName))
	for _, d := range byName {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// deckCardWipes reports whether c declares a board sweep (#8470): its
// purpose's Sweep, or any mode's, of anything but attacking creatures
// (Aetherize is a combat answer, as wipe_reserve.go reads it).
// deckCardSelfMills is the cards c's own triggered rows declare they mill
// from its controller's library: as it enters (a row that fires on its own
// entry beside another event too), and at each of its controller's upkeeps
// and end steps. It reads the rows heuristic's entersSelfMills and
// recurringSelfMills read off the view (#10201).
func deckCardSelfMills(c *game.Card) (enters, recurring int) {
	for _, r := range game.AbilityRowsOfPtr(c) {
		if r.Kind != game.AbilityRowTriggered || r.Purpose.SelfMills <= 0 {
			continue
		}
		switch {
		case r.Enters || r.OwnEntry:
			enters += r.Purpose.SelfMills
		case r.Purpose.Fires == game.FiresYourUpkeep || r.Purpose.Fires == game.FiresYourEndStep:
			recurring += r.Purpose.SelfMills
		}
	}
	return enters, recurring
}

func deckCardWipes(c *game.Card) bool {
	wipe := func(s game.Sweep) bool {
		return !s.IsZero() && s.Matches != game.SweepAttackingCreatures
	}
	if wipe(game.CardPurposeOfPtr(c).Sweep) {
		return true
	}
	if spec := game.ModeSpecFor(game.CatalogKey(*c)); spec != nil {
		for i := range spec.Options {
			if wipe(spec.Options[i].Purpose.Sweep) {
				return true
			}
		}
	}
	return false
}

// grantedMiracles fills each card's MiracleBy from the cards of the same
// deck that grant miracle (#9590). Caller holds the game's read lock.
func grantedMiracles(g *game.Game, seat uuid.UUID, owned []*game.Card, byName map[string]*DeckCard) {
	var granters []*game.Card
	seen := map[string]bool{}
	for _, c := range owned {
		if seen[c.Name] {
			continue
		}
		seen[c.Name] = true
		if game.CardGrantsMiracle(c) {
			granters = append(granters, c)
		}
	}
	for _, src := range granters {
		done := map[string]bool{}
		for _, c := range owned {
			if done[c.Name] || c == src {
				continue
			}
			done[c.Name] = true
			if cost := g.GrantedMiraclePriceForEffect(src, seat, *c); cost != "" {
				d := byName[c.Name]
				if d.MiracleBy == nil {
					d.MiracleBy = map[string]string{}
				}
				d.MiracleBy[src.Name] = cost
			}
		}
	}
}

// printedMiracle is c's printed miracle cost, or "" (#9590).
func printedMiracle(c *game.Card) string {
	for _, ac := range game.AlternativeCostsFor(game.CatalogKeyOf(c)) {
		if ac.Key == game.AltCostKeyMiracle {
			return ac.ManaCost
		}
	}
	return ""
}

// giveOwnDeck hands the policy its seat's decklist at the first
// decision, when the game has dealt its cards. It runs on the runner's
// goroutine only.
func (r *Runner) giveOwnDeck() {
	if r.deckGiven {
		return
	}
	r.deckGiven = true
	reader, ok := Capability[OwnDeckReader](r.policy)
	if !ok || r.room == nil {
		return
	}
	deck := OwnDeckOf(r.room.Game, r.seat)
	reader.SetOwnDeck(r.seat, deck)
	if o, ok := r.cfg.Observer.(OwnDeckObserver); ok {
		o.ObserveOwnDeck(r.room.ID(), r.seat, deck)
	}
}

// OwnDeckObserver is an optional DecisionObserver extension (#9968): an
// observer that implements it is handed the decklist the runner told its
// policy, once per game and seat, just before that seat's first
// decision. The decision log writes it as one own_deck record, so a
// position harvested from the log can be asked with the list the seat
// was told (suite.Position.OwnDeck).
//
// It is called only when the policy is an OwnDeckReader: a seat that
// was told no list has none recorded. Optional, and asserted rather
// than added to DecisionObserver, for SpendObserver's reason: widening
// that interface would break every observer that implements it.
type OwnDeckObserver interface {
	ObserveOwnDeck(game, seat uuid.UUID, deck []DeckCard)
}
