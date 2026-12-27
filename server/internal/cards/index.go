// Package cards provides the card-metadata layer: a read-only index
// loaded from the Scryfall default-cards bulk dump, plus a disk-
// backed lazy image cache that serves card images via Scryfall's CDN.
//
// The bulk dump lives at $CMDCTRL_DATA_DIR/scryfall/default-cards.json
// and is refreshed weekly by scripts/scryfall-refresh.sh. The file is
// streamed on load (it's ~450MB uncompressed) and only the fields the
// server cares about are kept in memory.
package cards

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Card is the trimmed subset of Scryfall's card record we keep
// in-memory. The S04 set (name + image URIs) grew in S05 to include
// the fields needed for deck validation: type_line, color_identity,
// oracle_text, and the Commander entry from the legalities map.
// Full rules-engine fields (mana cost breakdown, loyalty, power/
// toughness parsing) arrive with the S13+ engine work.
type Card struct {
	ID uuid.UUID `json:"id"`
	// OracleID is the Scryfall oracle-level card identity, stable
	// across printings of the same card (e.g. every printing of
	// Lightning Bolt shares one oracle_id). Used by the S14+ card-
	// effect catalog as the spec key, so a deck importing a set-
	// specific printing still matches the catalog entry. Added in
	// S14 sub-PR 4.
	OracleID uuid.UUID `json:"oracle_id"`
	Name     string    `json:"name"`
	// FlavorName is the alternate title printed on a reskinned card.
	// It is an import alias; Name and OracleID remain the rules identity.
	FlavorName string `json:"flavor_name,omitempty"`
	SetCode    string `json:"set"`
	// SetName is the set's display name ("Marvel's Spider-Man"), Scryfall's
	// set_name. Carried for the public catalogue's set filter (#4790); Load
	// interns it, since a set's name repeats on every one of its printings.
	// Omitted on the wire when empty.
	SetName     string `json:"set_name,omitempty"`
	SetType     string `json:"set_type"`
	CollectorNo string `json:"collector_number"`
	Lang        string `json:"lang"`
	// Layout is Scryfall's printing layout: "normal", "split",
	// "transform", "token", "art_series", "double_faced_token", etc.
	// Carried because the byName index has to demote token /
	// art-series records when they collide with a real printing.
	Layout string `json:"layout"`
	// TypeLine is Scryfall's typeline, e.g. "Legendary Creature — Human
	// Wizard". Used by deck validation to identify commanders and by
	// the UI to group cards.
	TypeLine string `json:"type_line"`
	// ColorIdentity is the WUBRG letters in this card's color identity.
	// Invariant: values are uppercase single-character strings from
	// the set {"W","U","B","R","G"}. Used to enforce commander color-
	// identity rules.
	ColorIdentity []string `json:"color_identity"`
	// OracleText is Scryfall's up-to-date reminder text. Carried for
	// the client's card-detail panel; the parser also sniffs it for
	// partner / companion clauses so decks using those mechanics can
	// be rejected as unsupported rather than silently accepted.
	OracleText string `json:"oracle_text"`
	// Legalities maps format name → status ("legal", "not_legal",
	// "banned", "restricted"). The only key we use at S05 is
	// "commander"; everything else is carried through as-is for
	// future features.
	Legalities map[string]string `json:"legalities"`
	// GameChanger is Scryfall's game_changer flag: the card is on the
	// Commander format's Game Changers list. Read by the catalog card pool
	// ("a game changer at random", S82 GAP8 seam S8-03, #6479).
	GameChanger bool `json:"game_changer"`
	// ImageURIs is Scryfall's multi-size image map. Keys we care
	// about: "small", "normal", "large", "png", "art_crop",
	// "border_crop". The server picks based on Cache.DefaultSize.
	ImageURIs map[string]string `json:"image_uris"`
	// CardFaces is populated for double-faced / split cards. The
	// front face's image_uris is what we surface for now; handling
	// flip state is a UI concern. The face-level oracle_text lets
	// the parser sniff "Partner" on either half of a partner pair.
	CardFaces []CardFace `json:"card_faces"`
	// Power and Toughness are Scryfall's printed values. Strings,
	// not ints, because creatures like Mortivore use "*" (variable).
	// Empty for non-creatures. Carried for combat-damage resolution
	// (S08); the deck importer parses them to ints when stamping
	// game.Card. Added in S08.
	Power     string `json:"power"`
	Toughness string `json:"toughness"`
	// HandModifier and LifeModifier are a vanguard card's printed hand
	// and life modifiers ("+1", "-3", "+0"; CR 313.6, 313.7), empty on
	// every other card. The deck importer parses them to ints when
	// stamping game.Card (S82 seam S7-20, ADR 0232).
	HandModifier string `json:"hand_modifier,omitempty"`
	LifeModifier string `json:"life_modifier,omitempty"`
	// Loyalty is Scryfall's printed starting loyalty for a
	// planeswalker, as a string for the same reason Power is —
	// some walkers print "X" (Nicol Bolas, the Ravager's back face
	// prints a number; a handful of designs do not). Empty for
	// every non-planeswalker. The deck importer parses it to an int
	// when stamping game.Card.StartingLoyalty, which the engine
	// turns into loyalty counters on battlefield entry (CR 306.5b).
	//
	// Carried here — rather than only in the effect catalog — so
	// that planeswalkers outside the opt-in catalog are playable.
	// See issue #274. Added in the #274 fix.
	Loyalty string `json:"loyalty"`
	// Defense is Scryfall's printed defense for a battle (CR 310.4),
	// a string for the same reason Loyalty is. Empty for every
	// non-battle — and, in practice, empty at the TOP LEVEL for
	// every battle too, because every printed battle is a
	// `transform` card and Scryfall puts the number on the front
	// FACE. See CardFace.Defense; this field exists for the day a
	// single-faced battle is printed.
	//
	// Carried here — rather than only in the effect catalog — for
	// the same reason Loyalty is: without it, a battle outside the
	// opt-in catalog enters with zero defense counters and the
	// CR 704.5v/w state-based action sweeps it into the graveyard
	// before anyone can attack it. That is #274 one card type over.
	// Added in S27.
	Defense string `json:"defense"`
	// ManaCost is the printed casting cost as Scryfall returns it —
	// e.g. "{1}{R}", "{W/U}", "{X}{B}{B}", "{2}{W}{W}". Empty for
	// lands and for cards without a mana cost (e.g. Pact of Negation
	// alternative-cost printings carry their cost in oracle_text).
	// S15 sub-PR 3 parses this at cast time into a ParsedCost for
	// the optional strict-mode validator. Added in S15 sub-PR 1.
	ManaCost string `json:"mana_cost"`
	// ProducedMana is Scryfall's list of colors a permanent can
	// produce via any mana ability. Entries are uppercase single-
	// character mana letters ("W", "U", "B", "R", "G", "C"). A
	// colorless rock like Sol Ring has ["C"]; Birds of Paradise has
	// ["B", "G", "R", "U", "W"]; non-producers have nil / empty.
	// S15's auto-tapper uses this to narrow the candidate set when
	// solving a cost; basic lands get a synthetic ability derived
	// from their TypeLine instead. Added in S15 sub-PR 1.
	ProducedMana []string `json:"produced_mana"`
	// Keywords is Scryfall's list of the keyword abilities printed
	// on this card — "Flying", "First strike", "Flash", and the
	// hundreds of set-specific mechanics ("Prepared", "Waterbend")
	// alongside them. Capitalisation is Scryfall's; the deck
	// importer lowercases and filters to the keywords the engine
	// actually enforces before stamping game.Card.Keywords.
	//
	// Only keywords the card ITSELF has, never ones it grants:
	// Serra's Blessing ("Creatures you control have vigilance")
	// ships an empty array, and Lightning Greaves lists "Equip"
	// but not the haste and shroud it hands out. That is what
	// makes the field safe to read as printed characteristics.
	//
	// For a multi-faced card the array is the UNION over every
	// face — Aang, Swift Savior // Aang and La, Ocean's Fury lists
	// the front face's flash and flying next to the back face's
	// reach and trample, and the faces carry no keyword arrays of
	// their own to disambiguate. deck.printedKeywords narrows the
	// union against the front face's oracle text.
	//
	// Carried here — rather than only in the effect catalog — so
	// that the ~7,500 cards with a combat keyword and no catalog
	// entry stop having inert keywords. See issues #317 / #319 /
	// #320, and #274 / PR #285 for the same fix applied to printed
	// loyalty.
	Keywords []string `json:"keywords"`
	// Colors is Scryfall's computed color list for the card —
	// uppercase single letters from {"W","U","B","R","G"} — which
	// already accounts for color indicators, Devoid, and hybrid
	// symbols. Empty for colorless. S20 targeting predicates
	// ("non-black creature") read this via game.Card.Colors. Added
	// in S20 sub-PR 1.
	Colors []string `json:"colors"`
	// BorderColor is Scryfall's printed border colour — "black",
	// "white", "silver", "gold", "borderless". Every ordinary
	// tournament-legal printing is "black"; the others mark
	// Collectors'-Edition / World-Championship reprints and Un-set
	// cards. Carried so the token-art pool (ADR 0078 decision 3a) can
	// exclude the 106 non-black-bordered token records without a
	// second field lookup elsewhere. Added in ADR 0078.
	BorderColor string `json:"border_color"`
	// Artist is the illustrator's name as Scryfall prints it. Carried
	// so the client can credit the artist on a surface that shows only
	// the art crop (Scryfall's art_crop drops the artist line; their
	// image guidelines ask that it not be removed from view, #2982).
	// It rides GET /cards/{id}, which the client already fetches, and
	// deliberately NOT the per-frame CardView. Empty for the few
	// records that print none; omitted on the wire then.
	Artist string `json:"artist,omitempty"`
	// MultiverseIDs are Gatherer's ids for this printing, one per
	// printed face of a double-faced card (front first). The client
	// builds the "Rulings" link from them (#3831): Wizards' Gatherer is
	// the official source of a card's rulings. Many printings have none
	// (Universes Beyond, newer sets, tokens), and the client then links
	// the Scryfall card page instead. Omitted on the wire when empty.
	MultiverseIDs []int `json:"multiverse_ids,omitempty"`
	// AttractionLights are the numbers lit up on this printing of an
	// Attraction (CR 717.1), Scryfall's attraction_lights. Printing
	// data, like the picture, but read by the rules: the deck's chosen
	// printing decides which results visit it (ADR 0207 §3). Empty on
	// every other card; omitted on the wire then.
	AttractionLights []int `json:"attraction_lights,omitempty"`
	// The next six fields describe HOW a printing looks, not what the
	// card is. They exist for one reader, printingRank, which decides
	// which printing stands for a card name when a deck names none
	// (ADR 0192 §1). Nothing in the rules reads them. All omitted on
	// the wire when empty.
	//
	// ReleasedAt is Scryfall's "YYYY-MM-DD" release date, which sorts
	// as a string.
	ReleasedAt string `json:"released_at,omitempty"`
	// Promo, FullArt, Digital and Oversized are Scryfall's flags of
	// the same names.
	Promo     bool `json:"promo,omitempty"`
	FullArt   bool `json:"full_art,omitempty"`
	Digital   bool `json:"digital,omitempty"`
	Oversized bool `json:"oversized,omitempty"`
	// OriginalSetCode and PrintingSets are derived by Load from every
	// printing of the same oracle ID, never read from the record (S82 gap7
	// f164): the set of the card's earliest printing, and how many different
	// sets it was printed in (English printings of paper sets). They answer
	// "originally printed in" and "printed in at least N different releases".
	// Zero on a card built by hand and on a record the dump holds only once.
	OriginalSetCode string `json:"-"`
	PrintingSets    int    `json:"-"`
	// PrintedInSets is the codes of those different sets, sorted (S82 GAP8
	// g012, #6479): "a card from the <set> expansion" is a card printed in
	// it, a reprint included. Shared by every printing of the oracle ID;
	// never mutated.
	PrintedInSets []string `json:"-"`
	// Foil is set by deck.Resolve, never read from the record (Scryfall's
	// own "foil" key says only that a printing exists in foil): the deck
	// entry this copy came from carries the foil mark (S8-39, owner answer
	// Q21 c). False on every index record.
	Foil bool `json:"-"`
	// FrameEffects is Scryfall's frame_effects list ("showcase",
	// "extendedart", "legendary", ...).
	FrameEffects []string `json:"frame_effects,omitempty"`
	// Frame is Scryfall's frame edition ("1993", "1997", "2003", "2015",
	// "future"). Read by Load's decorated pass (S82 Q26): a printing whose
	// frame is older than its set's usual one has an alternate frame.
	// Omitted on the wire when empty.
	Frame string `json:"frame,omitempty"`
	// AlternateFrame and AlternateArt are derived by Load from every
	// printing, never read from the record (S82 gap9 Q26, Topdeck the
	// Halls' "decorated"): the printing has an alternate frame (a showcase,
	// extended-art or inverted frame effect, a borderless border, full art,
	// or a frame older than its set's usual frame) or an alternate art (its
	// illustration is not the card's first printing's). See decorated.go.
	AlternateFrame bool `json:"-"`
	AlternateArt   bool `json:"-"`
	// Rarity, Booster and PromoTypes are Scryfall's rarity ("common",
	// "uncommon", "rare", "mythic", "special", "bonus"), its booster flag
	// (this printing is found in the set's boosters) and its promo_types
	// list ("boosterfun", "prerelease", ...). Printing data read by
	// internal/draftpacks, which builds a booster pack for a set (ADR
	// 0222 §4, #5437), and Rarity by one companion condition, Lutri,
	// Pauper Otter's expansion-symbol colours (internal/deck, S82
	// #6479). Nothing in the game rules reads them. All omitted on the
	// wire when empty.
	Rarity     string   `json:"rarity,omitempty"`
	Booster    bool     `json:"booster,omitempty"`
	PromoTypes []string `json:"promo_types,omitempty"`
	// Watermark, SecurityStamp and FlavorText are Scryfall's fields of
	// the same names: the printing's watermark ("leagueofdastardlydoom"),
	// its security stamp ("oval", "triangle", "acorn", ...) and its flavor
	// text. Printing data the deck importer stamps on game.Card.Printed
	// (S82 seam S7-10) for the Un and playtest cards that read it. All
	// omitted on the wire when empty.
	Watermark     string `json:"watermark,omitempty"`
	SecurityStamp string `json:"security_stamp,omitempty"`
	FlavorText    string `json:"flavor_text,omitempty"`
	// IllustrationID is Scryfall's illustration_id: the artwork, shared by
	// every printing that reuses it. The deck importer looks it up in the
	// checked-in Scryfall Tagger file (art_tags.json) and stamps the
	// art's tags on game.Card.Printed (S82 seam S7-31) for the Un cards
	// that ask what a card's art shows. Omitted on the wire when empty.
	IllustrationID string `json:"illustration_id,omitempty"`
	// AllParts is Scryfall's all_parts list, KEPT ONLY for its meld
	// entries (component "meld_part" / "meld_result"): Load drops every
	// other related card (tokens, combo pieces) as it decodes, so the
	// index pays nothing for the thousands of cards that list a token.
	// ADR 0145.
	AllParts []RelatedCard `json:"all_parts,omitempty"`
	// MeldResult is the combined back face's own record for a meld card
	// (CR 712.4): the printing its meld_result part names, attached by
	// Load (and Put) once both are indexed. nil for every other card,
	// and for the back face's own record. Not part of the dump — the
	// deck importer reads it to stamp game.Card.Meld. ADR 0145.
	MeldResult *Card `json:"-"`
	// TokenParts are the related tokens Scryfall's all_parts lists for the
	// card (component "token": the tokens its text can create), taken off
	// all_parts as Load decodes it and joined over every printing of the
	// oracle ID, since one printing's list can miss a token another's has
	// (S82 GAP10 seam S10-11, #6479). Shared by every printing of the
	// oracle ID; never mutated. Never on the wire.
	TokenParts []RelatedCard `json:"-"`
}

// RelatedCard is one entry of Scryfall's all_parts list.
type RelatedCard struct {
	ID        uuid.UUID `json:"id"`
	Component string    `json:"component"`
	Name      string    `json:"name"`
}

// tokenParts keeps the token entries of an all_parts list, nil for none.
func tokenParts(parts []RelatedCard) []RelatedCard {
	var out []RelatedCard
	for _, p := range parts {
		if p.Component == "token" {
			out = append(out, p)
		}
	}
	return out
}

// LayoutMeld is Scryfall's layout for a meld card and for the combined
// back face's own record.
const LayoutMeld = "meld"

// meldParts keeps the meld entries of an all_parts list, nil for none.
func meldParts(parts []RelatedCard) []RelatedCard {
	var out []RelatedCard
	for _, p := range parts {
		if p.Component == "meld_part" || p.Component == "meld_result" {
			out = append(out, p)
		}
	}
	return out
}

// MeldResultPart returns the meld_result entry of a meld card's parts,
// and whether c is a FRONT (a meld card a deck can hold) rather than the
// combined back face's own record.
func (c Card) MeldResultPart() (RelatedCard, bool) {
	if c.Layout != LayoutMeld {
		return RelatedCard{}, false
	}
	for _, p := range c.AllParts {
		if p.Component == "meld_result" {
			return p, true
		}
	}
	return RelatedCard{}, false
}

// IsMeldBackFace reports whether c is the combined back face of a meld
// pair (Urza, Planeswalker; Brisela, Voice of Nightmares) — a record
// Scryfall ships as a card, but which is only ever the two halves of a
// melded permanent and never a card in a deck (CR 712.4b).
func (c Card) IsMeldBackFace() bool {
	p, ok := c.MeldResultPart()
	return ok && (p.ID == c.ID || normalizeName(p.Name) == normalizeName(c.Name))
}

// attachMeldResult points a meld FRONT at its back face's record when
// lookup finds it. A back face's own record, and any card that is not a
// meld card, is returned unchanged.
func attachMeldResult(c Card, lookup func(RelatedCard) (Card, bool)) Card {
	p, ok := c.MeldResultPart()
	if !ok || c.IsMeldBackFace() {
		return c
	}
	if r, found := lookup(p); found {
		r.MeldResult = nil
		c.MeldResult = &r
	}
	return c
}

// attachMeldResults runs attachMeldResult over every meld front in the
// three maps a Load builds, looking the back face up by printing ID and
// falling back to its name.
func attachMeldResults(byID map[uuid.UUID]Card, byName map[string]Card, byOracle map[uuid.UUID]Card) {
	lookup := func(p RelatedCard) (Card, bool) {
		if r, ok := byID[p.ID]; ok {
			return r, true
		}
		r, ok := byName[normalizeName(p.Name)]
		return r, ok && r.IsMeldBackFace()
	}
	for id, c := range byID {
		if c.Layout == LayoutMeld {
			byID[id] = attachMeldResult(c, lookup)
		}
	}
	for k, c := range byName {
		if c.Layout == LayoutMeld {
			byName[k] = attachMeldResult(c, lookup)
		}
	}
	for k, c := range byOracle {
		if c.Layout == LayoutMeld {
			byOracle[k] = attachMeldResult(c, lookup)
		}
	}
}

// CardFace is one printed side of a double-faced / split / flip
// card. Only the fields the server reads are mirrored from Scryfall's
// richer face schema.
type CardFace struct {
	// Artist is this face's illustrator; the two sides of a
	// double-faced card are often by different artists (#2982).
	Artist string `json:"artist,omitempty"`
	// OracleID and Layout are the face's own oracle_id and layout,
	// which Scryfall sets only on a reversible_card's faces (the
	// record's own are null and "reversible_card"). Read by Load's
	// soleReversibles pass (ADR 0034, #8282); empty on every other face
	// and then omitted on the wire. A string, not a uuid.UUID, so that
	// omitempty can drop it (no omitzero, #1492).
	OracleID   string            `json:"oracle_id,omitempty"`
	Layout     string            `json:"layout,omitempty"`
	Name       string            `json:"name"`
	FlavorName string            `json:"flavor_name,omitempty"`
	TypeLine   string            `json:"type_line"`
	OracleText string            `json:"oracle_text"`
	ImageURIs  map[string]string `json:"image_uris"`
	// Loyalty is the face's printed starting loyalty. Scryfall puts
	// power / toughness / loyalty on the FACE for double-faced
	// cards, leaving the top-level field empty — so without this a
	// transforming planeswalker (Nissa, Vastwood Seer // Sage
	// Animist) would resolve with no loyalty at all. The importer
	// falls back to the first face that prints one.
	Loyalty string `json:"loyalty"`

	// IllustrationID is this face's artwork (Scryfall puts it on the
	// faces, not the card, for double-faced layouts). S82 seam S7-31.
	IllustrationID string `json:"illustration_id,omitempty"`

	// Defense is the FACE's printed defense (CR 310.4). This is
	// where every printed battle's number actually lives: the
	// layout is `transform`, the top-level `defense` is null, and
	// the front face carries "6" / "5" / "4". Empty for every other
	// face. Added in S27.
	Defense string `json:"defense"`
	// ManaCost is the FACE's printed casting cost. This is the field
	// that was missing, and its absence is why every transform and
	// modal DFC imported for free: Scryfall sets the TOP-LEVEL
	// mana_cost to null on those layouts and puts the real cost here
	// (1,203 transform + 300 modal_dfc byName keys), while ParseCost
	// of the empty string succeeds and yields the zero cost. See
	// ADR 0034.
	ManaCost string `json:"mana_cost"`
	// Colors is the face's own colour list. Populated on
	// transform / modal_dfc faces and null on adventure / split
	// ones, which is why the importer resolves colours as
	// colors → color_indicator → derived-from-cost rather than
	// trusting any single field.
	Colors []string `json:"colors"`
	// ColorIndicator is CR 105.2c's coloured dot — the only colour
	// signal on a face that has no mana cost at all, which is every
	// transform back face (Jace, Telepath Unbound prints a blue dot
	// and no cost). Without it those faces read as colourless.
	ColorIndicator []string `json:"color_indicator"`
	// Power and Toughness are the face's printed stats, strings for
	// the same reason the top-level ones are ("*" on Mortivore-class
	// designs). Empty for non-creature faces.
	Power     string `json:"power"`
	Toughness string `json:"toughness"`
}

// Index is a read-only map from card UUID → Card, built at server
// start from the Scryfall bulk dump. Safe for concurrent reads.
//
// Zero-value Index is a valid "empty" index — Get always returns
// (Card{}, false). Useful when the dump file hasn't been downloaded
// yet on a fresh deployment; the server can still run, image
// lookups just 404.
type Index struct {
	mu   sync.RWMutex
	byID map[uuid.UUID]Card
	// byName resolves a case-insensitive card name to the best-match
	// Card for deck imports. Scryfall may ship multiple printings of
	// the same name (different sets); the bulk-dump load path keeps
	// the best-ranked one (printingRank, ADR 0192 §1) — the newest
	// printing from the most ordinary kind of set, not a Secret Lair
	// or promo reprint. A deck that names a printing gets that one
	// instead (FindPrintingOf). Split / double-faced cards are
	// indexed by both the full printed name ("Fire // Ice") and the
	// front-face name ("Fire") so common deck-list shorthand still
	// resolves.
	byName map[string]Card
	// byAlias keeps printing titles separate so they never shadow real names.
	byAlias map[string]Card
	// plainNames maps a byName or byAlias key with its accents folded
	// away to that key, for the names that have accents (#8762): a player
	// who types "Nazgul" means "Nazgûl".
	plainNames map[string]string
	// byOracle resolves an oracle_id — the printing-independent card
	// identity Scryfall issues once per card — to one representative
	// printing. The card-effect catalog is keyed by oracle_id
	// (docs/adding-cards.md), so this is the map that joins "what the engine
	// implements" to "what the card looks like".
	//
	// Which printing wins matters here in a way it does not for
	// byID: the entry is what gets rendered, so it must not be an
	// art-series or token placeholder. preferIncoming picks a
	// playable print over a junk one and then takes the last seen,
	// which in the bulk dump's ordering is the most recent printing.
	byOracle map[uuid.UUID]Card
	// bySetNo resolves a printing by its set code and collector number
	// (setNoKey) to its ID, so a text list's "(SNC) 213" finds the
	// printing it names (ADR 0192 §2).
	bySetNo map[string]uuid.UUID
	// tokenPool is the ADR 0078 decision 3a eligible pool: every
	// English, black-bordered, art-bearing "token" layout record,
	// minus the joke / minigame / memorabilia set types. Built once
	// per Load in the same pass that builds byID, so a caller doesn't
	// pay a second full scan to find it. internal/cards/tokenart
	// builds its identity buckets from a copy of this slice; nothing
	// in this package reads it otherwise.
	tokenPool []Card
	loaded    time.Time
	path      string
	// roles are the Tagger roles of each card by oracle_id, loaded by
	// LoadRoles from card-roles.json (ADR 0217 §7); rolesAt is when that
	// file was fetched. Both are nil/zero until a roles file is loaded.
	roles   map[uuid.UUID][]string
	rolesAt time.Time
	// sets is Scryfall's set list by lowercase code, loaded by LoadSets
	// from sets.json (#4790). Nil until a sets file is loaded.
	sets map[string]SetInfo
}

// tokenPoolExcludedSetTypes are the ADR 0078 decision 3a set types
// excluded from the token-art pool even though they carry
// `"layout":"token"` — joke sets, minigames (Learn to Play tokens)
// and memorabilia (World Championship / Collectors' Edition token
// reprints), none of which are ordinary token printings.
var tokenPoolExcludedSetTypes = map[string]bool{
	"memorabilia": true,
	"minigame":    true,
	"funny":       true,
}

// isTokenArtPoolCandidate reports whether c belongs in the ADR 0078
// decision 3a eligible pool. A printed double-faced token (the
// Incubator, #2417) is eligible too, #3511: its art lives on
// card_faces, not on the top level.
func isTokenArtPoolCandidate(c Card) bool {
	return (c.Layout == "token" || c.Layout == "double_faced_token") &&
		c.Lang == "en" &&
		tokenPoolHasArt(c) &&
		c.BorderColor == "black" &&
		!tokenPoolExcludedSetTypes[c.SetType]
}

// tokenPoolHasArt reports whether c carries an image the pool can show:
// its top-level image for a token, or its front face's image for a
// double_faced_token.
func tokenPoolHasArt(c Card) bool {
	if len(c.ImageURIs) > 0 {
		return true
	}
	return c.Layout == "double_faced_token" && len(c.CardFaces) > 0 && len(c.CardFaces[0].ImageURIs) > 0
}

// tokenPoolPrinting returns the pool record for c, with its identity
// taken from the front face (ADR 0078 decision 10, #3511). A
// double_faced_token has no top-level name, type line or colours; the
// token a player mints is the front face (the Incubator), so that face's
// fields are the ones the resolver must match. The image route still
// reads the original record by ID, where face 0 is the front.
func tokenPoolPrinting(c Card) Card {
	if c.Layout != "double_faced_token" || len(c.CardFaces) == 0 {
		return c
	}
	front := c.CardFaces[0]
	c.Name = front.Name
	c.TypeLine = front.TypeLine
	c.Power = front.Power
	c.Toughness = front.Toughness
	c.Colors = front.Colors
	return c
}

// NewIndex returns an empty Index. Call Load to populate it from a
// Scryfall bulk dump file.
func NewIndex() *Index {
	return &Index{
		byID:     make(map[uuid.UUID]Card),
		byName:   make(map[string]Card),
		byAlias:  make(map[string]Card),
		byOracle: make(map[uuid.UUID]Card),
		bySetNo:  make(map[string]uuid.UUID),
	}
}

// Load replaces the in-memory map with the cards parsed from the
// JSON file at path. Uses a streaming decoder so peak memory stays
// bounded (the dump is a top-level JSON array of ~30k objects).
//
// On success returns the number of cards loaded. If the file does
// not exist, returns os.ErrNotExist unchanged so callers can decide
// whether a missing dump is fatal or merely a "not refreshed yet"
// log warning.
func (i *Index) Load(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()

	dec := json.NewDecoder(f)

	// Top-level must be a JSON array — step past the opening bracket.
	tok, err := dec.Token()
	if err != nil {
		return 0, fmt.Errorf("read opening token: %w", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		return 0, fmt.Errorf("expected top-level JSON array, got %v", tok)
	}

	loaded := make(map[uuid.UUID]Card, 40_000) // ballpark for default_cards
	byName := make(map[string]Card, 40_000)
	byAlias := make(map[string]Card)
	byOracle := make(map[uuid.UUID]Card, 40_000)
	bySetNo := make(map[string]uuid.UUID, 40_000)
	var tokenPool []Card // ADR 0078 decision 3a/5: one pass, built here
	setNames := make(map[string]string, 1_500)
	for dec.More() {
		var c Card
		if err := dec.Decode(&c); err != nil {
			return 0, fmt.Errorf("decode card: %w", err)
		}
		if c.ID == uuid.Nil {
			continue // a record without an ID is useless; skip rather than reject
		}
		if c.SetName != "" {
			// One backing string per set, not one per printing (#4790).
			if n, ok := setNames[c.SetName]; ok {
				c.SetName = n
			} else {
				setNames[c.SetName] = c.SetName
			}
		}
		c.TokenParts = tokenParts(c.AllParts)
		c.AllParts = meldParts(c.AllParts)
		loaded[c.ID] = c
		indexAliases(byAlias, c)
		indexSetNo(bySetNo, loaded, c)
		if isTokenArtPoolCandidate(c) {
			tokenPool = append(tokenPool, tokenPoolPrinting(c))
		}
		// Build the name index. Index both the full printed name and
		// the front-face name for split / double-faced cards, since
		// deck exports vary ("Fire // Ice" vs "Fire").
		//
		// Inserts prefer playable printings over non-playable ones
		// (tokens, art-series, memorabilia). With ties, last-write-
		// wins so reprints of the same playable card carry the most
		// recent legalities. Without this guard, Scryfall's eternalize
		// token records for "Champion of Wits" (5 of them, layout=token,
		// commander=not_legal) shadow the legitimate printings and
		// reject valid decks. A card whose whole name is the key keeps
		// it from every card that only has a face by that name
		// (indexName, takesName).
		if c.OracleID != uuid.Nil {
			if existing, ok := byOracle[c.OracleID]; !ok || preferIncoming(existing, c) {
				byOracle[c.OracleID] = c
			}
		}
		indexName(byName, c)
	}
	// Consume the closing bracket; a decoder that swallows it would
	// also swallow trailing junk, so we check.
	if _, err := dec.Token(); err != nil && !errors.Is(err, io.EOF) {
		return 0, fmt.Errorf("read closing token: %w", err)
	}

	soleReversibles(loaded, byName, byAlias, byOracle)
	attachMeldResults(loaded, byName, byOracle)
	hist := printHistories(loaded)
	patchPrintHistory(loaded, hist)
	patchPrintHistory(byName, hist)
	patchPrintHistory(byAlias, hist)
	patchPrintHistory(byOracle, hist)
	toks := oracleTokenParts(loaded)
	patchTokenParts(loaded, toks)
	patchTokenParts(byName, toks)
	patchTokenParts(byAlias, toks)
	patchTokenParts(byOracle, toks)
	deco := printDecorations(loaded)
	patchDecorations(loaded, deco)
	patchDecorations(byName, deco)
	patchDecorations(byAlias, deco)
	patchDecorations(byOracle, deco)

	i.mu.Lock()
	i.byID = loaded
	i.byName = byName
	i.byAlias = byAlias
	i.plainNames = plainNames(byName, byAlias)
	i.byOracle = byOracle
	i.bySetNo = bySetNo
	i.tokenPool = tokenPool
	i.loaded = time.Now().UTC()
	i.path = path
	i.mu.Unlock()
	return len(loaded), nil
}

// TokenPrintingPool returns a copy of the ADR 0078 decision 3a
// eligible pool — every token-art candidate printing this Index
// loaded. Empty (never nil) on a zero-value Index or one whose dump
// hasn't been loaded, which is what lets internal/cards/tokenart
// degrade to "no printing ever resolves" rather than panicking when
// CI has no Scryfall dump.
func (i *Index) TokenPrintingPool() []Card {
	i.mu.RLock()
	defer i.mu.RUnlock()
	out := make([]Card, len(i.tokenPool))
	copy(out, i.tokenPool)
	return out
}

// Get returns the card for id, or (zero, false) if no such card is
// loaded.
func (i *Index) Get(id uuid.UUID) (Card, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	c, ok := i.byID[id]
	return c, ok
}

// FindByOracleID returns one representative printing for the given
// oracle_id, or (zero, false) on miss.
//
// This is the join the card-effect catalog needs: specs are keyed by
// oracle_id because it is stable across printings, while everything
// renderable — name, mana cost, type line, art — lives on a printing.
// Which printing you get is unspecified beyond "a playable one, and
// the most recent such the dump offered"; callers wanting a specific
// printing should use Get.
func (i *Index) FindByOracleID(oracleID uuid.UUID) (Card, bool) {
	if oracleID == uuid.Nil {
		return Card{}, false
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	c, ok := i.byOracle[oracleID]
	return c, ok
}

// Playable reports whether c is a printing of a real, playable card
// rather than a token, an art-series card, a reversible novelty or
// another placeholder record (isPlayablePrint).
func (c Card) Playable() bool { return isPlayablePrint(c) }

// EachOracle calls fn once per oracle ID the index holds, with the
// representative printing FindByOracleID would return and how many
// printings of that card the dump carries (a reprint count, which is a
// fair proxy for how widely played a card is). Order is unspecified.
// fn runs under the index's read lock and must not call back into it.
func (i *Index) EachOracle(fn func(c Card, printings int)) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	counts := make(map[uuid.UUID]int, len(i.byOracle))
	for _, c := range i.byID {
		if c.OracleID != uuid.Nil {
			counts[c.OracleID]++
		}
	}
	for id, c := range i.byOracle {
		fn(c, counts[id])
	}
}

// EachPrinting calls fn once for every printing the index holds, in no
// particular order. fn runs under the index's read lock and must not call
// back into it. The public catalogue's per-set counts walk it once
// (#4790).
func (i *Index) EachPrinting(fn func(c Card)) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	for _, c := range i.byID {
		fn(c)
	}
}

// FindByName resolves a card name to a Card. Matching is case- and
// whitespace-insensitive; for split / double-faced cards both the
// full printed name ("Fire // Ice") and the front-face name ("Fire")
// resolve to the same Card. Scryfall flavor_name titles on cards and
// faces also resolve, keeping the reskinned printing and its canonical
// identity. Canonical names take precedence over alternate titles.
// Returns (zero, false) on miss — the
// deck parser turns that into a structured "unknown card" error.
//
// Fallback: if the exact key misses and the input contains a slash
// separator, retry on the portion before the first slash. This
// handles deck-export variants that use "Stump Stomp / Burnwillow
// Clearing" (single slash) while Scryfall's canonical form is
// "Stump Stomp // Burnwillow Clearing". The front-face name is
// already indexed during Load, so the fallback hits the same Card.
func (i *Index) FindByName(name string) (Card, bool) {
	key := normalizeName(name)
	if key == "" {
		return Card{}, false
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	if c, ok := i.lookupName(key); ok {
		return c, true
	}
	if slash := strings.IndexByte(key, '/'); slash > 0 {
		return i.lookupName(strings.TrimRight(key[:slash], " "))
	}
	return Card{}, false
}

// lookupName finds a normalised name: as it is spelt, then with its
// accents folded away on both sides. The caller holds the lock.
func (i *Index) lookupName(key string) (Card, bool) {
	if c, ok := i.byName[key]; ok {
		return c, true
	}
	if c, ok := i.byAlias[key]; ok {
		return c, true
	}
	plain := foldAccents(key)
	if full, ok := i.plainNames[plain]; ok {
		plain = full
	}
	if plain == key {
		return Card{}, false
	}
	if c, ok := i.byName[plain]; ok {
		return c, true
	}
	c, ok := i.byAlias[plain]
	return c, ok
}

// Search returns up to limit cards whose name contains q, ranked
// exact match first, then prefix match, then substring — each group
// alphabetical so the ordering is stable between calls. Matching is
// case- and whitespace-insensitive, reusing the same normalisation
// as FindByName.
//
// This is a linear scan of ~30k names. That is fine for its one
// caller (the dev card spawner, one request per keystroke-debounce
// on a single-user preview box) and deliberately not built into an
// index: a prefix trie would be dead weight in production, where
// this code path does not exist.
//
// An empty or whitespace-only q returns nil rather than the whole
// index.
func (i *Index) Search(q string, limit int) []Card {
	key := normalizeName(q)
	if key == "" || limit <= 0 {
		return nil
	}
	i.mu.RLock()
	defer i.mu.RUnlock()

	var exact, prefix, contains []Card
	for name, c := range i.byName {
		switch {
		case name == key:
			exact = append(exact, c)
		case strings.HasPrefix(name, key):
			prefix = append(prefix, c)
		case strings.Contains(name, key):
			contains = append(contains, c)
		}
	}
	byName := func(s []Card) {
		sort.Slice(s, func(a, b int) bool { return s[a].Name < s[b].Name })
	}
	byName(exact)
	byName(prefix)
	byName(contains)

	// A double-faced or split card is filed under its full name AND each
	// face's name (Put, Load), so one query can match it under several
	// keys. It is listed once, at its best rank: callers key a result
	// list by card id, and a repeat there is a crash in the client
	// (Svelte's each_key_duplicate, #4424) as well as wasted limit.
	seen := make(map[uuid.UUID]struct{})
	out := make([]Card, 0, limit)
	for _, group := range [][]Card{exact, prefix, contains} {
		for _, c := range group {
			if len(out) == limit {
				return out
			}
			if _, dup := seen[c.ID]; dup {
				continue
			}
			seen[c.ID] = struct{}{}
			out = append(out, c)
		}
	}
	return out
}

// preferIncoming reports whether `incoming` should replace `existing`
// under the same byName key. Playable printings (real sets, real
// layouts) always win against non-playable records (tokens, art
// series, memorabilia, minigame, vanguard). Among playable records
// printingRank picks the one a player would expect to see (ADR 0192
// §1), and on a tie the incoming wins — which keeps "the later record
// in the dump wins" for printings the ranking cannot tell apart.
func preferIncoming(existing, incoming Card) bool {
	eP := isPlayablePrint(existing)
	iP := isPlayablePrint(incoming)
	if iP && !eP {
		return true
	}
	if !iP && eP {
		return false
	}
	if !iP {
		return true
	}
	return printingRank(incoming).atLeast(printingRank(existing))
}

// rank is printingRank's result: lower is better, compared field by
// field in declaration order.
type rank struct {
	foreign  bool   // not an English printing
	tier     int    // setTypeTier
	physical bool   // digital-only or oversized
	promo    bool   // a promo printing
	fancy    bool   // showcase, borderless, full art, extended art, etched...
	released string // YYYY-MM-DD; newer is better
}

// atLeast reports whether r is as good as or better than o.
func (r rank) atLeast(o rank) bool {
	switch {
	case r.foreign != o.foreign:
		return !r.foreign
	case r.tier != o.tier:
		return r.tier < o.tier
	case r.physical != o.physical:
		return !r.physical
	case r.promo != o.promo:
		return !r.promo
	case r.fancy != o.fancy:
		return !r.fancy
	}
	return r.released >= o.released
}

// fancyFrameEffects are the frame_effects that dress a printing up:
// the card is the same and the picture is not the one on the
// expansion's regular frame.
var fancyFrameEffects = map[string]bool{
	"showcase": true, "extendedart": true, "etched": true,
	"inverted": true, "textless": true, "shatteredglass": true,
	"fullart": true,
}

// setTypeTier orders Scryfall's set types by how likely a printing in
// one is the picture a deck's owner means: 0 the ordinary sets, 1 the
// reprint and bundle products, 2 everything else unfamiliar, 3 the
// gimmick and promotional ones (Secret Lair is set_type "box").
func setTypeTier(setType string) int {
	switch setType {
	case "expansion", "core", "commander", "draft_innovation":
		return 0
	case "masters", "eternal", "starter", "duel_deck", "from_the_vault",
		"premium_deck", "planechase", "archenemy", "spellbook":
		return 1
	case "box", "promo", "funny", "treasure_chest", "arsenal", "alchemy":
		return 3
	}
	return 2
}

// printingRank scores one printing for "which picture stands for this
// card when a deck names none" (ADR 0192 §1). It only orders printings
// of one card, so it is never asked about legality or rules text.
func printingRank(c Card) rank {
	fancy := c.FullArt || c.BorderColor == "borderless"
	for _, e := range c.FrameEffects {
		if fancyFrameEffects[e] {
			fancy = true
		}
	}
	return rank{
		foreign:  c.Lang != "" && c.Lang != "en",
		tier:     setTypeTier(c.SetType),
		physical: c.Digital || c.Oversized,
		promo:    c.Promo,
		fancy:    fancy,
		released: c.ReleasedAt,
	}
}

// setNoKey is the bySetNo key: the set code and collector number,
// case-folded.
func setNoKey(set, number string) string {
	return strings.ToLower(strings.TrimSpace(set)) + "\x00" + strings.ToLower(strings.TrimSpace(number))
}

// indexSetNo records c under its set code and collector number. When
// two records share one (a non-English copy beside the English one) the
// better-ranked printing keeps the key.
func indexSetNo(m map[string]uuid.UUID, byID map[uuid.UUID]Card, c Card) {
	if c.SetCode == "" || c.CollectorNo == "" {
		return
	}
	key := setNoKey(c.SetCode, c.CollectorNo)
	if prev, ok := m[key]; ok && prev != c.ID {
		if old, ok := byID[prev]; ok && !printingRank(c).atLeast(printingRank(old)) {
			return
		}
	}
	m[key] = c.ID
}

// FindPrintingOf resolves the printing a deck names for card like: by
// Scryfall printing id when id is set, else by set code and collector
// number. It answers only for a printing of the same card (same
// oracle_id, falling back to the same name) that is itself a playable
// print, so a wrong or stale id in a deck can only ever cost the
// player a picture and never change which card they hold. ok is false
// when nothing usable matches, and the caller keeps like (ADR 0192 §2).
func (i *Index) FindPrintingOf(like Card, id uuid.UUID, set, number string) (Card, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	try := func(p Card, ok bool) (Card, bool) {
		if !ok || !isPlayablePrint(p) {
			return Card{}, false
		}
		if like.OracleID != uuid.Nil && p.OracleID != uuid.Nil {
			if p.OracleID != like.OracleID {
				return Card{}, false
			}
		} else if normalizeName(p.Name) != normalizeName(like.Name) {
			return Card{}, false
		}
		return p, true
	}
	if id != uuid.Nil {
		if p, known := i.byID[id]; known {
			// A printing the dump knows is the deck's answer even
			// when it is unusable; its set and number would only
			// name some other card.
			return try(p, true)
		}
	}
	if set != "" && number != "" {
		if pid, ok := i.bySetNo[setNoKey(set, number)]; ok {
			p, found := i.byID[pid]
			return try(p, found)
		}
	}
	return Card{}, false
}

// isPlayablePrint reports whether c is a printing a player could
// legitimately put in a deck. Tokens, art series, and minigame /
// vanguard cards are not playable; they should not be the canonical
// byName entry for a given card name.
//
// reversible_card joined the list with ADR 0034. All 81 such
// printings — the Secret Lair double-sided novelty run — carry
// mana_cost: null and type_line: null, and 71 byName keys currently
// resolve to one. The face-insert guard keeps the real single-faced
// entries safe today because those records are all "X // X" doubled
// keys, but a record with no cost and no type belongs with the other
// placeholders rather than one guard away from being a free spell.
func isPlayablePrint(c Card) bool {
	switch c.Layout {
	case "token", "double_faced_token", "art_series", "reversible_card":
		return false
	}
	switch c.SetType {
	case "token", "art_series", "memorabilia", "minigame", "vanguard":
		return false
	}
	// Placeholder printings. The dump carries thousands of records
	// whose type line is literally "Card" (front_card / token
	// placeholders) or "Card // Card" (art series). The layout and
	// set_type switches above catch most of them, but not all —
	// docs/adding-cards.md step 1 warns about exactly these because a
	// "Card // Card" record makes an ordinary single-faced creature
	// look like a double-faced one, and it has caused a wrong triage
	// twice. A record with no real type line cannot be the best
	// printing of anything.
	switch c.TypeLine {
	case "Card", "Card // Card":
		return false
	}
	return true
}

// normalizeName canonicalises a card name for case-insensitive
// lookup. Trims leading/trailing whitespace, collapses internal
// whitespace runs to a single space, and lowercases. Keeps
// punctuation (apostrophes, commas, hyphens) intact — "Jace, the
// Mind Sculptor" and "Sol Ring" both survive. Typographic quotes,
// hyphens and spaces, which phones, documents and chat apps put in, are
// read as the plain ones.
func normalizeName(s string) string {
	s = typographic.Replace(s)
	// Trim edges.
	start, end := 0, len(s)
	for start < end && isASCIISpace(s[start]) {
		start++
	}
	for end > start && isASCIISpace(s[end-1]) {
		end--
	}
	s = s[start:end]
	if s == "" {
		return ""
	}
	// Collapse internal whitespace runs and lowercase ASCII.
	out := make([]byte, 0, len(s))
	prevSpace := false
	for i := 0; i < len(s); i++ {
		b := s[i]
		if isASCIISpace(b) {
			if !prevSpace {
				out = append(out, ' ')
			}
			prevSpace = true
			continue
		}
		prevSpace = false
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		out = append(out, b)
	}
	return string(out)
}

func isASCIISpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// Count returns the number of cards currently in the index.
func (i *Index) Count() int {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return len(i.byID)
}

// LoadedAt returns the timestamp at which Load last succeeded, or
// the zero time if Load has never been called.
func (i *Index) LoadedAt() time.Time {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.loaded
}

// Put inserts a card into the index, updating both the ID and
// name-keyed maps. Intended for tests that want a small in-memory
// index without a fixture file; production code uses Load to
// populate from the Scryfall bulk dump.
//
// Not safe to call concurrently with Load — the caller is
// responsible for not racing index construction against readers.
func (i *Index) Put(c Card) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if c.TokenParts == nil {
		c.TokenParts = tokenParts(c.AllParts)
	}
	c.AllParts = meldParts(c.AllParts)
	if c.Layout == LayoutMeld {
		// Either half of the join may arrive first; the sweep is
		// small and runs only for a meld record.
		defer attachMeldResults(i.byID, i.byName, i.byOracle)
	}
	i.byID[c.ID] = c
	if i.byAlias == nil {
		i.byAlias = make(map[string]Card)
	}
	indexAliases(i.byAlias, c)
	if i.bySetNo == nil {
		i.bySetNo = make(map[string]uuid.UUID)
	}
	indexSetNo(i.bySetNo, i.byID, c)
	if c.OracleID != uuid.Nil {
		if existing, ok := i.byOracle[c.OracleID]; !ok || preferIncoming(existing, c) {
			i.byOracle[c.OracleID] = c
		}
	}
	indexName(i.byName, c)
	if i.plainNames == nil {
		i.plainNames = make(map[string]string)
	}
	for k, v := range plainNames(map[string]Card{normalizeName(c.Name): c}) {
		i.plainNames[k] = v
	}
	for _, face := range c.CardFaces {
		for k, v := range plainNames(map[string]Card{normalizeName(face.Name): c}) {
			i.plainNames[k] = v
		}
	}
}

// indexName files c in byName under its printed name and under each of
// its faces' names. Load and Put share it, and the outcome must not
// depend on the order the records arrive in: Scryfall reshuffles the
// dump, and an order-dependent answer is a different card on some days
// (#7509).
func indexName(byName map[string]Card, c Card) {
	put := func(key string) {
		if key == "" {
			return
		}
		if existing, ok := byName[key]; !ok || takesName(key, existing, c) {
			byName[key] = c
		}
	}
	key := normalizeName(c.Name)
	put(key)
	for _, face := range c.CardFaces {
		if faceKey := normalizeName(face.Name); faceKey != key {
			put(faceKey)
		}
	}
}

// takesName reports whether incoming should replace existing under the
// byName key. preferIncoming alone picks between printings of one card,
// but two different cards can want a name too: "Exsanguinate" is a
// sorcery and also the prepared spell on "Stensian Sanguinist //
// Exsanguinate" (layout "prepare"). Between two playable records, or two
// that are not, the one with the stronger claim to the name (nameClaim)
// has it however old its printings are, and preferIncoming settles the
// rest: a real card still beats an art series or token of any name.
func takesName(key string, existing, incoming Card) bool {
	if isPlayablePrint(existing) == isPlayablePrint(incoming) {
		if e, i := nameClaim(key, existing), nameClaim(key, incoming); e != i {
			return i > e
		}
	}
	return preferIncoming(existing, incoming)
}

// nameClaim is how strongly c answers to the byName key: 2 when it is
// the whole printed name, 1 when it is the front face's ("Fire" means
// "Fire // Ice", not "Start // Fire"), 0 for any other face's.
func nameClaim(key string, c Card) int {
	switch {
	case normalizeName(c.Name) == key:
		return 2
	case len(c.CardFaces) > 0 && normalizeName(c.CardFaces[0].Name) == key:
		return 1
	}
	return 0
}

// indexAliases retains the printing whose alternate title an export uses.
// Canonical names are looked up first, independently of insertion order.
func indexAliases(aliases map[string]Card, c Card) {
	if !isPlayablePrint(c) {
		return
	}
	put := func(name string) {
		key := normalizeName(name)
		if key == "" {
			return
		}
		if old, ok := aliases[key]; !ok || preferIncoming(old, c) {
			aliases[key] = c
		}
	}
	put(c.FlavorName)
	for _, face := range c.CardFaces {
		put(face.FlavorName)
	}
}

// ImageURI returns the best image URL for c at the given size.
// Falls back to the front face's image if c is a double-faced card,
// and to "normal" if the requested size is missing.
func ImageURI(c Card, size string) string {
	return ImageURIForFace(c, size, 0)
}

// ImageURIForFace is ImageURI for a specific printed face (ADR
// 0034). Face 0 is the front and behaves exactly as ImageURI always
// has, so every existing caller is unaffected.
//
// The order is deliberate and differs per face. For the FRONT face
// the top-level map wins, because that is where Scryfall puts the
// art for single-faced and split-style layouts; the face map is the
// fallback for the transform / modal_dfc shape, whose top-level
// image_uris is absent entirely.
//
// For a BACK face there is no top-level candidate that could
// possibly be right — the top-level image of a transform card is the
// front — so a missing face image returns EMPTY rather than falling
// back and serving the wrong side. A 404 is the honest answer; a
// picker showing the same art twice is not.
func ImageURIForFace(c Card, size string, face int) string {
	pick := func(m map[string]string) string {
		if uri, ok := m[size]; ok && uri != "" {
			return uri
		}
		if uri, ok := m["normal"]; ok && uri != "" {
			return uri
		}
		return ""
	}
	if face <= 0 {
		if uri := pick(c.ImageURIs); uri != "" {
			return uri
		}
		if len(c.CardFaces) > 0 {
			return pick(c.CardFaces[0].ImageURIs)
		}
		return ""
	}
	// ADR 0151: a flip card has ONE printed image, at the top level,
	// and its card_faces carry none. Its flipped half is the same card
	// turned upside down (CR 710.1), so face 1 serves that image — the
	// client turns it — rather than a 404 for the hover inset.
	if c.Layout == "flip" && face < len(c.CardFaces) {
		if uri := pick(c.CardFaces[face].ImageURIs); uri != "" {
			return uri
		}
		return pick(c.ImageURIs)
	}
	if face < len(c.CardFaces) {
		return pick(c.CardFaces[face].ImageURIs)
	}
	return ""
}

// printHistory is what every printing of one oracle ID says about the card's
// release history (S82 gap7 f164).
type printHistory struct {
	original string
	released string
	sets     map[string]struct{}
	// list is sets, sorted, built once by patchPrintHistory.
	list []string
}

// historyExcludedSetTypes are the set types whose printings are not releases of
// the card: tokens, art cards and the like.
var historyExcludedSetTypes = map[string]bool{
	"token": true, "memorabilia": true, "minigame": true, "art_series": true,
}

// printHistories reads the original set (the earliest release; the lowest set
// code on a tie, so the answer never depends on map order) and the different
// sets of every oracle ID among the English, non-token printings.
func printHistories(all map[uuid.UUID]Card) map[uuid.UUID]*printHistory {
	out := make(map[uuid.UUID]*printHistory, len(all)/2)
	for _, c := range all {
		if c.OracleID == uuid.Nil || c.SetCode == "" || c.ReleasedAt == "" || c.Digital ||
			(c.Lang != "" && c.Lang != "en") || c.Layout == "token" || c.Layout == "double_faced_token" ||
			c.Layout == "art_series" || historyExcludedSetTypes[c.SetType] {
			continue
		}
		h := out[c.OracleID]
		if h == nil {
			h = &printHistory{sets: map[string]struct{}{}}
			out[c.OracleID] = h
		}
		h.sets[c.SetCode] = struct{}{}
		if h.original == "" || c.ReleasedAt < h.released || (c.ReleasedAt == h.released && c.SetCode < h.original) {
			h.original, h.released = c.SetCode, c.ReleasedAt
		}
	}
	return out
}

// patchPrintHistory stamps each card in m with its oracle ID's history.
func patchPrintHistory[K comparable](m map[K]Card, hist map[uuid.UUID]*printHistory) {
	for k, c := range m {
		if h := hist[c.OracleID]; h != nil {
			if h.list == nil {
				h.list = make([]string, 0, len(h.sets))
				for code := range h.sets {
					h.list = append(h.list, code)
				}
				sort.Strings(h.list)
			}
			c.OriginalSetCode, c.PrintingSets, c.PrintedInSets = h.original, len(h.sets), h.list
			m[k] = c
		}
	}
}

// oracleTokenParts joins the token parts of every printing of each oracle ID
// (S82 seam S10-11): one entry per token printing ID, in the order first
// seen across printings sorted by printing ID, so the list never depends on
// map order.
func oracleTokenParts(all map[uuid.UUID]Card) map[uuid.UUID][]RelatedCard {
	ids := make([]uuid.UUID, 0, len(all))
	for id, c := range all {
		if c.OracleID != uuid.Nil && len(c.TokenParts) > 0 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	out := map[uuid.UUID][]RelatedCard{}
	seen := map[uuid.UUID]map[uuid.UUID]bool{}
	for _, id := range ids {
		c := all[id]
		if seen[c.OracleID] == nil {
			seen[c.OracleID] = map[uuid.UUID]bool{}
		}
		for _, p := range c.TokenParts {
			if p.ID == c.ID || seen[c.OracleID][p.ID] {
				continue
			}
			seen[c.OracleID][p.ID] = true
			out[c.OracleID] = append(out[c.OracleID], p)
		}
	}
	return out
}

// patchTokenParts stamps each card in m with its oracle ID's joined token
// parts.
func patchTokenParts[K comparable](m map[K]Card, parts map[uuid.UUID][]RelatedCard) {
	for k, c := range m {
		if ps, ok := parts[c.OracleID]; ok {
			c.TokenParts = ps
			m[k] = c
		} else if c.TokenParts != nil {
			c.TokenParts = nil
			m[k] = c
		}
	}
}
