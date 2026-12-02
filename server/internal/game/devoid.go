package game

// devoid.go — CR 702.114, devoid (#2152).
//
//	702.114a Devoid is a characteristic-defining ability. "Devoid"
//	means "This object is colorless." This ability functions
//	everywhere, even outside the game. See rule 604.3.
//
// # The bug it closes
//
// Scryfall already computes a devoid card's colours as an empty list,
// and the deck importer stamps that list onto Card.Colors. But an
// empty Card.Colors has always meant "not stamped" to the engine —
// tokens and test fixtures never set it — and an unstamped card takes
// its colours from its mana cost. So every devoid card was the colour
// of its pips: Ugin's Binding was blue, a "nonblue" target clause
// refused it, and a "colorless spell" payoff did not see it.
//
// # Why a keyword, and not "empty means empty"
//
// Making the importer's empty list mean colourless (a nil-versus-empty
// distinction threaded through import, snapshot and clone) would fix
// imported cards only, and quietly: a fixture, a token template or a
// catalog-only card with a coloured cost and no stamped colours would
// still read as coloured, and nothing would say why a JSON round trip
// that turned [] into null changed a card's colour. Devoid is printed
// as a keyword, Scryfall lists it in `keywords`, and the engine already
// carries printed keywords on two roads — Card.Keywords from the
// importer, Spec.PrintedKeywords from the catalog. So devoid rides
// those, exactly as changeling (the other CDA keyword, CR 702.73a)
// does, and the colour rule reads it.
//
// # Where it is read
//
// In the colour DERIVATION and nowhere else (printedColorsOf): a card
// whose Colors is empty and that prints devoid is colourless rather
// than the colour of its mana cost. That is layer 0, the baseline the
// CR 613 pass starts from, which is where a CDA belongs (CR 613.3:
// CDAs apply first within their layer), so:
//
//   - it holds in every zone — hand, library, stack, battlefield,
//     graveyard, exile, command — because every colour read goes
//     through that baseline (Effective, EffectiveColors, HasColor,
//     IsColorless, SourceCharacteristics);
//   - a layer-5 colour effect still applies on top of it: Cerulean
//     Wisps makes a devoid creature blue until end of turn;
//   - a layer-6 "loses all abilities" does not make it coloured
//     again, because layer 5 has already been applied (CR 613.1);
//   - a copy is colourless too, because Keywords and the oracle ID
//     are copiable values (CR 707.2) and they carry the ability.
//
// A NON-EMPTY Colors wins over devoid, deliberately. Every source of a
// non-empty list already accounts for the card's colour-defining
// abilities: Scryfall's computed colours (always empty for a devoid
// card), a colour indicator, or a copy effect's "except it's black"
// (eternalize, The Scarab God), where CR 707.9d says the copied
// object's colour-defining abilities are NOT copied. Reading devoid
// over a stamped colour would make an eternalized Eldrazi colourless
// instead of the black Zombie it is.
//
// # What it does not touch
//
// Colour IDENTITY (CR 903.4). Identity comes from the mana symbols in
// the cost and rules text, and devoid does not remove them: an
// imported card carries Scryfall's color_identity verbatim, and an
// unstamped one (printedIdentityOf) falls back to its mana cost when
// its colours come up empty — which for a devoid card they now do.

// KeywordDevoid is the canonical token for devoid (CR 702.114a).
// Named for the reason KeywordChangeling is: it is read from more than
// one package, and a typo would silently give every Eldrazi its pips'
// colours back.
const KeywordDevoid = "devoid"

// printsDevoid reports whether the card's own printed keywords say it
// is devoid: the importer's Card.Keywords or the catalog's
// Spec.PrintedKeywords — the two lists printedInputs merges into the
// baseline's abilities, so this and the cached baseline cannot
// disagree. The catalog is asked only when the card's own list does not
// already answer, and only for a catalogued object.
//
// Printed keywords only: devoid is a CDA, and CR 604.3a makes a CDA one
// that is printed on the card (or set by a copy's copiable values, which
// write Keywords). A keyword granted by an effect is not one.
func (c *Card) printsDevoid() bool {
	if c.ColorCDADropped {
		return false
	}
	if containsKeyword(c.textKeywords(), KeywordDevoid) {
		return true
	}
	if CatalogPrintedKeywords == nil {
		return false
	}
	key := catalogKeyOf(c)
	return key != "" && containsKeyword(CatalogPrintedKeywords(key), KeywordDevoid)
}

// SetCopyExceptionColors is the one helper every colour-setting copy
// exception calls ("except it's a 4/4 black Zombie", embalm's white,
// Sauron's black). CR 707.9d: when a copy effect provides a value for a
// characteristic, the copied object's characteristic-defining ability
// that would define it is not copied — so a devoid creature copied with
// a colour exception is not devoid, and shows no devoid badge (#2322).
//
// It sets the colours, strips devoid from the import road (Keywords),
// and marks the object (ColorCDADropped) so the catalog road, where the
// keyword comes from the copied oracle ID's PrintedKeywords, stops
// merging it in. Writing t.Colors directly in an exception is the bug.
func (c *Card) SetCopyExceptionColors(colors ...string) {
	c.Colors = append([]string(nil), colors...)
	c.Keywords = withoutKeyword(c.Keywords, KeywordDevoid)
	c.ColorCDADropped = true
	c.effective = nil
}

// PrintedKeywordsHonouringCopy filters a catalog printed-keyword list
// through the object's CR 707.9d mark: a copy whose colour exception
// dropped the colour-defining ability does not have devoid, whatever
// its copied oracle ID's entry declares. Every reader that merges
// Spec.PrintedKeywords into an object's abilities calls this, so the
// catalog road cannot disagree with the baseline (#2322).
//
// It also translates the list through the object's changed words (ADR
// 0160's 2026-10-15 amendment, CR 612.2): the catalog's printed keywords
// are the object's text, so Sleight of Mind on a White Knight makes its
// printed protection from white read protection from blue.
func (c *Card) PrintedKeywordsHonouringCopy(kws []string) []string {
	if c == nil {
		return kws
	}
	if c.ColorCDADropped {
		kws = withoutKeyword(kws, KeywordDevoid)
	}
	kws = withoutKeywordsFold(kws, c.LostKeywords)
	return c.TextWords.keywords(kws)
}

// withoutKeyword returns list minus every occurrence of kw, as a new
// slice (the input is never written through).
func withoutKeyword(list []string, kw string) []string {
	if !containsKeyword(list, kw) {
		return list
	}
	out := make([]string, 0, len(list))
	for _, k := range list {
		if k != kw {
			out = append(out, k)
		}
	}
	return out
}

// printsColorlessCDA reports whether the card's printed text makes it
// colourless whatever its cost: devoid, or a printed "<this> is
// colorless." (Ghostfire), the catalog's CardDef.PrintedColorless. Both
// are characteristic-defining abilities that function in every zone
// (CR 604.3), so the colour baseline reads them in the same place.
// A copy exception that sets the colour drops either (CR 707.9d).
func (c *Card) printsColorlessCDA() bool {
	if c.printsDevoid() {
		return true
	}
	if c.ColorCDADropped {
		return false
	}
	d := catalogDef(catalogKeyOf(c))
	return d != nil && d.PrintedColorless
}
