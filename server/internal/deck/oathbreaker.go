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
// A deck may have two Oathbreakers when they are a partner pair
// (commanderPairViolation's rules), each with its own signature spell
// inside its own colour identity (#8561; oathbreakermtg.org/rules, read
// from a search extract on 2026-12-26, ADR 0249 §8 *(verify)*). Which
// spell is whose is game.PairSignatureSpells: by identity, then by the
// order the list gives them. The engine seats them the same way.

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
	// CodeSignatureSpellPairing flags a partner pair's signature spells
	// that can't each sit inside its own Oathbreaker's identity (#8561).
	CodeSignatureSpellPairing = "signature_spell_pairing"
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

	// The Oathbreaker: one planeswalker card, or two with partner
	// (#8561).
	switch len(walkers) {
	case 0:
		vs = append(vs, Violation{
			Code:    CodeMissingCommander,
			Message: "deck has no Oathbreaker; list a planeswalker under Oathbreaker:",
		})
	case 1:
	case 2:
		if v := oathbreakerPairViolation(walkers[0], walkers[1]); v != nil {
			vs = append(vs, *v)
		}
	default:
		vs = append(vs, Violation{
			Code:    CodeTooManyCommanders,
			Message: fmt.Sprintf("deck has %d Oathbreakers; a deck has one, or two with partner", len(walkers)),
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

	// The signature spells: one instant or sorcery card per Oathbreaker.
	want := max(1, min(len(walkers), 2))
	switch {
	case len(spells) < want:
		msg := "deck has no signature spell; list one instant or sorcery under Signature Spell:"
		if want == 2 {
			msg = fmt.Sprintf("deck has %d signature spells for 2 Oathbreakers; each partner Oathbreaker has its own, so list two instants or sorceries under Signature Spell:", len(spells))
		}
		vs = append(vs, Violation{Code: CodeMissingSignatureSpell, Message: msg})
	case len(spells) > want:
		names := make([]string, len(spells))
		for i, s := range spells {
			names[i] = s.Name
		}
		msg := fmt.Sprintf("deck has %d signature spells (%s); an Oathbreaker has one", len(spells), strings.Join(names, ", "))
		if want == 2 {
			msg = fmt.Sprintf("deck has %d signature spells (%s); each of the 2 Oathbreakers has one", len(spells), strings.Join(names, ", "))
		}
		vs = append(vs, Violation{Code: CodeTooManySignatureSpells, Message: msg})
	}

	// Each signature spell sits inside its own Oathbreaker's colour
	// identity (CR 903.4 by analogy), and every card in the deck inside
	// the Oathbreakers' combined identity (CR 903.5c's rule, by analogy).
	if n := len(walkers); n >= 1 && n <= 2 {
		allowed := map[string]struct{}{}
		for _, w := range walkers {
			for _, col := range commanderColorIdentity(w) {
				allowed[col] = struct{}{}
			}
		}
		allowedList := commanderIdentityList(allowed)
		vs = append(vs, signatureSpellIdentityViolations(walkers, spells)...)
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

	// A sideboard is carried outside the game, as at a Commander table,
	// but nothing at an Oathbreaker table can reach it: rule 906.13,
	// abilities that refer to cards owned outside the game don't function.
	if n := len(list.Sideboard); n > MaxSideboard {
		vs = append(vs, Violation{
			Code:    CodeSideboardTooLarge,
			Message: fmt.Sprintf("deck has %d sideboard cards, over the limit of %d; the sideboard is ignored until it has %d or fewer", n, MaxSideboard, MaxSideboard),
		})
	} else if n > 0 {
		vs = append(vs, Violation{
			Code: CodeSideboardUnsupported,
			Message: fmt.Sprintf("deck has %d sideboard cards; Oathbreaker doesn't use a sideboard, and cards that reach outside the game "+
				"don't work in Oathbreaker, so they are never used", n),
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

// oathbreakerPairViolation checks two Oathbreakers as a partner pair
// (#8561): the commander pair rules, partner and Partner with, in
// Oathbreaker's words.
func oathbreakerPairViolation(a, b cards.Card) *Violation {
	v := commanderPairViolation(a, b)
	if v == nil {
		return nil
	}
	if v.Code == CodeTooManyCommanders {
		v.Message = fmt.Sprintf("deck has 2 Oathbreakers, %q and %q; two are allowed only when they are partners", a.Name, b.Name)
	}
	return v
}

// signatureSpellIdentityViolations flags each signature spell outside
// its own Oathbreaker's colour identity. With one Oathbreaker that is
// its identity. With a partner pair the spells are paired by
// game.PairSignatureSpells, and a pair no pairing fits gets one
// violation naming both spells.
func signatureSpellIdentityViolations(walkers, spells []cards.Card) []Violation {
	if len(walkers) == 1 {
		allowed := map[string]struct{}{}
		for _, col := range commanderColorIdentity(walkers[0]) {
			allowed[col] = struct{}{}
		}
		allowedList := commanderIdentityList(allowed)
		var vs []Violation
		for _, s := range spells {
			if len(offIdentity(s, allowed)) > 0 {
				vs = append(vs, Violation{
					Code:    CodeColorIdentity,
					Card:    s.Name,
					Message: fmt.Sprintf("signature spell %q has color identity %v but your Oathbreaker allows %v", s.Name, s.ColorIdentity, allowedList),
				})
			}
		}
		return vs
	}
	if len(walkers) != 2 || len(spells) != 2 {
		return nil
	}
	ids := func(cs []cards.Card, commander bool) [][]string {
		out := make([][]string, len(cs))
		for i, c := range cs {
			if commander {
				out[i] = commanderColorIdentity(c)
			} else {
				out[i] = c.ColorIdentity
			}
		}
		return out
	}
	if _, ok := game.PairSignatureSpells(ids(walkers, true), ids(spells, false)); ok {
		return nil
	}
	return []Violation{{
		Code: CodeSignatureSpellPairing,
		Card: spells[0].Name,
		Message: fmt.Sprintf("signature spells %q and %q can't each sit inside its own Oathbreaker's color identity (%s %v, %s %v); each partner Oathbreaker's spell must be inside that Oathbreaker's colors",
			spells[0].Name, spells[1].Name, walkers[0].Name, commanderColorIdentity(walkers[0]), walkers[1].Name, commanderColorIdentity(walkers[1])),
	}}
}
