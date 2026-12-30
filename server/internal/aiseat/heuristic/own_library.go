package heuristic

import (
	"math"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_library.go is Config.DrawsReadOwnLibrary (ADR 0247 §2, #8362): the
// bot's expected draws come from its own decklist, not from a base rate.
//
// Before it, every guess about what the bot's library holds was a
// constant written for an average precon: a drawn card is a land at
// drawnLandShare (0.36, draw_for_land.go, revealed_lands.go), a milled one
// at millLandShare (0.40, dredge.go, landfall.go), and a free cast off
// the top hits at cheapSpellShare and uncappedSpellShare (unused_rows.go).
// A 30-land deck and a 42-land deck were read the same, and so were the
// first draw of a game and the fortieth, after twenty lands had been
// played.
//
// The runner hands the policy its decklist once (aiseat.OwnDeckReader,
// ADR 0247 §1). Each decision the library is that list less the bot's own
// cards it can see outside the library (hand, graveyard, command zone,
// battlefield, stack, exile, phased out), which is what a player who
// built the deck knows. Cards that left the library unseen (an
// opponent's face-down exile, a name the view spells differently) are
// spread over what is left: the model is scaled to the library's count,
// so it never holds more cards than the view says the library has.
//
// Nothing here reads another seat. An opponent's draws stay with the
// public-information estimates (ADR 0247 §3; ADR 0246's counterChance).
//
// On in DefaultConfig. Off (BaselineConfig, and the arena's
// `heuristic-without:DrawsReadOwnLibrary`) every consumer keeps its
// constant. The measurement is
// docs/bot-measurements/8362-draws-read-the-own-library.md.

// ownLibrary is the expected make-up of the bot's library: its size on
// the view and the expected number of lands and of nonland cards at each
// mana value in it.
type ownLibrary struct {
	lib   int
	lands float64
	// wipes is the expected cards in it that clear a board
	// (aiseat.DeckCard.Wipe, #8470).
	wipes float64
	// names is the decklist's wipes and tutors for any card by name, for
	// the bot's own hand to be read against (#8588). It is built once per
	// list told, so two models of one list share it.
	names *ownDeckNames
	// spellsAt[i] is the expected nonland cards of mana value i, the
	// last one counting that value and above.
	spellsAt [ownLibraryMaxMV + 1]float64
	// known is the library cards the bot knows, by their depth (0 is the
	// top), and pool the make-up of the rest (known_library.go, #8625).
	// Both are nil when it knows none, or with the switch off; the
	// fields above count known cards and pool together.
	known map[int]knownCard
	pool  *ownLibrary
	// creatures is the creature cards in it one of the deck's own spells
	// could return, known or not, each with the copies left (#8549).
	creatures []aiseat.DeckCard
}

// ownLibraryMaxMV is the last mana value ownLibrary.spellsAt keeps apart.
const ownLibraryMaxMV = 10

// SetOwnDeck is aiseat.OwnDeckReader: the runner hands the policy its
// seat's decklist before the first decision (ADR 0247 §1).
func (p *Policy) SetOwnDeck(seat uuid.UUID, deck []aiseat.DeckCard) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ownDeckSeat = seat.String()
	p.ownDeck = append([]aiseat.DeckCard(nil), deck...)
	p.ownNames = namesOfDeck(deck)
}

// ownDeckNames is the names of a decklist's wipes and of its tutors for
// any card (aiseat.DeckCard.Wipe and TutorsAnyCard, #8588).
type ownDeckNames struct {
	wipes, anyTutors map[string]bool
	// miracles is each card's printed miracle cost by name
	// (aiseat.DeckCard.Miracle, #9590), and miracleBy the costs the
	// deck's own granters give it, by granter (DeckCard.MiracleBy).
	miracles  map[string]string
	miracleBy map[string]map[string]string
	// selfMills is each card's enters and recurring self-mills by name
	// (aiseat.DeckCard.EntersSelfMills, RecurringSelfMills, #10201), for
	// a card the view shows without its rows.
	selfMills map[string][2]int
}

func namesOfDeck(deck []aiseat.DeckCard) *ownDeckNames {
	n := &ownDeckNames{wipes: map[string]bool{}, anyTutors: map[string]bool{}, miracles: map[string]string{}, miracleBy: map[string]map[string]string{}, selfMills: map[string][2]int{}}
	for _, d := range deck {
		if d.EntersSelfMills > 0 || d.RecurringSelfMills > 0 {
			n.selfMills[d.Name] = [2]int{d.EntersSelfMills, d.RecurringSelfMills}
		}
		if d.Miracle != "" {
			n.miracles[d.Name] = d.Miracle
		}
		if len(d.MiracleBy) > 0 {
			n.miracleBy[d.Name] = d.MiracleBy
		}
		if d.Wipe {
			n.wipes[d.Name] = true
		}
		if d.TutorsAnyCard {
			n.anyTutors[d.Name] = true
		}
	}
	return n
}

// ownLibraryFor builds the decision's ownLibrary, or nil when the switch
// is off, the policy was not told this seat's deck, or the view shows no
// library to read.
func (p *Policy) ownLibraryFor(st *state) *ownLibrary {
	if !p.cfg.DrawsReadOwnLibrary || len(p.ownDeck) == 0 || p.ownDeckSeat != st.me ||
		st.seat == nil || st.seat.Library.Kind != "library" || st.seat.Library.Count <= 0 {
		return nil
	}
	seen := map[string]int{}
	count := func(z *protocol.ZoneView) {
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.IsToken || c.Name == "" || c.Owner != st.me {
				continue
			}
			seen[c.Name]++
		}
	}
	count(&st.seat.Hand)
	count(&st.seat.Graveyard)
	count(&st.seat.Command)
	if st.view != nil {
		count(&st.view.Battlefield)
		count(&st.view.Stack)
		count(&st.view.Exile)
		count(&st.view.PhasedOut)
	}
	known, knownNames := p.knownLibraryCards(st)
	var lands, wipes, total float64
	var spells [ownLibraryMaxMV + 1]float64
	var creatures []aiseat.DeckCard
	for _, d := range p.ownDeck {
		if n := d.Count - seen[d.Name]; d.Creature && n > 0 {
			d := d
			d.Count = n
			creatures = append(creatures, d)
		}
		left := d.Count - seen[d.Name] - knownNames[d.Name]
		if left <= 0 {
			continue
		}
		total += float64(left)
		if d.Wipe {
			wipes += float64(left)
		}
		if d.Land {
			lands += float64(left)
			continue
		}
		spells[min(max(d.ManaValue, 0), ownLibraryMaxMV)] += float64(left)
	}
	if total <= 0 && len(known) == 0 {
		return nil
	}
	lib := st.seat.Library.Count - len(known)
	scale := 0.0
	if total > 0 {
		scale = float64(lib) / total
	}
	m := &ownLibrary{lib: lib, lands: lands * scale, wipes: wipes * scale, names: p.ownNames, creatures: creatures}
	for i := range spells {
		m.spellsAt[i] = spells[i] * scale
	}
	if len(known) > 0 {
		return m.withKnown(known)
	}
	return m
}

// wipeCount is the wipes the library is expected to hold, rounded.
func (m *ownLibrary) wipeCount() int {
	if m == nil {
		return 0
	}
	return min(max(int(math.Round(m.wipes)), 0), m.lib)
}

// landShare is the chance that one card of the library is a land.
func (m *ownLibrary) landShare() float64 {
	if m == nil || m.lib <= 0 {
		return 0
	}
	return min(m.lands/float64(m.lib), 1)
}

// spellShare is the chance that one card of the library is a nonland
// card of mana value maxMV or less, or of any mana value when maxMV < 0.
func (m *ownLibrary) spellShare(maxMV int) float64 {
	if m == nil || m.lib <= 0 {
		return 0
	}
	if maxMV < 0 {
		maxMV = ownLibraryMaxMV
	}
	var n float64
	for i := 0; i <= min(maxMV, ownLibraryMaxMV); i++ {
		n += m.spellsAt[i]
	}
	return min(n/float64(m.lib), 1)
}

// landCount is the lands the library is expected to hold, rounded.
func (m *ownLibrary) landCount() int {
	if m == nil {
		return 0
	}
	return min(max(int(math.Round(m.lands)), 0), m.lib)
}

// libraryLandShare is the library's land share under the switch, and
// millLandShare without it.
func (st *state) libraryLandShare() float64 {
	if st.ownLib == nil {
		return millLandShare
	}
	return st.ownLib.landShare()
}

// spellShareOr is the library's share of nonland cards of mana value
// maxMV or less (any, for maxMV < 0) under the switch, and `base`
// without it.
func (st *state) spellShareOr(maxMV int, base float64) float64 {
	if st.ownLib == nil {
		return base
	}
	return st.ownLib.spellShare(maxMV)
}

// drawFindsLand is the chance that n cards drawn hold at least one land:
// hypergeometric on the library under the switch, and independent draws
// at drawnLandShare without it.
func (st *state) drawFindsLand(n int) float64 {
	if n <= 0 {
		return 0
	}
	if st.ownLib == nil {
		return 1 - math.Pow(1-drawnLandShare, float64(n))
	}
	if st.ownLib.known != nil {
		return st.ownLib.nextHoldsLand(n)
	}
	return hypergeomAny(st.ownLib.lib, st.ownLib.landCount(), n)
}

// hypergeomAny is the chance that n cards taken from lib, `hits` of them
// hits, hold at least one hit.
func hypergeomAny(lib, hits, n int) float64 {
	if lib <= 0 || hits <= 0 || n <= 0 {
		return 0
	}
	n = min(n, lib)
	miss := 1.0
	for i := 0; i < n; i++ {
		miss *= float64(lib-hits-i) / float64(lib-i)
		if miss <= 0 {
			return 1
		}
	}
	return 1 - miss
}
