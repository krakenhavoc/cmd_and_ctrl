package game

// token_art_tags.go — what a token's artwork shows (S82 GAP9, owner answer
// Q25 (b), #6479).
//
// S7-31 and S8-22 answer "is there a <thing> in its art" for a card's
// printing from the checked-in Scryfall Tagger file (cards/art_tags.json),
// stamped on Card.Printed by the deck importer. A token has no deck entry,
// so until now every token read as unknown. The owner's answer: the Tagger
// tags of token illustrations join the file, and
//
//   - a token whose printing the server drew it with (ADR 0078's token
//     art, Card.ScryfallID) is judged by that printing's illustration, as a
//     card is by its own: known when the file lists the illustration;
//   - a token with no printed art (no printing stands behind it: the client
//     draws its name) reads as having nothing in its art — known, no tags.
//
// A token copy carries the copied card's printing (CR 707.2), so it is
// judged by that card's illustration through the same lookup.
//
// The answer is stamped once, as the token is minted, on Card.Printed, the
// field the importer fills for a card; the snapshot already carries it, so
// a restored token keeps it and no shape changes.

// PrintingArtTags is the hook from a Scryfall printing id (a card's or a
// token's) to its illustration and that artwork's art tags: the
// illustration id ("" when the printing is unknown or has none), the tags
// of the file's vocabulary it carries, and whether the file knows it. Set
// from main.go over the card index and cards.ArtTagsOf (internal/game
// cannot import internal/cards). Nil means no index is loaded: a token with
// a printing then reads as unknown, and one without as showing nothing.
var PrintingArtTags func(scryfallID string) (illustrationID string, tags []string, tagged bool)

// tokenArtFacts is the printed-art fact a token minted with printing
// `scryfallID` carries: nothing in its art when it has no printing, the
// printing's tags when the file knows its illustration, and unknown
// otherwise (nil when nothing at all is known).
func tokenArtFacts(scryfallID string) *PrintedFacts {
	if scryfallID == "" {
		return &PrintedFacts{ArtTagged: true}
	}
	if PrintingArtTags == nil {
		return nil
	}
	illustration, tags, tagged := PrintingArtTags(scryfallID)
	p := &PrintedFacts{IllustrationID: illustration, ArtTagged: tagged}
	if tagged && len(tags) > 0 {
		p.ArtTags = append([]string(nil), tags...)
	}
	if p.Empty() {
		return nil
	}
	return p
}

// lastKnownPrintedFacts is the part of c's printed facts a departed
// permanent keeps (PermanentInfo.Printed): the protection facts of S82 gap7
// f168, and what its artwork showed for the face that was up, so
// "protection from loose lips" still reads a source that has left.
func lastKnownPrintedFacts(c *Card) *PrintedFacts {
	p := c.Printed.ProtectionFacts()
	tags, tagged := c.printedArt()
	if !tagged {
		return p
	}
	if p == nil {
		p = &PrintedFacts{}
	}
	p.ArtTagged = true
	if len(tags) > 0 {
		p.ArtTags = append([]string(nil), tags...)
	}
	return p
}
