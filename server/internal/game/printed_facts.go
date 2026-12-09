package game

import (
	"slices"
	"strings"
)

// printed_facts.go is S82 seam S7-10: the facts of a card's PRINTING
// that rules text on Un, playtest and Secret Lair cards asks about —
// "a silver-bordered or acorn permanent card", "Secret Lair spells",
// "a card from War of the Spark", "a playtest card", its artist, its
// rarity, its watermark.
//
// None of these is a characteristic (CR 109.3 lists them: name, mana
// cost, color, color indicator, card type, subtype, supertype, rules
// text, abilities, power, toughness, loyalty, defense, hand modifier,
// life modifier) and none is a copiable value (CR 707.2), so they live
// beside the characteristics as plain data on game.Card, stamped once
// by the deck importer from the printing the deck names (ADR 0192). An
// effect changes only the artist credit and the expansion symbol, and
// only until end of turn (Card.PrintingOverride, printing_override.go). A token, a copy and a card the importer
// never saw have none (nil), and every predicate below is false for
// them — the conservative reading, since such an object has no printing
// to show the fact.

// PrintedFacts is one printing's physical facts, from its Scryfall
// record. Field values are Scryfall's own spellings (BorderColor
// "black", "white", "silver", "gold", "borderless"; SecurityStamp
// "oval", "triangle", "acorn", "arena", "heart", "circle"; Rarity
// "common", "uncommon", "rare", "mythic", "special", "bonus").
type PrintedFacts struct {
	SetCode         string   `json:"set,omitempty"`
	SetName         string   `json:"setName,omitempty"`
	CollectorNumber string   `json:"collectorNumber,omitempty"`
	ReleasedAt      string   `json:"releasedAt,omitempty"`
	Rarity          string   `json:"rarity,omitempty"`
	Artist          string   `json:"artist,omitempty"`
	BorderColor     string   `json:"borderColor,omitempty"`
	SecurityStamp   string   `json:"securityStamp,omitempty"`
	Watermark       string   `json:"watermark,omitempty"`
	FlavorText      string   `json:"flavorText,omitempty"`
	FrameEffects    []string `json:"frameEffects,omitempty"`
	PromoTypes      []string `json:"promoTypes,omitempty"`
	Promo           bool     `json:"promo,omitempty"`
	FullArt         bool     `json:"fullArt,omitempty"`
	// ReminderText is whether the printing's rules text has reminder text,
	// "any italicized text in parentheses that explains rules you already
	// know" (Duh, Old Guard; S82 gap7 f158, #6479). Scryfall's oracle text
	// keeps the parentheses, so the importer reads it with ReminderTextIn.
	// Additive.
	ReminderText bool `json:"reminderText,omitempty"`
	// IllustrationID is Scryfall's illustration_id for the printing (the
	// front face's on a card whose faces carry their own): the artwork,
	// shared by every printing that reuses it. S82 seam S7-31, additive.
	IllustrationID string `json:"illustrationId,omitempty"`
	// ArtTagged is whether the illustration's tag set is known: the
	// checked-in Scryfall Tagger file (cards/art_tags.json, owner answer
	// Q15) lists it. ArtTags is then the tags of that file's vocabulary the
	// artwork carries (sorted slugs, possibly none), so a tag missing from
	// ArtTags on a tagged printing means the art does not show it. When
	// ArtTagged is false nothing is known about the art either way and
	// ArtTags is empty. S82 seam S7-31, additive.
	ArtTagged bool     `json:"artTagged,omitempty"`
	ArtTags   []string `json:"artTags,omitempty"`
	// FaceArt is each printed face's artwork, indexed like Card.Faces,
	// for a card whose faces carry their own illustrations (a modal or
	// transforming double-faced card); empty for every other card, whose
	// one artwork is IllustrationID. PrintedArtShows reads the entry of
	// the face that is up, so the back face of a modal double-faced card
	// cast as that face is judged by the back face's art. S82 seam S8-22,
	// additive.
	FaceArt []FaceArtFacts `json:"faceArt,omitempty"`
	// OriginalSet is the set code of the card's earliest printing and
	// PrintingSets the number of different sets it was printed in (English
	// printings of paper sets), both read off every printing of the oracle ID
	// (S82 gap7 f164). Additive.
	OriginalSet  string `json:"originalSet,omitempty"`
	PrintingSets int    `json:"printingSets,omitempty"`
	// Foil is the deck entry's foil mark (foil or etched foil): the copy
	// the player brought is a premium finish (S82 seam S8-39, owner answer
	// Q21 c). It comes from the deck list, not from Scryfall, and is read
	// by "premium" (Super Secret Tech), "shiny" (Secret Lair) and
	// "decorated" (Topdeck the Halls). Additive.
	Foil bool `json:"foil,omitempty"`
	// Decorated is Topdeck the Halls' "decorated" (premiums, promos, and
	// cards with alternate frames or art; S82 gap9, owner answer Q26 a):
	// the copy is foil-marked (Foil), the printing is a promo (Promo), or
	// it has an alternate frame (a showcase, extended-art or inverted frame
	// effect, a borderless border, full art, or a frame older than its
	// set's usual frame) or an alternate art (an illustration other than
	// the card's first printing's). The importer stamps it from
	// cards.Card.Decorated, which Load derives from every printing at
	// import and refresh time. Additive.
	Decorated bool `json:"decorated,omitempty"`
}

// Clone returns a deep copy; nil stays nil.
func (p *PrintedFacts) Clone() *PrintedFacts {
	if p == nil {
		return nil
	}
	out := *p
	out.FrameEffects = slices.Clone(p.FrameEffects)
	out.PromoTypes = slices.Clone(p.PromoTypes)
	out.ArtTags = slices.Clone(p.ArtTags)
	if p.FaceArt != nil {
		out.FaceArt = make([]FaceArtFacts, len(p.FaceArt))
		for i, f := range p.FaceArt {
			f.ArtTags = slices.Clone(f.ArtTags)
			out.FaceArt[i] = f
		}
	}
	return &out
}

// Empty reports whether p carries no fact at all, which the importer
// treats as "no printing" and stamps as nil.
func (p *PrintedFacts) Empty() bool {
	return p == nil || (p.SetCode == "" && p.SetName == "" && p.CollectorNumber == "" &&
		p.ReleasedAt == "" && p.Rarity == "" && p.Artist == "" && p.BorderColor == "" &&
		p.SecurityStamp == "" && p.Watermark == "" && p.FlavorText == "" &&
		len(p.FrameEffects) == 0 && len(p.PromoTypes) == 0 && !p.Promo && !p.FullArt && !p.ReminderText &&
		p.IllustrationID == "" && !p.ArtTagged && len(p.ArtTags) == 0 && len(p.FaceArt) == 0 &&
		p.OriginalSet == "" && p.PrintingSets == 0 && !p.Foil && !p.Decorated)
}

// Facts returns c's printed facts, or nil when it has none. An effect
// that changed the artist or the expansion symbol until end of turn
// (Card.PrintingOverride, S11-04) is laid over them, on a fresh copy.
func (c *Card) Facts() *PrintedFacts {
	if c == nil {
		return nil
	}
	if !c.PrintingOverride.empty() {
		return c.PrintingOverride.overlay(c.Printed)
	}
	return c.Printed
}

// PrintedSilverBordered reports whether c's printing has a silver
// border.
func (c *Card) PrintedSilverBordered() bool {
	p := c.Facts()
	return p != nil && p.BorderColor == "silver"
}

// PrintedAcorn reports whether c's printing carries the acorn security
// stamp (the Unfinity marker for cards outside tournament play).
func (c *Card) PrintedAcorn() bool {
	p := c.Facts()
	return p != nil && p.SecurityStamp == "acorn"
}

// PrintedInSet reports whether c's printing is from the set with
// Scryfall code code (case-insensitive), e.g. "war" for War of the
// Spark.
func (c *Card) PrintedInSet(code string) bool {
	p := c.Facts()
	return p != nil && p.SetCode != "" && strings.EqualFold(p.SetCode, code)
}

// SecretLairSetPrefix starts the name of every Secret Lair product set
// on Scryfall ("Secret Lair Drop", "Secret Lair: Ultimate Edition",
// "Secret Lair Showdown", "Secret Lair Commander", ...).
const SecretLairSetPrefix = "Secret Lair"

// PrintedFoil reports whether the copy c is, as its deck entry marked it,
// a premium (foil or etched foil) finish (S8-39, owner answer Q21 c).
// Tokens and cards no deck list named carry no mark.
func (c *Card) PrintedFoil() bool {
	p := c.Facts()
	return p != nil && p.Foil
}

// PrintedDecorated reports whether the copy c is "decorated" (Topdeck the
// Halls; S82 gap9, owner answer Q26 a): a premium, a promo, or a printing
// with an alternate frame or art (PrintedFacts.Decorated). A token, a copy
// and a card no deck list named have no printing, so they never are.
func (c *Card) PrintedDecorated() bool {
	p := c.Facts()
	return p != nil && p.Decorated
}

// PrintedSecretLair reports whether c's printing is a Secret Lair one.
func (c *Card) PrintedSecretLair() bool {
	p := c.Facts()
	return p != nil && strings.HasPrefix(p.SetName, SecretLairSetPrefix)
}

// PrintedPlaytest reports whether c's printing is a playtest card
// (Scryfall's "playtest" promo type).
func (c *Card) PrintedPlaytest() bool {
	p := c.Facts()
	return p != nil && slices.Contains(p.PromoTypes, "playtest")
}

// MysteryBoosterSetPrefix starts the name of every Mystery Booster set on
// Scryfall ("Mystery Booster", "Mystery Booster 2", "Mystery Booster
// Playtest Cards 2019", "Mystery Booster Commander Edition", ...).
const MysteryBoosterSetPrefix = "Mystery Booster"

// PrintedMysteryBooster reports whether c's printing is from a Mystery
// Booster set (S82 seam S9-07, The Mystery Booster).
func (c *Card) PrintedMysteryBooster() bool {
	p := c.Facts()
	return p != nil && strings.HasPrefix(p.SetName, MysteryBoosterSetPrefix)
}

// PrintedRarity returns c's printing's rarity, "" when it has none.
func (c *Card) PrintedRarity() string {
	if p := c.Facts(); p != nil {
		return p.Rarity
	}
	return ""
}

// PrintedArtist returns c's printing's illustrator, "" when it has none.
func (c *Card) PrintedArtist() string {
	if p := c.Facts(); p != nil {
		return p.Artist
	}
	return ""
}

// PrintedWatermark returns c's printing's watermark ("leagueofdastardlydoom",
// "crossbreedlabs", ...), "" when it has none.
func (c *Card) PrintedWatermark() string {
	if p := c.Facts(); p != nil {
		return p.Watermark
	}
	return ""
}

// PrintedFlavorText returns c's printing's flavor text, "" when it has none
// (a token, a copy, a card the importer gave no printing).
func (c *Card) PrintedFlavorText() string {
	if p := c.Facts(); p != nil {
		return p.FlavorText
	}
	return ""
}

// PrintedHasFlavorText reports whether c's printing shows flavor text
// (Ineffable Blessing, Phoebe, Graveyard Busybody; S82 gap7 f157). It is a
// fact of the printing, not of the object: a copy of a card with flavor text
// has none.
func (c *Card) PrintedHasFlavorText() bool {
	return strings.TrimSpace(c.PrintedFlavorText()) != ""
}

// ReminderTextIn reports whether any of the rules texts (a card's, or each of
// its faces') holds reminder text: a parenthesised run, as Scryfall's oracle
// text prints it.
func ReminderTextIn(texts ...string) bool {
	for _, t := range texts {
		if open := strings.Index(t, "("); open >= 0 && strings.Contains(t[open:], ")") {
			return true
		}
	}
	return false
}

// PrintedHasReminderText reports whether c's printing shows reminder text.
// A fact of the printing: a token, a copy and a card the importer gave no
// printing have none.
func (c *Card) PrintedHasReminderText() bool {
	p := c.Facts()
	return p != nil && p.ReminderText
}

// FaceArtFacts is one printed face's artwork (PrintedFacts.FaceArt): its
// Scryfall illustration_id and, as for the card's own, whether the
// checked-in Tagger file knows it and its vocabulary tags. S82 seam S8-22,
// additive.
type FaceArtFacts struct {
	IllustrationID string   `json:"illustrationId,omitempty"`
	ArtTagged      bool     `json:"artTagged,omitempty"`
	ArtTags        []string `json:"artTags,omitempty"`
}

// printedArt is the artwork c shows: the entry of the face that is up when
// the printing records each face's art (S8-22), else the card's own. A
// face-down card shows no art (CR 708.2: it has no characteristics but
// those its rule gives, and its front is hidden), so it has none.
func (c *Card) printedArt() (tags []string, tagged bool) {
	p := c.Facts()
	if p == nil || c.FaceDown {
		return nil, false
	}
	if len(p.FaceArt) > 0 {
		if c.ActiveFace < 0 || c.ActiveFace >= len(p.FaceArt) {
			return nil, false
		}
		f := p.FaceArt[c.ActiveFace]
		return f.ArtTags, f.ArtTagged
	}
	return p.ArtTags, p.ArtTagged
}

// PrintedArtTagged reports whether the contents of c's printed artwork are
// known (S82 seam S7-31): its illustration is in the checked-in Scryfall
// Tagger file. A copy, a card the importer gave no printing, a face-down
// card and a printing whose illustration the file does not list are all
// untagged. A token is judged by the printing it is drawn with, and one with
// no printed art is known to show nothing (S82 GAP9, Q25 b;
// token_art_tags.go). On a card whose faces carry their own art it is the
// face that is up (S8-22).
func (c *Card) PrintedArtTagged() bool {
	_, tagged := c.printedArt()
	return tagged
}

// PrintedArtShows answers "is there a <tag> in its art" for c's printing
// (S82 seam S7-31; tag is a Scryfall Tagger slug such as "tree"). known is
// false when the art's tag set is not known (PrintedArtTagged), and shows
// is then false too: a card that asks must treat an unknown artwork as
// neither showing nor lacking the thing, never guess. On a tagged printing
// shows is whether its tags hold tag (exact, case-insensitive). A card
// whose faces carry their own art answers for the face that is up (S8-22).
func (c *Card) PrintedArtShows(tag string) (shows, known bool) {
	tags, tagged := c.printedArt()
	if !tagged {
		return false, false
	}
	for _, t := range tags {
		if strings.EqualFold(t, tag) {
			return true, true
		}
	}
	return false, true
}

// PrintedOriginallyInSet reports whether c's card was first printed in the set
// with Scryfall code code (case-insensitive): the earliest release among all of
// its printings, not the printing the deck chose. False when the history is
// unknown (a token, a copy, a card built by hand).
func (c *Card) PrintedOriginallyInSet(code string) bool {
	p := c.Facts()
	return p != nil && p.OriginalSet != "" && strings.EqualFold(p.OriginalSet, code)
}

// PrintedReleaseYear returns the year of c's printing's release, 0 when
// unknown.
func (c *Card) PrintedReleaseYear() int {
	p := c.Facts()
	if p == nil || len(p.ReleasedAt) < 4 {
		return 0
	}
	y := 0
	for _, r := range p.ReleasedAt[:4] {
		if r < '0' || r > '9' {
			return 0
		}
		y = y*10 + int(r-'0')
	}
	return y
}

// PrintedInAtLeastSets reports whether c's card was printed in at least n
// different sets.
func (c *Card) PrintedInAtLeastSets(n int) bool {
	p := c.Facts()
	return p != nil && p.PrintingSets >= n
}
