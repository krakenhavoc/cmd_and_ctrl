package deck

import (
	"fmt"
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// oathbreaker.go is the Oathbreaker deck check (#8522, epic #8520).
//
// Oathbreaker is not in the Comprehensive Rules. Its deck rules are the
// Oathbreaker rules committee's (oathbreakermtg.org), as the issue
// states them: the deck is 60 cards, the Oathbreaker and its signature
// spell included; the Oathbreaker is a planeswalker card; the signature
// spell is an instant or sorcery card inside the Oathbreaker's colour
// identity; one copy of each card but basic lands; and every card
// inside the Oathbreaker's colour identity. The shared commander rules
// are reused: colour identity is CR 903.4's, the rule that every card
// sits inside the commander's identity is CR 903.5c's, and the singleton
// rule is CR 903.5b's, exceptions and all (deckCopyLimit). The banned list is
// Scryfall's "oathbreaker" legality, the way every other format's pool
// is read (game.FormatOathbreaker's DeckRules.Legality).
//
// How a list names the two command-zone cards: both are commander rows
// (a "Commander:" or "Signature Spell:" heading, Moxfield's commanders or
// signatureSpells board, an Archidekt "Commander" or "Signature Spell"
// category, or the unheaded last block of a text export). Of those rows
// the instant or sorcery card is the signature spell and the other is
// the Oathbreaker (oathbreakerParts). ToGameCards seats the spell with
// IsSignatureSpell beside IsCommander.
//
// This first cut takes one Oathbreaker. A pair of partner planeswalkers,
// each with its own signature spell, is refused with a message saying
// so: the strict direction.

// The Oathbreaker codes. Each is fatal.
const (
	// CodeMissingSignatureSpell flags an Oathbreaker deck with no
	// instant or sorcery among its command-zone rows.
	CodeMissingSignatureSpell = "missing_signature_spell"
	// CodeTooManySignatureSpells flags more than one signature spell
	// for one Oathbreaker.
	CodeTooManySignatureSpells = "too_many_signature_spells"
	// CodeNotAnOathbreakerDeck flags a list built for another format: no
	// planeswalker and no signature spell among its command-zone rows.
	// It is the only violation reported, in place of the card-by-card
	// ones, which would only bury it.
	CodeNotAnOathbreakerDeck = "not_an_oathbreaker_deck"
)

// notAnOathbreakerDeckMessage is the one message a list built for another
// format gets at an Oathbreaker table. Player-facing.
const notAnOathbreakerDeckMessage = "This isn't an Oathbreaker deck: its command zone has no planeswalker and no signature spell. " +
	"An Oathbreaker deck is exactly 60 cards, led by a planeswalker under Oathbreaker: and one instant or sorcery under Signature Spell:. " +
	"Paste an Oathbreaker list, or make a table of this deck's format instead."

// looksLikeAnotherFormat reports whether a list is not an attempt at an
// Oathbreaker deck at all: none of its command-zone rows is a
// planeswalker or a signature spell. A Commander deck (a creature
// commander) and a Standard deck (no commander) both are.
func looksLikeAnotherFormat(walkers, spells []cards.Card) bool {
	if len(spells) > 0 {
		return false
	}
	for _, w := range walkers {
		if isPlaneswalkerCard(w) {
			return false
		}
	}
	return true
}

// isSignatureSpellCard reports whether a command-zone row is a signature
// spell rather than a commander: an instant or sorcery card, which no
// commander can be (canLeadADeck).
func isSignatureSpellCard(c cards.Card) bool {
	return isInstantOrSorcery(c) && !canLeadADeck(c)
}

// oathbreakerParts splits a list's command-zone rows into its
// Oathbreakers and its signature spells.
func oathbreakerParts(list *List) (walkers, spells []cards.Card) {
	for _, c := range list.Commanders {
		if isSignatureSpellCard(c) {
			spells = append(spells, c)
			continue
		}
		walkers = append(walkers, c)
	}
	return walkers, spells
}

// isPlaneswalkerCard reports whether c's front face is a planeswalker
// card. Only the front face counts outside the game (canLeadADeck says
// why).
func isPlaneswalkerCard(c cards.Card) bool {
	types, _ := splitTypeLine(frontTypeLine(c))
	return strings.Contains(types, "Planeswalker")
}

// oathbreakerPoolViolation is a card's Oathbreaker card-pool check: like
// commanderPoolViolation, against the "oathbreaker" legality.
func oathbreakerPoolViolation(c cards.Card, spec game.FormatSpec, casual bool) *Violation {
	if casual {
		return nil
	}
	key := spec.Deck.Legality
	legal, ok := c.Legalities[key]
	if ok && legal == "legal" {
		return nil
	}
	why := "is not legal in Oathbreaker"
	if legal == "banned" {
		why = "is banned in Oathbreaker"
	}
	return &Violation{
		Code:    CodeNotLegalInFormat,
		Card:    c.Name,
		Message: fmt.Sprintf("%q %s (status: %q)%s", c.Name, why, legal, casualHint),
	}
}

// validateOathbreaker checks list against the Oathbreaker deck rules.
func validateOathbreaker(list *List, spec game.FormatSpec, casual bool) error {
	var vs []Violation
	walkers, spells := oathbreakerParts(list)
	if looksLikeAnotherFormat(walkers, spells) {
		return &ValidationError{Violations: []Violation{{
			Code:    CodeNotAnOathbreakerDeck,
			Message: notAnOathbreakerDeckMessage,
		}}}
	}

	// The Oathbreaker: one planeswalker card.
	switch len(walkers) {
	case 0:
		vs = append(vs, Violation{
			Code:    CodeMissingCommander,
			Message: "deck has no Oathbreaker; list a planeswalker under Commander:",
		})
	case 1:
	default:
		vs = append(vs, Violation{
			Code:    CodeTooManyCommanders,
			Message: fmt.Sprintf("deck has %d Oathbreakers; C2 takes one Oathbreaker for now", len(walkers)),
		})
	}
	for _, w := range walkers {
		if !isPlaneswalkerCard(w) {
			vs = append(vs, Violation{
				Code:    CodeNotLegalCommander,
				Card:    w.Name,
				Message: fmt.Sprintf("%q cannot be your Oathbreaker: an Oathbreaker is a planeswalker card", w.Name),
			})
		}
	}

	// The signature spell: one instant or sorcery card.
	switch len(spells) {
	case 0:
		vs = append(vs, Violation{
			Code:    CodeMissingSignatureSpell,
			Message: "deck has no signature spell; list one instant or sorcery under Signature Spell:",
		})
	case 1:
	default:
		names := make([]string, len(spells))
		for i, s := range spells {
			names[i] = s.Name
		}
		vs = append(vs, Violation{
			Code:    CodeTooManySignatureSpells,
			Message: fmt.Sprintf("deck has %d signature spells (%s); an Oathbreaker has one", len(spells), strings.Join(names, ", ")),
		})
	}

	// The Oathbreaker's colour identity (CR 903.4) bounds the signature
	// spell and every card in the deck (CR 903.5c's rule, by analogy).
	allowed := map[string]struct{}{}
	if len(walkers) == 1 {
		for _, col := range commanderColorIdentity(walkers[0]) {
			allowed[col] = struct{}{}
		}
		allowedList := commanderIdentityList(allowed)
		for _, s := range spells {
			if len(offIdentity(s, allowed)) > 0 {
				vs = append(vs, Violation{
					Code:    CodeColorIdentity,
					Card:    s.Name,
					Message: fmt.Sprintf("signature spell %q has color identity %v but your Oathbreaker allows %v", s.Name, s.ColorIdentity, allowedList),
				})
			}
		}
		vs = append(vs, oathbreakerIdentityViolations(list.Mainboard, allowed, allowedList)...)
	}

	// The deck's size: exactly 60, the two command-zone cards counted.
	if total := len(list.Commanders) + len(list.Mainboard); total != spec.Deck.MinCards {
		vs = append(vs, Violation{
			Code: CodeWrongCardCount,
			Message: fmt.Sprintf("deck has %d cards; an Oathbreaker deck has exactly %d, counting the Oathbreaker and the signature spell",
				total, spec.Deck.MinCards),
		})
	}

	// Singleton (CR 903.5b's rule, with a card's own exception).
	seen := map[string]int{}
	limits := map[string]copyLimit{}
	for _, c := range allCards(list) {
		if isBasicLand(c) {
			continue
		}
		seen[c.Name]++
		limits[c.Name] = deckCopyLimit(c)
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		n, lim := seen[name], limits[name]
		if lim.any || n <= lim.max {
			continue
		}
		msg := fmt.Sprintf("%q appears %d times; Oathbreaker is singleton", name, n)
		if lim.max > 1 {
			msg = fmt.Sprintf("%q appears %d times; a deck can have up to %d cards named %s", name, n, lim.max, name)
		}
		vs = append(vs, Violation{Code: CodeSingleton, Card: name, Message: msg})
	}

	// The card pool: Scryfall's "oathbreaker" legality, banned list and all.
	for _, c := range allCards(list) {
		if v := oathbreakerPoolViolation(c, spec, casual); v != nil {
			vs = append(vs, *v)
		}
	}

	// A sideboard is carried outside the game, as at a Commander table.
	if n := len(list.Sideboard); n > MaxSideboard {
		vs = append(vs, Violation{
			Code:    CodeSideboardTooLarge,
			Message: fmt.Sprintf("deck has %d sideboard cards, over the limit of %d; the sideboard is ignored until it has %d or fewer", n, MaxSideboard, MaxSideboard),
		})
	} else if n > 0 {
		vs = append(vs, Violation{
			Code: CodeSideboardUnsupported,
			Message: fmt.Sprintf("deck has %d sideboard cards; Oathbreaker doesn't use a sideboard, so they stay outside the game and "+
				"only a card that brings one in from outside the game can use them", n),
		})
	}

	vs = append(vs, unsupportedLayoutViolations(list)...)
	vs = append(vs, meldBackFaceViolations(list)...)
	vs = append(vs, companionViolations(list, spec, casual)...)
	vs = append(vs, deckChoiceViolations(list)...)

	if len(vs) == 0 {
		return nil
	}
	return &ValidationError{Violations: vs}
}

// oathbreakerIdentityViolations flags each main-deck card outside the
// Oathbreaker's colour identity. No Rulebreaker widening: those deck
// rules are printed for a commander, and an Oathbreaker is not one.
func oathbreakerIdentityViolations(main []cards.Card, allowed map[string]struct{}, allowedList []string) []Violation {
	var vs []Violation
	reported := map[string]bool{}
	for _, c := range main {
		if reported[c.Name] || len(offIdentity(c, allowed)) == 0 {
			continue
		}
		reported[c.Name] = true
		vs = append(vs, Violation{
			Code:    CodeColorIdentity,
			Card:    c.Name,
			Message: fmt.Sprintf("%q has color identity %v but your Oathbreaker allows %v", c.Name, c.ColorIdentity, allowedList),
		})
	}
	return vs
}
