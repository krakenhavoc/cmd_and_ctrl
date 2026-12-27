// Package deckcoverage answers ADR 0095's question about a whole
// decklist: how much of it will the engine automate? It is the one
// place a card's coverage bucket is decided; the public checker
// (POST /deck-coverage), the Discord commands and the filed deck
// request all render the Report built here.
//
// It is its own package rather than a function in internal/deck
// because it reads the catalogue's completeness verdicts through
// internal/catalog, which imports internal/cards/effects — and the
// effects package's own tests import internal/deck, so deck cannot
// import them back.
//
// Every value here is derived from public data (the Scryfall dump and
// this repository). A Report carries card names, oracle IDs, buckets
// and caveat sentences, and never art or oracle text: the line ADR
// 0092 drew for the public roadmap.
package deckcoverage

import (
	"errors"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/catalog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bucket is what the engine does with one card (ADR 0095 §1).
type Bucket string

const (
	// Manual: printed rules the engine will not run. Exactly
	// game.Unimplemented — the bit the stack overlay's `manual` chip,
	// the upload summary and the bot's improvisation already share.
	Manual Bucket = "manual"
	// Unreviewed: catalogued, but nobody has audited it against its
	// printed text (effects.CompletenessUnreviewed).
	Unreviewed Bucket = "unreviewed"
	// Caveats: catalogued, with declared simplifications.
	Caveats Bucket = "caveats"
	// Automated: catalogued and CompletenessFull.
	Automated Bucket = "automated"
	// NoEffect: nothing to automate — a vanilla creature, a card whose
	// text is keywords the engine enforces, a basic land
	// (!game.NeedsCatalogEffect).
	NoEffect Bucket = "no_effect"
)

// Buckets is every bucket, in report order: the most actionable first.
// Cards in a Report are sorted by this order, then by name.
var Buckets = []Bucket{Manual, Unreviewed, Caveats, Automated, NoEffect}

// Card is one distinct card in the deck.
type Card struct {
	Name     string `json:"name"`
	OracleID string `json:"oracle_id"`
	// Count is the copies in the list, summed across the command zone
	// and the main deck.
	Count  int    `json:"count"`
	Bucket Bucket `json:"bucket"`
	// Caveats is the card's player-facing caveat sentences, exactly as
	// the catalogue page shows them. Non-empty in the Caveats bucket,
	// and for an OutOfScope card, whose one sentence says what it can't
	// do.
	Caveats []string `json:"caveats,omitempty"`
	// OutOfScope marks a card C2 has decided not to play (#8353,
	// game.OutOfScope). It is Manual, and a deck request never asks for
	// it.
	OutOfScope bool `json:"out_of_scope,omitempty"`
}

// Report is one deck's coverage (ADR 0095 §1's CoverageReport).
type Report struct {
	DeckName string `json:"deck_name"`
	// Source is "moxfield", "archidekt" or "text".
	Source string `json:"source"`
	// SourceURL is the deck's canonical link; empty for pasted text.
	SourceURL string `json:"source_url,omitempty"`
	// DeckKey is "moxfield:<id>" or "archidekt:<id>" for a link, and
	// "list:<hash>" (ListKey) for a pasted list — whatever the caller
	// put on the Deck; Build does not derive it.
	DeckKey    string   `json:"deck_key,omitempty"`
	Commanders []string `json:"commanders"`
	// Counts is by distinct card, and always carries all five buckets.
	Counts map[Bucket]int `json:"counts"`
	// Copies is Counts again with every card weighted by its copies
	// (Card.Count), so a Commander deck's buckets plus UnknownCopies
	// total its size, 100 for a legal one. Always carries all five
	// buckets. Additive (ADR 0095 §1, note 2026-10-04): Counts stays by
	// distinct card for anything that wants a list, such as a deck
	// request's checklist.
	Copies map[Bucket]int `json:"copies"`
	// UnknownCopies is the copies the card index could not resolve,
	// sideboard and companion rows excluded. They are in no bucket, but they are
	// part of the deck's size.
	UnknownCopies int `json:"unknown_copies"`
	// Cards is sorted by bucket (see Buckets), then by name.
	Cards []Card `json:"cards"`
	// Unknown is the names the card index could not resolve. They are
	// in no bucket.
	Unknown []string `json:"unknown"`
	// Suggestions maps an unknown name to the card it was probably meant
	// to be, for a report a player asked for (deck.NearestNames). Build
	// leaves it empty: it reads the whole index for each name.
	Suggestions map[string]string `json:"suggestions,omitempty"`
	// Violations is deck.Validate's answer, reported and never
	// blocking: the checker answers "how much of this is automated",
	// not "is this legal".
	Violations []deck.Violation `json:"violations"`
	// Companion is the deck's companion (ADR 0172 §2), bucketed like
	// any card but kept out of Cards, Counts and Copies: it is not one
	// of the 100, so Copies still totals 100 for a legal deck. Absent
	// for a deck with none. Additive (ADR 0095 §1 style).
	Companion *Card `json:"companion,omitempty"`
	// Sideboard is the deck's sideboard, which seats outside the game
	// (ADR 0191), bucketed like any card but kept out of Cards, Counts
	// and Copies: it is not one of the 100, so Copies still totals 100
	// for a legal deck. A card here that is manual or unreviewed is one
	// a wish, learn or Research would bring into the game without the
	// engine knowing it. Sorted like Cards. Absent for a deck with none.
	// The companion is not in it (it has its own field above). Additive
	// (ADR 0095 §1 style).
	Sideboard []Card `json:"sideboard,omitempty"`
	// StickerSheets are the deck's sticker sheets (ADR 0208 §2): not
	// cards and not one of the 100, so kept out of Cards, Counts and
	// Copies. Each is bucketed by what the catalog runs of its ability
	// stickers. Sorted like Cards. Absent for a deck with none. Additive.
	StickerSheets []Card `json:"sticker_sheets,omitempty"`
	// Attractions are the deck's Attraction cards (ADR 0207 §2, CR
	// 717.2): the Attraction deck, outside the 100, so kept out of Cards,
	// Counts and Copies. Sorted like Cards. Absent for a deck with none.
	// An Attraction deck short of ten cards or repeating a name is
	// reported in Violations (the rule seating applies). Additive.
	Attractions []Card `json:"attractions,omitempty"`
}

// AsPrinted is how many distinct cards play exactly as printed
// (automated plus no_effect), and Resolved is how many distinct cards
// the report bucketed at all. ADR 0110 section 6's "N of M play as
// printed".
func (r *Report) AsPrinted() (n, m int) {
	for _, b := range Buckets {
		m += r.Counts[b]
	}
	return r.Counts[Automated] + r.Counts[NoEffect], m
}

// CopiesTotal is the deck's size in cards: every copy the report
// bucketed plus the copies it could not resolve.
func (r *Report) CopiesTotal() int {
	n := r.UnknownCopies
	for _, b := range Buckets {
		n += r.Copies[b]
	}
	return n
}

// AsPrintedCopies is AsPrinted by copies: how many cards of the deck
// play exactly as printed (automated plus no_effect, basics included),
// out of CopiesTotal, which counts unresolved names too.
func (r *Report) AsPrintedCopies() (n, total int) {
	return r.Copies[Automated] + r.Copies[NoEffect], r.CopiesTotal()
}

// Needed reports whether the deck has anything to request: a manual or
// an unreviewed card (ADR 0095 §3 step 2).
func (r *Report) Needed() bool {
	return len(r.Requestable(Manual))+len(r.Requestable(Unreviewed)) > 0
}

// Requestable is CardsIn without the cards C2 has decided not to play
// (Card.OutOfScope): what a deck request may ask for.
func (r *Report) Requestable(b Bucket) []Card {
	var out []Card
	for _, c := range r.CardsIn(b) {
		if !c.OutOfScope {
			out = append(out, c)
		}
	}
	return out
}

// CardsIn returns the report's cards in one bucket, in report order.
func (r *Report) CardsIn(b Bucket) []Card {
	var out []Card
	for _, c := range r.Cards {
		if c.Bucket == b {
			out = append(out, c)
		}
	}
	return out
}

// Deck is a fetched or parsed decklist plus where it came from.
type Deck struct {
	Name      string
	Source    string // "moxfield" | "archidekt" | "text"
	SourceURL string
	DeckKey   string
	Entries   []deck.Entry
	// Format is the format the deck is checked against (ADR 0222 §2).
	// Empty is Commander.
	Format game.Format
}

// ErrNoIndex is returned when no card index is loaded.
var ErrNoIndex = errors.New("deckcoverage: no card index loaded")

// Build resolves d against idx and sorts every card into its bucket.
//
// Sideboard rows are resolved and handed to deck.Validate (which warns
// about them) and bucketed on their own, in Report.Sideboard (ADR 0191):
// not part of the 100, so never in Cards, Counts or Copies. Listing them
// does not make them a reason to file a request (Needed reads the deck's
// own counts); it lets the report say which sideboard cards the engine
// would not run.
func Build(idx *cards.Index, d Deck) (*Report, error) {
	if idx == nil {
		return nil, ErrNoIndex
	}
	return BuildWith(idx, d, catalogVerdicts(idx))
}

// Verdicts is the catalogue's per-card completeness, built once. A
// caller reporting on many decks in one request (the deck library's
// list, ADR 0110 section 6) builds it once and hands it to BuildWith
// for each, instead of paying a catalog.Build per deck. It is never
// kept across requests: see catalog.Build on why it is uncached.
func Verdicts(idx *cards.Index) (map[string]catalog.Entry, error) {
	if idx == nil {
		return nil, ErrNoIndex
	}
	return catalogVerdicts(idx), nil
}

// BuildWith is Build with the verdicts supplied by the caller.
func BuildWith(idx *cards.Index, d Deck, verdicts map[string]catalog.Entry) (*Report, error) {
	if idx == nil {
		return nil, ErrNoIndex
	}

	r := &Report{
		DeckName:   strings.TrimSpace(d.Name),
		Source:     d.Source,
		SourceURL:  d.SourceURL,
		DeckKey:    d.DeckKey,
		Commanders: []string{},
		Counts:     make(map[Bucket]int, len(Buckets)),
		Copies:     make(map[Bucket]int, len(Buckets)),
		Cards:      []Card{},
		Unknown:    []string{},
		Violations: []deck.Violation{},
	}
	for _, b := range Buckets {
		r.Counts[b] = 0
		r.Copies[b] = 0
	}

	list := &deck.List{Name: r.DeckName}
	byKey := map[string]int{} // distinct-card key -> index in r.Cards
	unknownSeen := map[string]bool{}
	for _, e := range deck.EntriesFor(d.Format, d.Entries) {
		if e.Count <= 0 {
			continue
		}
		c, ok := e.Find(idx)
		if !ok {
			n := strings.TrimSpace(e.Name)
			if k := strings.ToLower(n); !unknownSeen[k] {
				unknownSeen[k] = true
				r.Unknown = append(r.Unknown, n)
			}
			if !e.IsSideboard && !e.IsCompanion {
				r.UnknownCopies += e.Count
			}
			continue
		}
		sheet := !e.IsCommander && deck.PrintsStickerSheet(c)
		attraction := !e.IsCommander && deck.PrintsAttraction(c)
		contraption := !e.IsCommander && deck.PrintsContraption(c)
		for range e.Count {
			switch {
			case e.IsCommander:
				list.Commanders = append(list.Commanders, c)
			case attraction:
				// ADR 0207 §2: an Attraction card, wherever it was listed.
				list.Attractions = append(list.Attractions, c)
			case contraption:
				// A Contraption card, wherever it was listed: the
				// Contraption deck, outside the 100.
				list.Contraptions = append(list.Contraptions, c)
			case sheet:
				// ADR 0208 §2: a sticker sheet, wherever it was listed.
				list.StickerSheets = append(list.StickerSheets, c)
			case e.IsCompanion:
				list.AddCompanion(c)
			case e.IsSideboard:
				list.Sideboard = append(list.Sideboard, c)
			default:
				list.Mainboard = append(list.Mainboard, c)
			}
		}
		if e.IsSideboard || e.IsCompanion || sheet || attraction || contraption {
			continue
		}
		if e.IsCommander {
			r.Commanders = append(r.Commanders, c.Name)
		}
		key := c.OracleID.String()
		if c.OracleID == uuid.Nil {
			key = "name:" + strings.ToLower(c.Name)
		}
		if i, ok := byKey[key]; ok {
			r.Cards[i].Count += e.Count
			continue
		}
		bucket, caveats := bucketOf(c, e.IsCommander, verdicts)
		byKey[key] = len(r.Cards)
		oracle := ""
		if c.OracleID != uuid.Nil {
			oracle = c.OracleID.String()
		}
		r.Cards = append(r.Cards, Card{
			Name:       c.Name,
			OracleID:   oracle,
			Count:      e.Count,
			Bucket:     bucket,
			Caveats:    caveats,
			OutOfScope: outOfScope(c),
		})
	}

	rank := make(map[Bucket]int, len(Buckets))
	for i, b := range Buckets {
		rank[b] = i
	}
	sort.SliceStable(r.Cards, func(a, b int) bool {
		ca, cb := r.Cards[a], r.Cards[b]
		if ca.Bucket != cb.Bucket {
			return rank[ca.Bucket] < rank[cb.Bucket]
		}
		return strings.ToLower(ca.Name) < strings.ToLower(cb.Name)
	})
	for _, c := range r.Cards {
		r.Counts[c.Bucket]++
		r.Copies[c.Bucket] += c.Count
	}

	// ADR 0172: the companion, read the way deck.Resolve reads it (a
	// lone companion in the sideboard counts), bucketed on its own.
	list.SettleCompanion()
	if c := list.Companion; c != nil {
		bucket, caveats := bucketOf(*c, false, verdicts)
		oracle := ""
		if c.OracleID != uuid.Nil {
			oracle = c.OracleID.String()
		}
		r.Companion = &Card{Name: c.Name, OracleID: oracle, Count: 1, Bucket: bucket, Caveats: caveats, OutOfScope: outOfScope(*c)}
	}

	// ADR 0191: the sideboard, read after the companion is settled so a
	// lone companion kept there is not listed twice.
	r.Sideboard = sideboardCards(list.Sideboard, verdicts)
	// ADR 0208 §2: the sticker sheets, bucketed the same way.
	r.StickerSheets = sideboardCards(list.StickerSheets, verdicts)
	// ADR 0207 §2: the Attraction deck, likewise.
	r.Attractions = sideboardCards(list.Attractions, verdicts)

	if err := deck.Validate(list, d.Format); err != nil {
		var ve *deck.ValidationError
		if errors.As(err, &ve) {
			r.Violations = append(r.Violations, ve.Violations...)
		}
	}
	return r, nil
}

// sideboardCards buckets the resolved sideboard, one row per distinct
// card with its copies, in report order (bucket, then name). Nil for an
// empty sideboard. The sideboard is the player's outside-the-game pool
// (ADR 0191); it is deliberately NOT checked here against the
// commander's colour identity or the banlist (ADR 0191, decision 3 of
// 2026-10-14: the check waits for #2352's formats), so a card is listed
// whatever its identity.
func sideboardCards(side []cards.Card, verdicts map[string]catalog.Entry) []Card {
	if len(side) == 0 {
		return nil
	}
	byKey := map[string]int{}
	var out []Card
	for _, c := range side {
		key := c.OracleID.String()
		if c.OracleID == uuid.Nil {
			key = "name:" + strings.ToLower(c.Name)
		}
		if i, ok := byKey[key]; ok {
			out[i].Count++
			continue
		}
		bucket, caveats := bucketOf(c, false, verdicts)
		oracle := ""
		if c.OracleID != uuid.Nil {
			oracle = c.OracleID.String()
		}
		byKey[key] = len(out)
		out = append(out, Card{Name: c.Name, OracleID: oracle, Count: 1, Bucket: bucket, Caveats: caveats, OutOfScope: outOfScope(c)})
	}
	rank := make(map[Bucket]int, len(Buckets))
	for i, b := range Buckets {
		rank[b] = i
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].Bucket != out[b].Bucket {
			return rank[out[a].Bucket] < rank[out[b].Bucket]
		}
		return strings.ToLower(out[a].Name) < strings.ToLower(out[b].Name)
	})
	return out
}

// outOfScope is Card.OutOfScope.
func outOfScope(c cards.Card) bool {
	_, ok := game.OutOfScope(c.OracleID.String())
	return ok
}

// bucketOf decides one card's bucket. The order matters only for a
// catalogued card whose printed text is nothing the engine lacks —
// Serra Angel's keywords — which lands in NoEffect, as ADR 0095's
// table orders it: there is nothing on it for anybody to review.
func bucketOf(c cards.Card, isCommander bool, verdicts map[string]catalog.Entry) (Bucket, []string) {
	if oos, ok := game.OutOfScope(c.OracleID.String()); ok {
		return Manual, []string{oos.Note}
	}
	gc := deck.ToGameCard(c, isCommander)
	switch {
	case game.Unimplemented(gc):
		return Manual, nil
	case !gc.NeedsEffect:
		return NoEffect, nil
	}
	v, ok := verdicts[c.OracleID.String()]
	if !ok {
		// Not Unimplemented, so the engine has an entry for it, but
		// the catalogue page knows no verdict: say so honestly rather
		// than calling it automated.
		return Unreviewed, nil
	}
	switch v.Completeness {
	case effects.CompletenessFull.String():
		return Automated, nil
	case effects.CompletenessCaveats.String():
		return Caveats, append([]string(nil), v.Caveats...)
	default:
		return Unreviewed, nil
	}
}

// catalogVerdicts indexes catalog.Build by oracle ID. catalog.Build is
// the one place completeness is merged across a card's faces (one
// caveated half makes a caveat card; an MDFC whose front has no spec
// earns a caveat no card file declares), so the checker and the
// catalogue page can never disagree about a card.
func catalogVerdicts(idx *cards.Index) map[string]catalog.Entry {
	built := catalog.Build(idx)
	out := make(map[string]catalog.Entry, len(built.Cards))
	for _, e := range built.Cards {
		out[e.OracleID] = e
	}
	return out
}
