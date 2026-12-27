// Package deck owns deck-list parsing and Commander-format
// validation. A decklist comes in as either JSON (Moxfield export)
// or plain text; the parser resolves each name against the
// cards.Index, and the validator enforces the Commander rules the
// sandbox cares about at S05: 100-card singleton, exactly one
// commander, color identity subset, and format legality pinned to
// the game's banlist snapshot.
//
// Banlist pinning is an explicit NON-goal at S05: Validate reads
// legalities live out of the cards.Index, and the server loads its
// Scryfall dump exactly once at startup and never hot-reloads. That
// pins the banlist to whatever the operator shipped with — good
// enough for a home server. When a future sprint introduces
// mid-process refreshes, this validator will need to either freeze
// a per-game snapshot of Legalities at Create() time or consult the
// timestamp stored on List.ParsedAt; neither is wired today.
package deck

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// MaxSideboard is the most sideboard cards a deck may carry (ADR 0191
// §5): the engine's cap (game.MaxSideboardSize), so the deck checker and
// the seat agree.
const MaxSideboard = game.MaxSideboardSize

// List is a parsed, resolved decklist. Cards are by reference to the
// Scryfall index; the UI and the game package dereference them via
// cards.Card.ID. Instance IDs are allocated on game-start, not here.
type List struct {
	// Name is the deck's display name (from the source file, if any).
	// Not load-bearing — the UI shows it alongside the player name in
	// the lobby.
	Name string `json:"name,omitempty"`

	// Commanders is the set of cards placed in the command zone: one
	// card, or two that a partner ability pairs (CR 702.124: partner,
	// partner—[text], partner with [name], choose a Background,
	// Doctor's companion; #2142, #2874). Validate judges the pair; a
	// Background is listed after the commander that chose it.
	Commanders []cards.Card `json:"commanders"`

	// Companion is the card the deck reveals as its companion (CR
	// 702.139a, ADR 0172 §1), or nil. It is NOT one of the 100 cards:
	// the count, singleton and colour-identity checks of the deck never
	// see it, and Validate judges it on its own (companion.go). It
	// seats outside the game (game.Player.Companion), never in the
	// library.
	Companion *cards.Card `json:"companion,omitempty"`

	// CompanionFromSideboard is true when Companion was not declared
	// but read off a sideboard holding that one companion card (ADR
	// 0172 owner decision 3). Validate says so with a warning.
	CompanionFromSideboard bool `json:"companion_from_sideboard,omitempty"`

	// extraCompanions names every companion row past the first: a list
	// reveals at most one (CR 103.2b), so Validate refuses the rest.
	extraCompanions []string

	// Mainboard is the 99 (or more, pre-validation) cards placed in
	// the library. Order is the original decklist order; the game's
	// Start step shuffles it.
	Mainboard []cards.Card `json:"mainboard"`

	// Sideboard is carried through from the source but not used at
	// S05 — Commander doesn't use a sideboard in casual play. We
	// keep it so we can surface warnings if a player uploads a
	// Standard-style decklist by mistake.
	Sideboard []cards.Card `json:"sideboard,omitempty"`

	// Attractions is the deck's Attraction deck (CR 717.2, ADR 0207
	// §2): every Attraction card the list names, wherever it was listed
	// (Resolve routes them by type line), because an Attraction never
	// begins the game in the deck. Not one of the 100: the count,
	// singleton and colour-identity checks never see it. It seats face
	// down in the command zone (game.Player.AttractionDeck), when it is
	// a legal Attraction deck (SeatedAttractions).
	Attractions []cards.Card `json:"attractions,omitempty"`

	// Contraptions is the deck's Contraption deck (the ADR 0207
	// amendment of 2026-12-02, game/contraptions.go): every Contraption
	// card the list names, wherever it was listed (Resolve routes them by
	// type line), because a Contraption never begins the game in the
	// deck. Not one of the 100. It seats face down in the command zone
	// (game.Player.ContraptionDeck), all of it: no deck-size rule for a
	// Contraption deck is applied.
	Contraptions []cards.Card `json:"contraptions,omitempty"`

	// StickerSheets are the deck's sticker sheets (CR 123.2, ADR 0208
	// §2): every record whose type line is "Stickers", wherever the list
	// named it. Not cards and not one of the 100. They reach the game as
	// data (game.Player.StickerSheetPool) when the pool is legal
	// (SeatedStickerSheets, CR 123.2a).
	StickerSheets []cards.Card `json:"sticker_sheets,omitempty"`

	// Choices are the deck-building choices the list makes for its cards
	// (S82 seam S9-07, deck_choices.go), normalised, keyed by the card's
	// oracle ID. Every copy of a card carries its choice into the game
	// (game.Card.DeckChoices). Deck data, not personal data (ADR 0149).
	Choices map[string][]string `json:"choices,omitempty"`

	// badChoices are the written choices Resolve refused, for Validate.
	badChoices []Violation
	// becomes maps a basic land card's lower-case name to the card it is
	// seated as (The Wondrous Architect's choice, deck_choices.go).
	becomes map[string]cards.Card
	// copiesAs maps a card's deck-choice key to the card it is a copy of
	// in every zone (Awoken Nephilim's choice, deck_choices.go).
	copiesAs map[string]cards.Card

	// ParsedAt is wall-clock time when this list was resolved against
	// the Scryfall index. The validator uses this to cross-check
	// against the game's format-pin date.
	ParsedAt time.Time `json:"parsed_at"`
}

// Entry is a pre-resolution decklist row: a card name + quantity +
// which board it lives in. Parsers produce []Entry; Resolve turns
// that into a List by looking up each name in the cards.Index.
type Entry struct {
	Name string
	// LongName is the row's name with the brackets Name lost, or "" when
	// it lost none that could be part of one: "Erase (Not the Urza's
	// Legacy One)" is a different card from Erase, and only the card
	// index can tell its brackets from a printing or a note (#8798). Read
	// it through Find.
	LongName    string
	Count       int
	IsCommander bool
	// CommanderInferred is true when no heading or marker made this row
	// a commander: ParseText guessed it from a short unheaded last
	// block. EntriesFor reads such a row as the sideboard for a format
	// with no commander (ADR 0222 §2).
	CommanderInferred bool
	IsSideboard       bool
	// IsCompanion marks the deck's companion row (ADR 0172 §1): a
	// `Companion` text section, Moxfield's `companions` board or an
	// Archidekt `Companion` category.
	IsCompanion bool
	// PrintingID, SetCode and CollectorNo name the printing the deck's
	// source chose, when it said: an Archidekt `uid`, a Moxfield
	// `scryfall_id`, a text line's "(SNC) 213". All zero when the
	// source names none, and Resolve then takes the index's default
	// printing for the name. They pick a picture and nothing else
	// (ADR 0192 §2).
	PrintingID  uuid.UUID
	SetCode     string
	CollectorNo string
	// Choice is the text of the row's "{choice: ...}" marker (S82 seam
	// S9-07, deck_choices.go), its values separated by commas, as
	// written; HasChoice says the row had one. Resolve normalises it for
	// the card. A string, so Entry stays comparable.
	Choice    string
	HasChoice bool
	// Foil is the deck source's foil mark on the row: a premium finish
	// (foil or etched foil) on the copies it names, as Moxfield and
	// Archidekt record it and their text exports write it ("*F*",
	// "*E*"). Unlike the printing it is not only a picture: it is carried
	// into the game as a printed fact (game.PrintedFacts.Foil) for the
	// cards that ask whether a card is premium or shiny (S8-39, owner
	// answer Q21 c). Deck data, not data about a person.
	Foil bool
}

// Find looks the row's card up: by the name with its brackets when the
// index has a card of that name, and otherwise by the plain name.
func (e Entry) Find(idx *cards.Index) (cards.Card, bool) {
	if e.LongName != "" {
		if c, ok := idx.FindByName(e.LongName); ok {
			return c, true
		}
	}
	return idx.FindByName(e.Name)
}

// UnknownCardError is returned when a decklist references a card the
// Scryfall index doesn't know about. Surfaces all unknown names at
// once so the user can fix the whole deck in one round-trip rather
// than rebuild N times.
type UnknownCardError struct {
	// Names are the names no card has, each once, as the list spelt them.
	Names []string
	// Nearest maps a name to the card it was probably meant to be. Only
	// the first maxNearest names are looked up.
	Nearest map[string]string
}

// maxNearest bounds how many unknown names a list gets a suggestion for:
// each one reads the whole card index, and a list with more than this many
// is not a list of slips.
const maxNearest = 12

// NearestNames looks up the card each unknown name was probably meant to be.
func NearestNames(idx *cards.Index, names []string) map[string]string {
	out := map[string]string{}
	for _, n := range names[:min(len(names), maxNearest)] {
		if near, ok := idx.Nearest(n); ok {
			out[n] = near
		}
	}
	return out
}

// Summary is the headline over Violations, which name the cards.
func (e *UnknownCardError) Summary() string {
	if len(e.Names) == 1 {
		return "One name in this list is not a card we know."
	}
	return fmt.Sprintf("%d names in this list are not cards we know.", len(e.Names))
}

func (e *UnknownCardError) Error() string {
	if len(e.Names) == 1 {
		return fmt.Sprintf("deck: unknown card %q", e.Names[0])
	}
	return fmt.Sprintf("deck: %d unknown cards: %s", len(e.Names), strings.Join(e.Names, ", "))
}

// Violations projects the unknown-name list into the same Violation
// shape Validate emits, so the HTTP layer can render a single 422
// `{"error", "violations": [...]}` body regardless of whether the
// failure came from Resolve or Validate.
func (e *UnknownCardError) Violations() []Violation {
	out := make([]Violation, 0, len(e.Names))
	for _, n := range e.Names {
		msg := fmt.Sprintf("No card is called %q. Check the spelling, and use the English name.", n)
		if near := e.Nearest[n]; near != "" {
			msg = fmt.Sprintf("No card is called %q. Did you mean %s?", n, near)
		}
		out = append(out, Violation{Code: CodeUnknownCard, Card: n, Message: msg})
	}
	return out
}

// Resolve turns a slice of Entry rows into a List by looking each
// name up in idx. Unknown names are collected into a single
// UnknownCardError so a bad decklist fails in one shot rather than
// name-by-name. ResolveName is case-insensitive (see cards.Index).
//
// A commander that prints companion (Jegantha as a commander) is an
// ordinary commander: it is in the starting deck, so its companion
// ability does nothing (ADR 0172 §1). Companion rows fill
// List.Companion, the first one; Validate refuses any more.
func Resolve(idx *cards.Index, name string, entries []Entry) (*List, error) {
	if idx == nil {
		return nil, errors.New("deck: no card index available — run scryfall-refresh.sh")
	}
	list := &List{Name: strings.TrimSpace(name), ParsedAt: time.Now().UTC()}
	var unknown []string
	unknownSeen := map[string]bool{}

	for _, e := range entries {
		if e.Count <= 0 {
			continue
		}
		c, ok := e.Find(idx)
		if !ok {
			if k := strings.ToLower(e.Name); !unknownSeen[k] {
				unknownSeen[k] = true
				unknown = append(unknown, e.Name)
			}
			continue
		}
		// ADR 0192 §2: the printing the deck named, when the index
		// has it and it is the same card. Otherwise the default.
		if p, found := idx.FindPrintingOf(c, e.PrintingID, e.SetCode, e.CollectorNo); found {
			c = p
		}
		// S9-07: the row's deck-building choice (deck_choices.go).
		list.applyDeckChoice(idx, &c, splitDeckChoice(e.Choice), e.HasChoice, e.IsCommander)
		// S8-39: the row's foil mark rides on its copies.
		c.Foil = e.Foil
		switch {
		case e.IsCommander:
			for range e.Count {
				list.Commanders = append(list.Commanders, c)
			}
		case PrintsStickerSheet(c):
			// ADR 0208 §2, CR 123.2: a sticker sheet is not a card. It
			// is one of the deck's sheets whichever section named it
			// (a "Stickers:" heading, Moxfield's stickers board, or a
			// plain list).
			for range e.Count {
				list.StickerSheets = append(list.StickerSheets, c)
			}
		case e.IsCompanion:
			for range e.Count {
				list.AddCompanion(c)
			}
		case e.IsSideboard:
			for range e.Count {
				list.Sideboard = append(list.Sideboard, c)
			}
		case PrintsContraption(c):
			// A Contraption card is in the Contraption deck, never the
			// 100, whichever section named it.
			for range e.Count {
				list.Contraptions = append(list.Contraptions, c)
			}
		case PrintsAttraction(c):
			// ADR 0207 §2, CR 717.2: an Attraction card is in the
			// Attraction deck, never the 100, whichever section named
			// it (an "Attractions:" heading, Moxfield's attractions
			// board, or a plain list).
			for range e.Count {
				list.Attractions = append(list.Attractions, c)
			}
		default:
			for range e.Count {
				list.Mainboard = append(list.Mainboard, c)
			}
		}
	}

	if len(unknown) > 0 {
		return nil, &UnknownCardError{Names: unknown, Nearest: NearestNames(idx, unknown)}
	}
	backgroundsLast(list.Commanders)
	list.SettleCompanion()
	return list, nil
}

// AddCompanion records one companion row on the list: the first fills
// Companion, and any more are kept for Validate to refuse (CR 103.2b).
// Exported for callers that build a List by hand, as the deck checker
// does (deckcoverage).
func (l *List) AddCompanion(c cards.Card) {
	if l.Companion == nil {
		companion := c
		l.Companion = &companion
		return
	}
	l.extraCompanions = append(l.extraCompanions, c.Name)
}

// SettleCompanion reconciles the companion with the sideboard once
// every row is in (settleCompanionSideboard). Resolve calls it; a
// caller that builds a List by hand calls it too, so both read a list
// the same way.

// settleCompanionSideboard reconciles the companion with the sideboard
// (ADR 0172 §1 and owner decision 3):
//
//   - a declared companion that is ALSO a sideboard row is one card,
//     not two. Moxfield lists the companion on both its `companions`
//     and `sideboard` boards in most public decks, so one sideboard
//     copy of the companion is dropped;
//   - with no companion declared, a sideboard of exactly one card that
//     prints a companion ability is read as the companion, and
//     CompanionFromSideboard makes Validate say so. Any other sideboard
//     is left alone and keeps the ordinary sideboard warning.
func (l *List) SettleCompanion() { settleCompanionSideboard(l) }

func settleCompanionSideboard(list *List) {
	if list.Companion != nil {
		for i, c := range list.Sideboard {
			if sameCard(c, *list.Companion) {
				list.Sideboard = append(list.Sideboard[:i:i], list.Sideboard[i+1:]...)
				break
			}
		}
		return
	}
	if len(list.Sideboard) == 1 && printsCompanion(list.Sideboard[0]) {
		companion := list.Sideboard[0]
		list.Companion = &companion
		list.Sideboard = nil
		list.CompanionFromSideboard = true
	}
}

// sameCard reports whether two resolved records are the same card: the
// same oracle ID, or the same name when either record has none.
func sameCard(a, b cards.Card) bool {
	if a.OracleID != uuid.Nil && b.OracleID != uuid.Nil {
		return a.OracleID == b.OracleID
	}
	return strings.EqualFold(a.Name, b.Name)
}

// printsCompanion reports whether a card has a companion ability (CR
// 702.139a): Scryfall's keyword list, or a "Companion — " line on the
// card or any face, for a record whose keyword list is missing.
func printsCompanion(c cards.Card) bool {
	for _, kw := range c.Keywords {
		if strings.EqualFold(strings.TrimSpace(kw), "companion") {
			return true
		}
	}
	if hasCompanionLine(c.OracleText) {
		return true
	}
	for _, face := range c.CardFaces {
		if hasCompanionLine(face.OracleText) {
			return true
		}
	}
	return false
}

// hasCompanionLine is the oracle-text half of printsCompanion. Scryfall
// introduces the condition with an em dash (U+2014).
//
// "Rulebreaker companion — " (The Mystery Booster, S82 seam S9-07) is a
// companion ability whose condition is a Rulebreaker deck rule.
func hasCompanionLine(text string) bool {
	return strings.Contains(text, "Companion — ") || strings.Contains(text, "Rulebreaker companion — ")
}

// ToGameCards converts a resolved List into the []game.Card slice
// that game.AddPlayer / game.ReplaceDeck expects. Each card gets a
// fresh InstanceID (game uses these to distinguish physical copies
// of the same printed card), the Scryfall UUID is stamped for
// client-side image lookup, and IsCommander is set on each
// commander card. The companion, when there is one, comes last with
// IsCompanion set, which seats it outside the game rather than in the
// library (ADR 0172 §3). The sideboard comes after it, each card with
// IsSideboard set, which seats it outside the game as well (ADR 0191
// §3). Owner / Controller are left as uuid.Nil — the game package
// re-stamps them at seat time.
func (l *List) ToGameCards() []game.Card {
	out := make([]game.Card, 0, len(l.Commanders))
	for i, c := range l.Commanders {
		// S10-01: a partner commander that is a copy of the other one
		// (Enolc, Perfect Clone; deck_choices_seat.go).
		if other, ok := l.partnerCopyOf(i); ok {
			out = append(out, seatPartnerCopy(c, other))
			continue
		}
		// #8522: an Oathbreaker deck's signature spell is listed with
		// the commanders and seated beside them. It keeps IsCommander,
		// so the engine's command-zone cast and per-card tax apply to
		// it, and IsSignatureSpell says which of the two it is.
		if isSignatureSpellCard(c) {
			card := l.seatedCard(c, true)
			card.IsSignatureSpell = true
			out = append(out, card)
			continue
		}
		out = append(out, l.seatedCard(c, true))
	}
	for _, c := range l.Mainboard {
		// S9-07: a basic land card the commander's choice turns into
		// another card (The Wondrous Architect) is seated as that card.
		if into, ok := l.becomes[strings.ToLower(c.Name)]; ok && isBasicLand(c) {
			c = into
		}
		out = append(out, l.seatedCard(c, false))
	}
	if l.Companion != nil {
		companion := l.seatedCard(*l.Companion, false)
		companion.IsCompanion = true
		out = append(out, companion)
	}
	for _, c := range l.SeatedSideboard() {
		card := l.seatedCard(c, false)
		card.IsSideboard = true
		out = append(out, card)
	}
	// ADR 0207 §2: the Attraction deck, after everything else. Each card
	// carries AstrotoriumBack (toGameCard), which seats it there.
	for _, c := range l.SeatedAttractions() {
		out = append(out, toGameCard(c, false))
	}
	// The Contraption deck. Each card carries ContraptionBack
	// (toGameCard), which seats it there.
	for _, c := range l.Contraptions {
		out = append(out, toGameCard(c, false))
	}
	// ADR 0208 §2: the sticker sheets, as pseudo-cards the game seats
	// as data (game.Player.StickerSheetPool), never in a zone.
	for _, c := range l.SeatedStickerSheets() {
		out = append(out, stickerSheetCard(c))
	}
	// S82 seam S9-07: every copy carries its card's deck-building choice.
	if len(l.Choices) > 0 {
		for i := range out {
			key := out[i].OracleID
			if key == "" {
				key = strings.ToLower(out[i].Name)
			}
			if ch := l.Choices[key]; len(ch) > 0 {
				out[i].DeckChoices = append([]string(nil), ch...)
			}
		}
	}
	return out
}

// seatedCard is toGameCard with the deck's choices applied (S82 seam
// S9-07): a card that is a copy of the card its choice names in every zone
// (Awoken Nephilim) is seated as that card, "except it's also Legendary",
// keeping its own printing's picture.
func (l *List) seatedCard(c cards.Card, isCommander bool) game.Card {
	named, ok := l.copiesAs[deckChoiceKey(c)]
	if !ok {
		out := toGameCard(c, isCommander)
		// S10-01: a choice that is the card's printed values in every
		// zone (deck_choices_seat.go).
		if rule := deckChoiceRuleOf(c); rule != nil && rule.seat != nil {
			if vals := l.Choices[deckChoiceKey(c)]; len(vals) > 0 {
				rule.seat(vals, &out)
			}
		}
		return out
	}
	out := toGameCard(named, isCommander)
	out.ScryfallID = c.ID.String()
	if !strings.Contains(out.TypeLine, "Legendary") {
		out.TypeLine = "Legendary " + out.TypeLine
	}
	return out
}

// MinAttractionDeck is the smallest Attraction deck constructed play
// allows (CR 717.2a): ten cards, each with a different English name.
const MinAttractionDeck = 10

// SeatedAttractions is the Attraction deck that reaches the game: the
// whole of it when it is a legal constructed Attraction deck (CR
// 717.2a: at least ten cards, every name different), and nothing
// otherwise (ADR 0207 §2). Validate says so with a warning, the way an
// oversized sideboard is said and not seated; the server never chooses
// which cards of an illegal one to keep.
func (l *List) SeatedAttractions() []cards.Card {
	if !attractionDeckLegal(l.Attractions) {
		return nil
	}
	return l.Attractions
}

// attractionDeckLegal is CR 717.2a for a constructed deck.
func attractionDeckLegal(deck []cards.Card) bool {
	if len(deck) < MinAttractionDeck {
		return false
	}
	seen := make(map[string]bool, len(deck))
	for _, c := range deck {
		if seen[c.Name] {
			return false
		}
		seen[c.Name] = true
	}
	return true
}

// PrintsAttraction reports whether a card is an Attraction card (CR
// 717.1): the Attraction subtype on its printed type line. Every such
// card has the Astrotorium back.
func PrintsAttraction(c cards.Card) bool { return printsSubtype(c, game.AttractionSubtype) }

// PrintsContraption reports whether a card is a Contraption card: the
// Contraption subtype on its printed type line (game/contraptions.go).
// Every such card has the Contraption back.
func PrintsContraption(c cards.Card) bool { return printsSubtype(c, game.ContraptionSubtype) }

// printsSubtype reports whether the printed type line names subtype.
func printsSubtype(c cards.Card, subtype string) bool {
	_, subtypes, ok := strings.Cut(c.TypeLine, "—")
	if !ok {
		return false
	}
	for _, s := range strings.Fields(subtypes) {
		if s == subtype {
			return true
		}
	}
	return false
}

// SeatedSideboard is the sideboard that reaches the game: the whole of
// it when it holds at most MaxSideboard cards, and nothing when it holds
// more (ADR 0191 §5). Validate says so with a warning. The server never
// chooses which cards of an oversized one to keep.
func (l *List) SeatedSideboard() []cards.Card {
	if len(l.Sideboard) > MaxSideboard {
		return nil
	}
	return l.Sideboard
}

// ToGameCard converts one indexed Scryfall card into the game.Card
// the engine plays with. Exported so the develop environment's card
// spawner (ADR 0023) produces instances identical to imported ones
// rather than a lookalike that drifts from this function.
func ToGameCard(c cards.Card, isCommander bool) game.Card {
	return toGameCard(c, isCommander)
}

// printedLoyalty parses Scryfall's top-level printed starting
// loyalty to an int (CR 306.5b).
//
// It used to fall back to "the first face that prints a loyalty",
// because Scryfall puts loyalty on the FACE for double-faced cards
// and leaves the top-level field empty — without which every
// transforming planeswalker imported with zero loyalty and died to
// the CR 704.5i SBA the instant it resolved (#274).
//
// ADR 0034 makes that fallback both unnecessary and wrong. Per-face
// loyalty now lives on game.Face and SetFace(0) materialises the
// FRONT face's, which for Nissa, Vastwood Seer // Nissa, Sage
// Animist is correctly zero: the front face is a 4/4 Elf Scout, and
// handing it the back face's 3 was the whole-card fallback papering
// over the missing face model.
//
// Non-numeric values ("X" on the handful of X-loyalty designs) parse
// to zero, matching how power / toughness handle "*". Those cards
// stay a manual-sandbox case: the player adds counters by hand.
func printedLoyalty(c cards.Card) int {
	n, _ := strconv.Atoi(strings.TrimSpace(c.Loyalty))
	return n
}

// printedDefense is printedLoyalty for battles (CR 310.4). Same
// posture on a non-numeric value: zero, and a manual sandbox case.
// Nothing printed puts a non-numeric defense on a card, but the
// parse is the same shape so the failure mode is too.
func printedDefense(c cards.Card) int {
	n, _ := strconv.Atoi(strings.TrimSpace(c.Defense))
	return n
}

// printedKeywords translates Scryfall's `keywords` array into the
// engine's canonical keyword tokens. Scryfall capitalises as the
// card prints ("Flying", "First strike") and lists every mechanic
// on the card, including set-specific ones the engine has never
// heard of ("Prepared", "Waterbend"), so game.CanonicalKeyword
// lowercases and drops anything outside the enforced set.
//
// Issues #317 / #319 / #320: before this, printed keywords existed
// ONLY in the opt-in effect catalog, which covers a few hundred
// cards. Vigilance, flash, flying, trample, deathtouch, lifelink,
// first / double strike, menace, reach, haste and defender were all
// inert on every other card — the attacker tapped, the flash spell
// was refused at instant speed, the flier was blocked by ground
// creatures. Keywords are printed card data, like power / toughness
// and starting loyalty (#274), so they travel the same road.
//
// The multi-face narrowing is the one subtlety. Scryfall puts
// `keywords` at the TOP level even for double-faced cards, where it
// is the UNION over every face and the faces carry no arrays of
// their own: Aang, Swift Savior // Aang and La, Ocean's Fury lists
// flash and flying (front) next to reach and trample (back). A
// game.Card is the front face for every purpose that reads keywords
// today, so a keyword the front face's oracle text does not print
// is dropped. The match is against comma-separated entries of a
// line, which is how keyword abilities are printed ("Reach,
// trample"; older wording "Trample; rampage 2" separates them with
// semicolons, game.KeywordLineParts), so prose that merely mentions a keyword ("target
// creature gains trample") can't smuggle one in.
func printedKeywords(c cards.Card) []string {
	return printedKeywordsForFace(c, 0)
}

// printedKeywordsForFace is printedKeywords narrowed to face `face` of
// a multi-faced card rather than the front: Scryfall's union confirmed
// against that face's own keyword lines. ADR 0107 §4 stamps each face
// of a double-faced card with its own list (game.Face.Keywords), so a
// back face cast with disturb, or reached by transforming, has its own
// keywords and not the front face's (CR 712.8e).
func printedKeywordsForFace(c cards.Card, face int) []string {
	if len(c.Keywords) == 0 {
		return nil
	}
	var front map[string]int
	if len(c.CardFaces) > 1 && face >= 0 && face < len(c.CardFaces) {
		front = keywordLineCounts(c.CardFaces[face].OracleText)
	}
	var scanned map[string]int
	wantProtection := false
	wantHexproofFrom := false
	wantToxic := false
	wantAnnihilator := false
	wantRenown := false
	wantModular := false
	wantRampage := false
	out := make([]string, 0, len(c.Keywords))
	for _, raw := range c.Keywords {
		kws, ok := game.CanonicalKeywords(raw)
		if !ok {
			// PROTECTION lands here, always: Scryfall's array carries
			// the bare family name and the quality lives only in the
			// oracle text, so the tokens come from the line scan
			// below instead (#662). Everything else Scryfall names
			// that the engine does not enforce is simply dropped.
			if strings.EqualFold(strings.TrimSpace(raw), "protection") {
				wantProtection = true
			}
			// HEXPROOF FROM [quality] (CR 702.11e, #3172) is protection's
			// shape: the array says "Hexproof from" and the quality is
			// only in the oracle line, so the token comes from the line
			// scan below. The bare "Hexproof" Scryfall tags beside it is
			// dropped by the narrow-variant check.
			if strings.EqualFold(strings.TrimSpace(raw), "hexproof from") {
				wantHexproofFrom = true
			}
			// TOXIC (CR 702.164) is the same shape: the array says
			// "Toxic" and the amount is only in the oracle line
			// ("Toxic 2"), so the numbered token comes from the line
			// scan too (ADR 0056 Decision 1). A card whose lines name
			// no amount stamps nothing, which errs weaker.
			if strings.EqualFold(strings.TrimSpace(raw), game.KeywordToxic) {
				wantToxic = true
			}
			// ANNIHILATOR (CR 702.86) is toxic's shape exactly: the
			// array says "Annihilator" and the number is only in the
			// oracle line ("Annihilator 4"), ADR 0113 §2.
			if strings.EqualFold(strings.TrimSpace(raw), game.KeywordAnnihilator) {
				wantAnnihilator = true
			}
			// RENOWN (CR 702.112) too: the array says "Renown" and the
			// number is only in the oracle line ("Renown 2"), #2049.
			if strings.EqualFold(strings.TrimSpace(raw), game.KeywordRenown) {
				wantRenown = true
			}
			// MODULAR (CR 702.43, #2012) is the same shape again.
			if strings.EqualFold(strings.TrimSpace(raw), game.KeywordModular) {
				wantModular = true
			}
			// RAMPAGE (CR 702.23, #5769) is the same shape again.
			if strings.EqualFold(strings.TrimSpace(raw), game.KeywordRampage) {
				wantRampage = true
			}
			continue
		}
		kw := kws[0]
		if front != nil && front[kw] == 0 {
			continue
		}
		// A keyword with a NARROWER printed variant has to be
		// confirmed against the oracle text, because Scryfall tags
		// the variant with the broad name as well. 21 cards —
		// Knight of Grace, Garruk's Harbinger, Sphinx of the
		// Guildpact, six Jaheiras — print only "Hexproof from
		// black" / "Hexproof from monocolored" and carry BOTH
		// "Hexproof" and "Hexproof from" in the array. Taking the
		// array at its word would make every one of them fully
		// untargetable by opponents: STRONGER than printed, which
		// is the direction this repo never errs in. The line scan
		// finds "Hexproof from black" as its own entry, which is
		// not the bare keyword, so the broad grant is dropped and
		// the card keeps the narrow ability it prints — as a
		// simplification, that narrow ability is then not enforced
		// at all, which errs weaker.
		if narrowVariantKeywords[kw] {
			if scanned == nil {
				scanned = keywordLineCountsOf(c)
			}
			if scanned[kw] == 0 {
				continue
			}
		}
		out = append(out, kw)
	}
	// Protection (CR 702.16) is PARAMETERISED, so it cannot come off
	// the array the way every other keyword does: Scryfall says only
	// "Protection" and the quality is in the oracle text. The tokens
	// are read from the keyword-ability LINES instead, through the
	// same scan the narrow-variant confirmation uses — which also
	// gives the multi-face narrowing for free, because a keyword the
	// front face does not print is not in `front`.
	//
	// A quality protection.go's closed grammar cannot parse mints
	// nothing, so the card carries no protection at all and stays
	// flagged by the ADR 0037 coverage signal. Errs weaker, exactly
	// as ADR 0038 §6 chose for "Hexproof from".
	if wantProtection {
		lines := front
		if lines == nil {
			if scanned == nil {
				scanned = keywordLineCountsOf(c)
			}
			lines = scanned
		}
		var protections []string
		for kw, n := range lines {
			if n == 0 {
				continue
			}
			if _, ok := game.ParseProtectionQuality(kw); ok && !containsString(out, kw) {
				protections = append(protections, kw)
			}
		}
		// Map iteration order is random and Card.Keywords is what the
		// client's badge row renders, so the tokens are sorted — the
		// printed order is not recoverable from a set, and a stable
		// order is what stops a card's badges shuffling between
		// imports.
		sort.Strings(protections)
		out = append(out, protections...)
	}
	if wantHexproofFrom {
		lines := front
		if lines == nil {
			if scanned == nil {
				scanned = keywordLineCountsOf(c)
			}
			lines = scanned
		}
		var variants []string
		for kw, n := range lines {
			if n == 0 {
				continue
			}
			if _, ok := game.ParseHexproofFromQuality(kw); ok && !containsString(out, kw) {
				variants = append(variants, kw)
			}
		}
		// Sorted for the same stable-badge reason as protection.
		sort.Strings(variants)
		out = append(out, variants...)
	}
	// Toxic and annihilator are numbered keywords: Scryfall's array
	// says only the word, so their tokens are read off the keyword
	// lines, like protection's (ADR 0056 Decision 1, ADR 0113 §2). A
	// card whose lines name no number stamps nothing, which errs weaker.
	for _, want := range []struct {
		on    bool
		parse func(string) (int, bool)
	}{
		{wantToxic, game.ToxicValue},
		{wantAnnihilator, game.AnnihilatorValue},
		{wantRenown, game.RenownValue},
		{wantModular, game.ModularValue},
		{wantRampage, game.RampageValue},
	} {
		if !want.on {
			continue
		}
		lines := front
		if lines == nil {
			if scanned == nil {
				scanned = keywordLineCountsOf(c)
			}
			lines = scanned
		}
		var numbered []string
		for kw, n := range lines {
			if n == 0 {
				continue
			}
			if _, ok := want.parse(kw); ok && !containsString(out, kw) {
				numbered = append(numbered, kw)
			}
		}
		// Sorted for the same stable-badge reason as protection.
		sort.Strings(numbered)
		out = append(out, numbered...)
	}
	// A CUMULATIVE keyword (prowess, toxic — game.KeywordIsCumulative,
	// CR 702.108b / 702.164b) is a real thing per PRINTED INSTANCE, but
	// everything above stamps at most one token per distinct keyword
	// string: Scryfall's `keywords` array is a SET ("Prowess, prowess"
	// still lists "Prowess" once), and the protection / toxic scans
	// just above dedupe on the same string for the same reason a
	// protection quality or a toxic amount is normally printed once
	// per card. So grow `out` to match the keyword's own repeat count
	// on the oracle line — the one place a doubled keyword ("Prowess,
	// prowess" — Thor Odinson, Ruric Thar, Biomagus, #1510) is still
	// visible, the same source toxic's amount already comes from.
	if len(out) > 0 {
		counts := front
		if counts == nil {
			if scanned == nil {
				scanned = keywordLineCountsOf(c)
			}
			counts = scanned
		}
		for _, kw := range append([]string(nil), out...) {
			if !game.KeywordIsCumulative(kw) {
				continue
			}
			for i := 1; i < counts[kw]; i++ {
				out = append(out, kw)
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// containsString is a plain membership test for the small token
// slices in this file.
func containsString(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// narrowVariantKeywords lists the canonical tokens whose Scryfall
// entry can be a superset of what the card prints, so a bare
// keyword-ability line is required before the token is stamped.
// "Hexproof" was the first ("Hexproof from <quality>"); shroud and
// the combat keywords have no parameterised form.
//
// Split second (#1519) is the second, for a different reason: it can
// be printed on an ABILITY rather than on the card. The Fearsome
// Flock's "split second level up {2}{U}" earns it Scryfall's "Split
// second" tag, and a creature SPELL stamped with the token would shut
// the table down when cast — stronger than printed, since only its
// level-up activation can't be responded to. The line scan reads
// "split second level up {2}{U}" as no keyword at all, so the token is
// kept only for a card whose own line is the bare keyword.
var narrowVariantKeywords = map[string]bool{"hexproof": true, game.KeywordSplitSecond: true}

// keywordLineCountsOf sums the keyword-ability line counts across
// every oracle text a printing carries — the top-level one for a
// single-faced card, each face's for a multi-faced one. The
// multi-face NARROWING above is a separate, stricter check; this is
// only asked whether (and how many times) the bare keyword is printed
// anywhere at all. Summing rather than unioning is safe because
// Scryfall fills exactly one of "top-level text" / "per-face text" in
// for any one printing (oracleTexts' doc comment), so in practice this
// sums exactly one non-empty text with a run of empty ones.
func keywordLineCountsOf(c cards.Card) map[string]int {
	out := keywordLineCounts(c.OracleText)
	for _, f := range c.CardFaces {
		for kw, n := range keywordLineCounts(f.OracleText) {
			out[kw] += n
		}
	}
	return out
}

// keywordLineCounts collects the canonical keywords printed as
// keyword abilities in one face's oracle text, counting how many
// times each canonical token appears rather than just whether it
// appears at all — CR 702.108b's "Prowess, prowess" and CR 702.164b's
// duplicate toxic lines both depend on the repeat count, not merely
// the presence (#1510). A keyword ability occupies its own line,
// alone or comma-separated from its neighbours ("Flash", "Flying,
// vigilance", "Reach, trample", "Prowess, prowess") — or, in older
// wording, semicolon-separated ("Flying; trample; rampage 4", #5791,
// split by game.KeywordLineParts); reminder text in
// parentheses is stripped first so a reminder that names another
// keyword doesn't count. Only exact matches after the split are
// kept, so a sentence is never mistaken for a keyword line.
func keywordLineCounts(text string) map[string]int {
	out := map[string]int{}
	for _, line := range strings.Split(text, "\n") {
		if i := strings.IndexByte(line, '('); i >= 0 {
			line = line[:i]
		}
		parts := game.KeywordLineParts(line)
		if isSentenceLine(line, parts) {
			continue
		}
		for _, part := range parts {
			// CanonicalKeywords, not the singular form: "protection
			// from Demons and from Dragons" is one comma-separated
			// part and two abilities (CR 702.16m, #662).
			kws, ok := game.CanonicalKeywords(part)
			if !ok {
				continue
			}
			for _, kw := range kws {
				out[kw]++
			}
		}
	}
	return out
}

// isSentenceLine reports whether a line (reminder text already cut) is
// a SENTENCE rather than a keyword-ability line: it ends with a full
// stop and its first part (game.KeywordLineParts) is not a keyword. A keyword
// line never reads that way — "Flying, vigilance", "Annihilator 2",
// "Trample, haste, annihilator 1" — but a sentence can have a part
// between two commas that IS a keyword. Flayer of Loyalties' cast
// trigger ends "gains trample, annihilator 2, and haste.", and counting
// that "annihilator 2" would give the card a second, unprinted
// instance of a cumulative keyword: stronger than printed (#2073).
//
// A line with a SEMICOLON in it needs no full stop to be a sentence
// (#5791). Every real keyword line separated by semicolons starts with
// a keyword ("Flying; trample; rampage 4", "First strike; banding"),
// but a sentence can use them to list choices, keywords among them,
// and stop without a full stop: Built Bear's "1 point each → Flash;
// deathtouch; reach; vigilance; or ward {2}" would otherwise count
// deathtouch, reach and vigilance the card does not have. Its first
// part is not a keyword, so it is a sentence. A semicolon line that
// starts with a keyword the engine does not enforce ("Bushido 2;
// flying" — no such card is printed) counts nothing, which errs weaker.
func isSentenceLine(line string, parts []string) bool {
	if len(parts) == 0 {
		return false
	}
	if !strings.HasSuffix(strings.TrimSpace(line), ".") && !strings.ContainsRune(line, ';') {
		return false
	}
	_, ok := game.CanonicalKeywords(parts[0])
	return !ok
}

// oracleTexts returns every oracle text a printing carries: the
// top-level one, then one per face. Scryfall fills exactly one of
// those in — a single-faced card has top-level text and no faces, a
// transform / modal card has null at the top level and text on each
// face — so the union is the whole of the card's printed rules
// without the caller having to know which shape it got.
// ownNames is the card's own names: its name and each face's.
func ownNames(c cards.Card) []string {
	out := make([]string, 0, len(c.CardFaces))
	out = append(out, c.Name)
	for _, f := range c.CardFaces {
		out = append(out, f.Name)
	}
	return out
}

func oracleTexts(c cards.Card) []string {
	out := make([]string, 0, len(c.CardFaces))
	out = append(out, c.OracleText)
	for _, f := range c.CardFaces {
		out = append(out, f.OracleText)
	}
	return out
}

// nonNumericStat reports whether a printed power / toughness string is
// present but not a number ("*", "1+*", "?", "X"), which the parse
// turns into a stand-in 0. An empty string is a card with no such
// stat, not a variable one.
func nonNumericStat(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	_, err := strconv.Atoi(s)
	return err != nil
}

// variableToughness answers game.Card.VariableToughness for one set of
// printed values: "the engine has no number for this toughness, and
// the 0 it parsed is a stand-in".
//
// Two ways that happens, and the second is #691's safety net:
//
//   - the string is present and is not a number ("*", "1+*", "?") —
//     nonNumericStat's case, and the whole of #683;
//   - the string is ABSENT on a card or face whose type line says
//     creature. Every creature has a printed toughness, so a missing
//     one is a record the engine cannot read rather than a printed 0,
//     and the 0 this importer writes must not be taken for one.
//
// The second matters because the toughness state-based action now
// kills a printed 0/0 that carries a printing (Card.ToughnessIsKnown
// branch 5). Without this line a Scryfall record that omits a creature
// face's power and toughness — a layout nobody has taught the dump
// reader about yet — would put that creature into the graveyard the
// moment it landed. Flagging it keeps the pre-#683 posture instead:
// the skip covers it, and it lives as a 0/0 nothing can kill, which is
// the failure that can be seen and reported.
//
// A card with no toughness at all and no creature type — every land,
// instant, sorcery and artifact — is not flagged, as before. Nor is a
// JOINED type line ("Creature — Human Wizard // Legendary Planeswalker
// — Jace"): Scryfall leaves the top-level toughness of a multi-face
// printing empty on purpose, the number lives on the face, and
// SetFace(0) overwrites this flag from there anyway.
func variableToughness(typeLine, toughness string) bool {
	if strings.TrimSpace(toughness) != "" {
		return nonNumericStat(toughness)
	}
	if strings.Contains(typeLine, "//") {
		return false
	}
	return strings.Contains(strings.ToLower(typeLine), "creature")
}

// PrintedVariableToughness returns the game.PrintedVariableToughness
// lookup over idx: the answer toGameCard and printedFaces stamp,
// recomputed for a printing by its Scryfall ID. Restoring a game
// written before #683 uses it to backfill Card.VariableToughness (see
// game/snapshot_backfill.go). Faces are reported only for a printing
// with two or more, as printedFaces builds them. Nil for a nil index.
func PrintedVariableToughness(idx *cards.Index) func(scryfallID string) (top bool, faces []bool, ok bool) {
	if idx == nil {
		return nil
	}
	return func(scryfallID string) (bool, []bool, bool) {
		id, err := uuid.Parse(scryfallID)
		if err != nil {
			return false, nil, false
		}
		c, ok := idx.Get(id)
		if !ok {
			return false, nil, false
		}
		var faces []bool
		if len(c.CardFaces) >= 2 {
			faces = make([]bool, len(c.CardFaces))
			for i, f := range c.CardFaces {
				faces[i] = variableToughness(f.TypeLine, f.Toughness)
			}
		}
		return variableToughness(c.TypeLine, c.Toughness), faces, true
	}
}

func toGameCard(c cards.Card, isCommander bool) game.Card {
	// Parse Scryfall's printed power/toughness strings to ints.
	// Non-numeric values ("*", "1+*", "?", empty) parse to zero —
	// good enough for the combat-damage auto-resolve, and the
	// sandbox lets players manually adjust life for the exotic cases.
	power, _ := strconv.Atoi(strings.TrimSpace(c.Power))
	toughness, _ := strconv.Atoi(strings.TrimSpace(c.Toughness))
	out := game.Card{
		InstanceID: uuid.New(),
		Name:       c.Name,
		ScryfallID: c.ID.String(),
		OracleID:   c.OracleID.String(),
		TypeLine:   c.TypeLine,
		Power:      power,
		Toughness:  toughness,
		// CR 313.6, 313.7 (ADR 0232): a vanguard's printed modifiers.
		HandModifier: printedModifier(c.HandModifier),
		LifeModifier: printedModifier(c.LifeModifier),
		// #683: the toughness SBA keeps skipping a `*` creature's
		// stand-in 0 after it loses its last counter, where a
		// printed 0/0 dies.
		VariableToughness: variableToughness(c.TypeLine, c.Toughness),
		// CR 306.5b — printed starting loyalty. The engine turns
		// this into loyalty counters on battlefield entry; without
		// it the 704.5i SBA eats the walker on the next priority
		// boundary (issue #274).
		StartingLoyalty: printedLoyalty(c),
		// CR 310.4 — printed defense. Same road as starting loyalty
		// and for the same reason: without it a battle enters with
		// zero defense counters and the 704.5v/w SBA sweeps it before
		// anybody can attack it. Top-level only for the day a
		// single-faced battle is printed; every battle in the game
		// today carries its number on the front FACE, which
		// SetFace(0) materialises a few lines below.
		StartingDefense: printedDefense(c),
		// CR 702 — printed keyword abilities. The engine's combat
		// and cast-timing gates read these through
		// game.HasKeyword; before they were carried here they
		// existed only for catalog cards (#317 / #319 / #320).
		Keywords: printedKeywords(c),
		// Does the engine have a generic path for what this card
		// prints, or does it need a hand-written Spec? Answered here
		// because this is the last place the Scryfall record is in
		// scope — game.Card carries no oracle text. See
		// game.NeedsCatalogEffect; the catalog half of the join
		// happens in game.Unimplemented.
		NeedsEffect: game.NeedsCatalogEffect(c.TypeLine, oracleTexts(c)...),
		// #2258: whether the printed text has a mana ability, so the
		// view can say a permanent the engine does not run may make mana.
		PrintsManaAbility: game.PrintsManaText(c.TypeLine, oracleTexts(c)...),
		// #3860: and whether it has an activated ability with {T} in its
		// cost, for Magewright's Stone's "creature that has an activated
		// ability with {T}" on a creature the catalog does not run.
		PrintsTapAbility: game.PrintsTapAbilityText(c.TypeLine, oracleTexts(c)...),
		// #3943: and whether it has a mana ability as CR 605.1 defines
		// one, for Moonsilver Key's "an artifact card with a mana
		// ability". SetFace(0) below narrows a multi-faced card to its
		// front face, which is the card in a library (CR 712.8a).
		ManaAbilityText: game.PrintedFactOf(game.ManaAbilityInText(c.TypeLine, oracleTexts(c)...)),
		// #5688: whether the printed text has the warp keyword, for Blade
		// of the Swarm's "target exiled card with warp" on a card the
		// catalog does not run.
		WarpText: game.PrintedFactOf(game.WarpInText(oracleTexts(c)...)),
		// S82: whether the printed text has the flashback keyword, for
		// "a card with flashback or disturb" (Phantom Carriage) on a card
		// the catalog does not run.
		FlashbackText: game.PrintedFactOf(game.FlashbackInText(oracleTexts(c)...)),
		// S82 GAP7 f147: whether the printed rules text uses the word
		// artifact or Contraption, for Kindly Cognician's "spells that
		// refer to artifacts or Contraptions in their rules text".
		ArtifactTextRef: game.PrintedFactOf(game.ArtifactTextRefInText(ownNames(c), oracleTexts(c)...)),
		// #4464: whether the printed text is empty, for "a creature card
		// with no abilities" (Fang-Druid Summoner, Rise from the Wreck).
		NoAbilitiesText: game.PrintedFactOf(game.NoAbilitiesInText(oracleTexts(c)...)),
		// S82 GAP6: whether every printed ability is a keyword, for TL;DR's
		// "if it has any abilities other than keywords".
		KeywordsOnlyText: game.PrintedFactOf(game.KeywordsOnlyInText(oracleTexts(c)...)),
		ManaCost:         c.ManaCost,
		ProducedMana:     append([]string(nil), c.ProducedMana...),
		Colors:           append([]string(nil), c.Colors...),
		// CR 903.4 Commander colour identity. Already parsed off
		// the Scryfall record and already trusted by
		// deck/validate.go; issue #276 was that it had no path onto
		// game.Card, so commanderIdentityFor fell back to the
		// printed mana cost — empty for a double-faced commander,
		// whose cost Scryfall puts on card_faces[0].
		ColorIdentity: append([]string(nil), commanderColorIdentity(c)...),
		IsCommander:   isCommander,
		// ADR 0034 — the printing's layout and its printed faces.
		// Layout decides what "choose a face" MEANS at announce time
		// (modal DFC: either half; transform: front only), and Faces
		// carries the per-face cost / type / colours that Scryfall
		// leaves null at the TOP level for exactly those layouts.
		Layout: c.Layout,
		Faces:  printedFaces(c),
		// ADR 0145: a meld card carries its pair's combined back face,
		// which the meld ability turns the two cards into.
		Meld: printedMeld(c),
		// ADR 0207: the Astrotorium back, which seats the card in its
		// owner's Attraction deck and sends it to the junkyard (CR
		// 717.6), and the printing's lit numbers (CR 717.1).
		AstrotoriumBack:  PrintsAttraction(c),
		AttractionLights: append([]int(nil), c.AttractionLights...),
		// S82 seam S7-10: the printing's physical facts.
		Printed: printedFacts(c),
		// The Contraption back, which seats the card in its owner's
		// Contraption deck and sends it to the scrapheap.
		ContraptionBack: PrintsContraption(c),
	}
	// Materialise face 0. For the ~33,000 single-faced oracle IDs
	// this is a no-op and every field above stands as written; for a
	// multi-face card it OVERWRITES Name / TypeLine / ManaCost /
	// Colors / Power / Toughness / StartingLoyalty / StartingDefense
	// with the front face's — which is the point, because the top-level values it
	// replaces are the ones that were null ("" cost ⇒ a free spell)
	// or joined ("Sorcery // Land" ⇒ a sorcery that passed IsLand()
	// and skipped the cost gate entirely, #289).
	//
	// ADR 0103: a SPLIT card is then shown as both halves combined
	// (CR 709.4) — its two names, both costs, both colours — which is
	// what it is everywhere but the stack and the battlefield.
	out.SettleImported()
	return out
}

// printedFacts is the printing's physical facts for game.Card.Printed
// (S82 seam S7-10): its set, collector number, rarity, artist, border,
// security stamp, watermark, frame and flavor text, as Scryfall records
// them. nil when the record carries none of them.
func printedFacts(c cards.Card) *game.PrintedFacts {
	p := &game.PrintedFacts{
		SetCode:         c.SetCode,
		SetName:         c.SetName,
		CollectorNumber: c.CollectorNo,
		ReleasedAt:      c.ReleasedAt,
		Rarity:          c.Rarity,
		Artist:          c.Artist,
		BorderColor:     c.BorderColor,
		SecurityStamp:   c.SecurityStamp,
		Watermark:       c.Watermark,
		FlavorText:      c.FlavorText,
		FrameEffects:    append([]string(nil), c.FrameEffects...),
		PromoTypes:      append([]string(nil), c.PromoTypes...),
		Promo:           c.Promo,
		FullArt:         c.FullArt,
		Foil:            c.Foil,
		Decorated:       c.Decorated(),
		ReminderText:    game.ReminderTextIn(oracleTexts(c)...),
		IllustrationID:  c.PrintedIllustrationID(),
		OriginalSet:     c.OriginalSetCode,
		PrintingSets:    c.PrintingSets,
	}
	// S82 seam S7-31: the artwork's Scryfall Tagger tags, when the
	// checked-in file knows them (owner answer Q15).
	p.ArtTags, p.ArtTagged = cards.ArtTagsOf(p.IllustrationID)
	p.FaceArt = printedFaceArt(c)
	if p.Empty() {
		return nil
	}
	return p
}

// printedFaceArt is each face's artwork and its Tagger tags (S82 seam
// S8-22), indexed like the game card's Faces, for a card whose faces carry
// their own illustration_id (modal and transforming double-faced cards);
// nil for every other card, which has one artwork for the whole card.
func printedFaceArt(c cards.Card) []game.FaceArtFacts {
	own := false
	for _, f := range c.CardFaces {
		if f.IllustrationID != "" {
			own = true
			break
		}
	}
	if !own {
		return nil
	}
	out := make([]game.FaceArtFacts, len(c.CardFaces))
	for i, f := range c.CardFaces {
		out[i].IllustrationID = f.IllustrationID
		out[i].ArtTags, out[i].ArtTagged = cards.ArtTagsOf(f.IllustrationID)
	}
	return out
}

// printedMeld is a meld card's game.MeldPrint (CR 712.4, ADR 0145):
// the combined back face its pair forms, read off the back face's own
// Scryfall record (cards.Card.MeldResult, attached by the index). nil
// for every other card, for the back face's own record, and for a meld
// card whose back face the index does not hold — that card plays as
// itself and its meld ability, finding no pair, does nothing.
func printedMeld(c cards.Card) *game.MeldPrint {
	if c.MeldResult == nil || c.IsMeldBackFace() {
		return nil
	}
	r := *c.MeldResult
	power, _ := strconv.Atoi(strings.TrimSpace(r.Power))
	toughness, _ := strconv.Atoi(strings.TrimSpace(r.Toughness))
	return &game.MeldPrint{
		ResultOracleID:   r.OracleID.String(),
		ResultScryfallID: r.ID.String(),
		Result: game.Face{
			Name:              r.Name,
			TypeLine:          r.TypeLine,
			Colors:            append([]string(nil), r.Colors...),
			Power:             power,
			Toughness:         toughness,
			VariableToughness: variableToughness(r.TypeLine, r.Toughness),
			StartingLoyalty:   printedLoyalty(r),
			StartingDefense:   printedDefense(r),
			OracleText:        r.OracleText,
			Keywords:          printedKeywords(r),
		},
		ResultNeedsEffect:  game.NeedsCatalogEffect(r.TypeLine, oracleTexts(r)...),
		ResultProducedMana: append([]string(nil), r.ProducedMana...),
	}
}

// printedFaces builds the engine's face list from Scryfall's
// card_faces array. Returns nil for a single-faced printing, which
// leaves Card.Faces nil and SetFace a no-op — the entire
// single-faced world is untouched by this change.
//
// A one-element card_faces array is treated as single-faced too.
// Scryfall does not ship those today, but a face list that cannot
// offer a choice is indistinguishable from no face list, and nil is
// the cheaper representation of the same fact.
func printedFaces(c cards.Card) []game.Face {
	// CR 718 (#5656): a prototype card is one Scryfall face whose inset
	// (a second mana cost, power and toughness) is only in its oracle
	// text. The engine keeps the inset as a second face
	// (game/prototype.go), built here from the printed card.
	if c.Layout == game.LayoutPrototype && len(c.CardFaces) < 2 {
		power, _ := strconv.Atoi(strings.TrimSpace(c.Power))
		toughness, _ := strconv.Atoi(strings.TrimSpace(c.Toughness))
		return game.PrototypeFaces(game.Face{
			Name:              c.Name,
			TypeLine:          c.TypeLine,
			ManaCost:          c.ManaCost,
			Colors:            append([]string(nil), c.Colors...),
			Power:             power,
			Toughness:         toughness,
			VariableToughness: variableToughness(c.TypeLine, c.Toughness),
			OracleText:        c.OracleText,
		})
	}
	if len(c.CardFaces) < 2 {
		return nil
	}
	out := make([]game.Face, 0, len(c.CardFaces))
	perFace := game.FaceKeywordsApply(c.Layout)
	for i, f := range c.CardFaces {
		// Same posture as the top-level parse: non-numeric printed
		// values ("*", "1+*", "X") land as zero and stay a manual
		// sandbox case.
		power, _ := strconv.Atoi(strings.TrimSpace(f.Power))
		toughness, _ := strconv.Atoi(strings.TrimSpace(f.Toughness))
		loyalty, _ := strconv.Atoi(strings.TrimSpace(f.Loyalty))
		defense, _ := strconv.Atoi(strings.TrimSpace(f.Defense))
		out = append(out, game.Face{
			Name:              f.Name,
			TypeLine:          f.TypeLine,
			ManaCost:          f.ManaCost,
			Colors:            faceColors(f),
			Power:             power,
			Toughness:         toughness,
			VariableToughness: variableToughness(f.TypeLine, f.Toughness),
			StartingLoyalty:   loyalty,
			StartingDefense:   defense,
			OracleText:        f.OracleText,
		})
		// ADR 0107 §4: a double-faced card's faces each carry their own
		// keywords, which SetFace puts on the card as the face turns up.
		if perFace {
			out[i].Keywords = printedKeywordsForFace(c, i)
		}
	}
	return out
}

// faceColors resolves one face's colours. The order matters, because
// the two Scryfall multi-face shapes populate different fields:
//
//	transform / modal_dfc  `colors` is populated per face.
//	adventure / split      `colors` is null per face; the face's
//	                       mana cost is the only signal.
//	transform BACK faces   have no mana cost at all, and Scryfall
//	                       expresses their colour as CR 105.2c's
//	                       colour indicator — Jace, Telepath Unbound
//	                       is blue by indicator and by nothing else.
//
// So: colors, then color_indicator, then derive from the cost.
// Returns nil rather than an empty slice for a genuinely colourless
// face, because game.Card reads a nil Colors as "not stamped" and
// falls back to the cost — which for a colourless face yields nil
// again, so the two agree.
//
// A DEVOID face is the exception to the cost fallback (#2152, CR
// 702.114a): Scryfall's empty `colors` is the truth there, and
// deriving from the pips would stamp the very colours devoid removes —
// Drowner of Truth's front face would come out green-blue, and a
// stamped colour list wins over the keyword in the engine (game's
// devoid.go says why). So a face that prints devoid gets nil, and the
// engine's own rule makes it colourless.
func faceColors(f cards.CardFace) []string {
	if len(f.Colors) > 0 {
		return append([]string(nil), f.Colors...)
	}
	if len(f.ColorIndicator) > 0 {
		return append([]string(nil), f.ColorIndicator...)
	}
	if keywordLineCounts(f.OracleText)[game.KeywordDevoid] > 0 {
		return nil
	}
	return game.ColorsInManaCost(f.ManaCost)
}

// parsePrintingID reads a Scryfall printing id off an importer's JSON.
// An empty or malformed value is uuid.Nil: a deck whose source sends
// junk loses its picture choice, never the import (ADR 0192 §2).
func parsePrintingID(s string) uuid.UUID {
	id, err := uuid.Parse(strings.TrimSpace(s))
	if err != nil {
		return uuid.Nil
	}
	return id
}

// printedModifier parses a vanguard's printed hand or life modifier
// ("+1", "-3", "+0"; CR 313.6, 313.7). Anything else, empty included,
// is 0.
func printedModifier(s string) int {
	n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(s), "+"))
	if err != nil {
		return 0
	}
	return n
}
