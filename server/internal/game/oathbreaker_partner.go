package game

import (
	"github.com/google/uuid"
)

// oathbreaker_partner.go is partner Oathbreakers (#8561, ADR 0249 §8).
// The Oathbreaker rules let two planeswalkers with partner lead one deck,
// each with its own signature spell, each spell inside its own
// Oathbreaker's colour identity, and each castable only while its own
// Oathbreaker is on the battlefield (oathbreakermtg.org/rules, read from
// a search extract on 2026-12-26; the cloud cannot reach the page, so
// ADR 0249 marks it *(verify)*).
//
// The engine records which Oathbreaker each signature spell belongs to
// in Player.SignatureSpellOathbreakers, spell instance ID to Oathbreaker
// instance ID. It is written once, as the game begins
// (stampSignatureSpellsLocked), only for a player with two Oathbreakers:
// a player with one has nothing to choose between, and the cast gate's
// "any Oathbreaker of yours" reading is the same rule for them. A blink
// re-keys it with the commander tallies (rekeyCommanderTalliesLocked).

// signatureSpellNoOwnOathbreaker is the cast gate's reason when a partner
// deck's signature spell is cast without its own Oathbreaker on the
// battlefield. Player-facing.
const signatureSpellNoOwnOathbreaker = "You can cast this signature spell only while its own Oathbreaker is on the battlefield under your control"

// PairSignatureSpells pairs each signature spell with an Oathbreaker by
// colour identity: pairs[i] is the index into oathbreakers of spells[i]'s
// Oathbreaker, and every spell's identity sits inside its Oathbreaker's
// (CR 903.4 by analogy). Each Oathbreaker gets exactly one spell, so the
// two lists must be the same length, one or two long. When more than one
// pairing fits, the listed order wins: the first spell listed goes with
// the first Oathbreaker listed. ok is false when no pairing fits.
//
// The deck check and the engine both call it, so a deck that validates
// is seated with the pairing the check accepted.
func PairSignatureSpells(oathbreakers, spells [][]string) (pairs []int, ok bool) {
	n := len(oathbreakers)
	if n == 0 || n > 2 || len(spells) != n {
		return nil, false
	}
	fits := func(spell, walker []string) bool {
		allowed := make(map[string]bool, len(walker))
		for _, c := range walker {
			allowed[c] = true
		}
		for _, c := range spell {
			if !allowed[c] {
				return false
			}
		}
		return true
	}
	if n == 1 {
		return []int{0}, fits(spells[0], oathbreakers[0])
	}
	if fits(spells[0], oathbreakers[0]) && fits(spells[1], oathbreakers[1]) {
		return []int{0, 1}, true
	}
	if fits(spells[0], oathbreakers[1]) && fits(spells[1], oathbreakers[0]) {
		return []int{1, 0}, true
	}
	return nil, false
}

// pairSignatureSpellsLocked writes p's spell-to-Oathbreaker pairing when
// p has two Oathbreakers and two signature spells in the command zone,
// and clears it otherwise. A sandbox table that skipped the deck check
// and fits no pairing by identity is paired in listed order, so every
// spell still has an Oathbreaker.
//
// Caller must hold g.mu (write).
func (g *Game) pairSignatureSpellsLocked(p *Player) {
	p.SignatureSpellOathbreakers = nil
	if p.Command == nil || !g.isOathbreakerTableLocked() {
		return
	}
	var walkers, spells []*Card
	for i := range p.Command.Cards {
		c := &p.Command.Cards[i]
		switch {
		case c.SignatureSpell():
			spells = append(spells, c)
		case c.IsCommander && !c.IsToken():
			walkers = append(walkers, c)
		}
	}
	if len(walkers) != 2 || len(spells) != 2 {
		return
	}
	ids := func(cs []*Card) [][]string {
		out := make([][]string, len(cs))
		for i, c := range cs {
			out[i] = c.ColorIdentity
		}
		return out
	}
	pairs, ok := PairSignatureSpells(ids(walkers), ids(spells))
	if !ok {
		pairs = []int{0, 1}
	}
	p.SignatureSpellOathbreakers = make(map[uuid.UUID]uuid.UUID, 2)
	for i, s := range spells {
		p.SignatureSpellOathbreakers[s.InstanceID] = walkers[pairs[i]].InstanceID
	}
}

// signatureSpellOathbreakerLocked is the Oathbreaker that spell belongs
// to, or uuid.Nil when its owner has one Oathbreaker (any of theirs
// will do).
//
// Caller must hold g.mu.
func (g *Game) signatureSpellOathbreakerLocked(spell *Card) uuid.UUID {
	p := g.playerByIDLocked(spell.CommanderPlayer())
	if p == nil {
		return uuid.Nil
	}
	return p.SignatureSpellOathbreakers[spell.InstanceID]
}

// rekeySignatureSpellPairsLocked moves a pairing from oldID to newID, on
// either side, when a card becomes a new object (CR 400.7) and keeps its
// commander designation (CR 903.3): a blinked Oathbreaker still unlocks
// its spell.
//
// Caller must hold g.mu (write).
func (g *Game) rekeySignatureSpellPairsLocked(oldID, newID uuid.UUID) {
	for _, p := range g.Seats {
		if len(p.SignatureSpellOathbreakers) == 0 {
			continue
		}
		if ob, ok := p.SignatureSpellOathbreakers[oldID]; ok {
			delete(p.SignatureSpellOathbreakers, oldID)
			p.SignatureSpellOathbreakers[newID] = ob
		}
		for spell, ob := range p.SignatureSpellOathbreakers {
			if ob == oldID {
				p.SignatureSpellOathbreakers[spell] = newID
			}
		}
	}
}
