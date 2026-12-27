package game

// protection.go — CR 702.16, the whole of it, and the ONE place in
// the engine that reads a protection quality out of a string.
//
// Protection is the only keyword this engine enforces whose ability
// carries a PARAMETER. Characteristic.Abilities is a []string of bare
// tokens, and ADR 0038 §7 read that as a blocker; it is not, as long
// as the token carries its parameter and exactly one reader parses
// it. That reader is here.
//
//	protection from red
//	protection from artifacts
//	protection from Demons
//	protection from everything
//
// The grammar is CLOSED, in the same sense canonicalKeywords is
// closed: a shape joins it in the change that teaches the engine to
// honour it. A quality this file cannot parse mints NO token, so the
// permanent gets no protection at all and the card keeps its ADR 0037
// unimplemented flag — coverage.go's keywordOnlyLine asks this same
// parser. That errs weaker, which is the only direction this repo
// errs in.
//
// WHAT THE QUALITY IS TESTED AGAINST, and why this file exists at
// all: the SOURCE OBJECT (CR 702.16b-f), never its controller. A red
// player's colourless artifact ability is not red; a white player's
// Lightning Bolt is. Four consumers, one predicate:
//
//	targeting    CanBeTargetedBy      keywords.go   CR 702.16b
//	attachment   attachmentLegalLocked attach.go    CR 702.16c-d
//	damage       protectionPreventsDamageReplacement
//	                                  builtin_replacements.go  CR 702.16e
//	blocking     BlockPairRefusalLocked block_legality.go CR 702.16f
//
// See docs/decisions/0072-protection.md.

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

// KeywordProtection is the family name. It is NOT a wire token on its
// own: a bare "protection" says nothing about what the permanent is
// protected from, and a badge the rules layer cannot back is the one
// failure mode ADR 0038 exists to prevent. CanonicalKeywords refuses
// it explicitly; the tokens are "protection from <quality>".
const KeywordProtection = "protection"

// protectionPrefix is the token's fixed head, lowercase.
const protectionPrefix = KeywordProtection + " from "

// protectionAndFrom separates the qualities of one printed clause:
// "protection from Demons and from Dragons" is TWO abilities
// (CR 702.16m) and so two tokens.
const protectionAndFrom = " and from "

// protectionChosenPlayer is the printed quality of CR 702.16k's one
// catalogued shape, lowercased for the parser's comparison: "protection
// from the chosen player" (True-Name Nemesis).
//
// A fixed phrase and not a pattern. "Protection from opponents" and
// "protection from the player who chose it" are different qualities
// with different answers, and the grammar stays closed by naming the
// one it can enforce rather than by matching anything player-shaped.
const protectionChosenPlayer = "the chosen player"

// protectionNamedPlayer prefixes the seat id in the one token that
// names a player outright: "protection from player <uuid>".
const protectionNamedPlayer = "player "

// ProtectionFromPlayer is the token for protection from one named
// seat, the form a granted copy of "protection from the chosen player"
// takes (see parseQuality).
func ProtectionFromPlayer(id uuid.UUID) string {
	return protectionPrefix + protectionNamedPlayer + id.String()
}

// ProtectionFromChosenPlayer is the token for CR 702.16k's printed
// ability, "protection from the chosen player" (True-Name Nemesis).
//
// Exported for the same reason ProtectionFromColor is: a card file
// declaring it in PrintedKeywords must not spell it by hand. A typo in
// a hand-written token mints NO protection at all — the grammar is
// closed and refuses what it cannot parse — so the card would ship
// looking finished and doing nothing. This is a constant the compiler
// checks.
//
// The seat is not in the token. It is on the permanent
// (Card.ChosenPlayer), put there by the CR 614.12 as-enters prompt, and
// resolved by the reader; see ProtectionQuality.Player.
const ProtectionFromChosenPlayer = protectionPrefix + protectionChosenPlayer

// protectionEachOfYourOpponents is the printed quality of "you have
// protection from each of your opponents" (Absolute Virtue), lowercased
// for the parser's comparison. CR 702.16i makes it one protection from
// each opponent, and CR 702.16k says what protection from a player is.
// #2745.
const protectionEachOfYourOpponents = "each of your opponents"

// ProtectionFromEachOfYourOpponents is the token for "protection from
// each of your opponents" (Absolute Virtue, #2745), exported for the
// reason ProtectionFromChosenPlayer is.
//
// Like that one, the seats are not in the token. "Your" is whoever has
// the ability, so the reader fills in ProtectionQuality.Holder: the
// player's own seat for a player's protection, the controller for a
// permanent's.
const ProtectionFromEachOfYourOpponents = protectionPrefix + protectionEachOfYourOpponents

// ProtectionQualityKind is which characteristic of the source a
// quality is compared against.
type ProtectionQualityKind uint8

const (
	// ProtectionQualityColor compares the source's effective colours.
	// Value is the one-letter wire colour ("W", "U", "B", "R", "G").
	ProtectionQualityColor ProtectionQualityKind = iota
	// ProtectionQualityCardType compares the source's effective card
	// types. Value is the lowercase singular type ("artifact").
	ProtectionQualityCardType
	// ProtectionQualitySubtype compares the source's effective
	// subtypes, and CR 702.73a's AllCreatureTypes flag when the
	// subtype is a creature type — so a changeling really is a Demon
	// to Baneslayer Angel. Value is the canonical singular ("Demon").
	ProtectionQualitySubtype
	// ProtectionQualityEverything is CR 702.16j: every source matches.
	ProtectionQualityEverything
	// ProtectionQualityPlayer is CR 702.16k: the quality is a PLAYER,
	// and the source is tested by who CONTROLS it rather than by any
	// characteristic of it — "protection from the chosen player"
	// (True-Name Nemesis). The player is the one stored on the
	// protected permanent by its CR 614.12 as-enters choice, so the
	// token names no seat and Printed stays "the chosen player";
	// ProtectionQuality.Player carries the resolved id. #980.
	ProtectionQualityPlayer
	// ProtectionQualityManaValueAtMost is "protection from mana value N
	// or less" (CR 702.16a, Reaver Titan): the source's mana value is
	// compared, CR 202.3. Value is N in decimal. A spell counts the X it
	// was cast with (CR 202.3e); a token that is no copy has no mana
	// cost and is 0, and a copy has the copiable cost's value (CR
	// 707.2). #2181.
	ProtectionQualityManaValueAtMost
	// ProtectionQualityRingBearer is "protection from Ring-bearers"
	// (Lord of the Nazgul): the source matches while it is its
	// controller's Ring-bearer (CR 701.54e). A designation, not a
	// characteristic, so it rides the source snapshot's
	// SourceRingBearer rather than Types or Subtypes. #2145.
	ProtectionQualityRingBearer
	// ProtectionQualityOpponents is "protection from each of your
	// opponents" (Absolute Virtue): CR 702.16i's shorthand for one
	// CR 702.16k player quality per opponent. Like the player quality
	// it tests the source's CONTROLLER, and matches when that is any
	// player other than the one the protection belongs to
	// (ProtectionQuality.Holder, filled in by the reader). #2745.
	ProtectionQualityOpponents
	// ProtectionQualityMonocolored matches a source with exactly one
	// colour. Hexproof-only (hexproof_from.go): protection's grammar
	// never produces it, ADR 0072 §10.
	ProtectionQualityMonocolored
	// ProtectionQualityAnyColor matches a source with at least one
	// colour: "hexproof from each color". Hexproof-only, as above.
	ProtectionQualityAnyColor
	// ProtectionQualityManaValueOdd and ProtectionQualityManaValueEven are
	// "protection from odd mana values" / "from even mana values" (CR
	// 702.16a over CR 202.3; Squid Fire Knight's and Weird Angel Flame's
	// ability stickers, #4307): the source's mana value is compared by
	// parity. An unreadable cost matches nothing, as for the bound above.
	ProtectionQualityManaValueOdd
	ProtectionQualityManaValueEven
	// ProtectionQualityMultitypedCreatures is "protection from creatures
	// with two or more creature types" (Notorious Sliver War's ability
	// sticker, #4307): a creature source with at least two creature types,
	// a changeling being every one (CR 702.73a).
	ProtectionQualityMultitypedCreatures
	// ProtectionQualityNoncreaturePermanents is "protection from
	// noncreature permanents" (Wild Ogre Bupkis's ability sticker,
	// #4307): the source is a permanent on the battlefield that is not a
	// creature. A spell is not a permanent, so a noncreature spell's
	// damage and targeting are not stopped by it; its LAST-KNOWN source
	// after it left is still the permanent it was.
	ProtectionQualityNoncreaturePermanents
	// ProtectionQualityMulticolored is "protection from multicolored"
	// (Stonecoil Serpent, #4834): the source has two or more colours
	// (CR 105.2b). The same test that ManaRestrictMulticolored and the
	// hexproof-from grammar make, here as a protection quality.
	ProtectionQualityMulticolored
	// ProtectionQualityManaValueAtLeast is "protection from mana value N
	// or greater" (CR 702.16a over CR 202.3, Mistmeadow Skulk): the mirror
	// of ProtectionQualityManaValueAtMost, read the same way. Value is N
	// in decimal; an unreadable cost matches nothing.
	ProtectionQualityManaValueAtLeast
	// ProtectionQualityColorless is "protection from colorless" (CR
	// 702.16a over CR 105.2c, Angelic Intervention, #5650): the source
	// has no colour. A fact about the source's colours rather than a
	// colour, so it is its own kind and Value is empty. An unknown
	// source matches nothing, as for every characteristic quality.
	ProtectionQualityColorless
	// ProtectionQualityCreatureSubtype is "protection from creatures of
	// type <T>" (Riders of Gavony's "creatures of the chosen type"): the
	// source is a CREATURE with the creature type T, a changeling being
	// every type. Unlike ProtectionQualitySubtype ("protection from
	// Vampires") a non-creature object carrying the type (a Kindred
	// spell) does not match. Value is the canonical creature type.
	ProtectionQualityCreatureSubtype
	// ProtectionQualityColoredSpells is "protection from spells that are
	// one or more colors" (CR 702.16a, Emrakul, the Aeons Torn): the source
	// is a spell (not an ability, not a permanent) with at least one colour.
	// A spell's colours are those of the card or copy on the stack
	// (CR 105.2); colourless spells and abilities are not stopped.
	ProtectionQualityColoredSpells
	// ProtectionQualityLegendaryCreatures is "protection from legendary
	// creatures" (CR 702.16a, Tsabo Tavoc): the source is a creature with
	// the legendary supertype. A fact about two characteristics at once, so
	// it is its own kind; a legendary noncreature source (a legendary
	// artifact, or a legendary creature spell's non-creature copy) is not
	// stopped. Appended last so every earlier kind keeps its value.
	ProtectionQualityLegendaryCreatures
	// ProtectionQualityCardName is "protection from the card named X"
	// (Runed Halo's "protection from the chosen card name", CR 702.16a):
	// the source has that name (a split or modal card by either face's
	// name is reached through the characteristic's own Name). Value is the
	// name as chosen. Appended last so every earlier kind keeps its value.
	ProtectionQualityCardName
	// ProtectionQualityManaValue is "protection from mana value N"
	// (CR 702.16a, #6149): the source's mana value is exactly N. Value is
	// N. One of these per value is what "protection from each mana value
	// among artifacts you control" (Rebbec, Architect of Ascension) grants,
	// CR 702.16i's shorthand for separate protection abilities.
	ProtectionQualityManaValue
	// ProtectionQualityPermanentsWithCounter is "protection from
	// permanents with <kind> counters on them" (CR 702.16a, #6149,
	// Geyadrone Dihada): the source is a permanent with at least one
	// counter of kind Value on it (Characteristic.SourceCounters). A spell
	// or an ability's source off the battlefield has no counters.
	ProtectionQualityPermanentsWithCounter
	// ProtectionQualitySpells is "protection from spells" (CR 702.16a,
	// #6098, Emrakul, the World Anew): the source is a spell
	// (Characteristic.SourceIsSpell), whatever its characteristics. An
	// ability is not a spell, nor is a permanent.
	ProtectionQualitySpells
	// ProtectionQualityPermanentsCastThisTurn is "protection from
	// permanents that were cast this turn" (#6098, Emrakul, the World
	// Anew): the source is a permanent whose spell was cast this turn
	// (Characteristic.SourceCastThisTurn). A permanent that was put onto
	// the battlefield, or was cast an earlier turn, does not match.
	ProtectionQualityPermanentsCastThisTurn
	// ProtectionQualityOpponentsCreatures is "protection from creatures
	// your opponents control" (CR 702.16a, Crypsis, #6253): the source is
	// a creature (a creature spell too, CR 702.16a's exception to CR
	// 109.2) whose controller is a player other than the one "your" names
	// (ProtectionQuality.Holder, bound by the reader as for
	// ProtectionQualityOpponents). A noncreature source an opponent
	// controls, and a creature the holder controls, are not stopped.
	ProtectionQualityOpponentsCreatures
	// ProtectionQualityNonSubtypeCreatures is "protection from
	// non-<creature type> creatures" (CR 702.16a, Spare from Evil's
	// "non-Human creatures", #6253): the source is a creature without
	// the creature type Value, a changeling having every type
	// (CR 702.73a). Value is the canonical creature type.
	ProtectionQualityNonSubtypeCreatures
	// ProtectionQualitySnow is "protection from snow" (CR 702.16a, 205.4g,
	// Ronom Hulk): the source has the snow supertype, a snow permanent, a snow
	// spell, or an ability of a snow permanent. Appended last so every earlier
	// kind keeps its value.
	ProtectionQualitySnow
	// ProtectionQualityEnemyColoredMulticolored is "protection from
	// enemy-colored multicolored" (CR 702.16a, Frenemy of the Guildpact): the
	// source is exactly two colours, and they are enemy colours, a pair that
	// is not adjacent on the colour wheel (white-black, blue-red, black-green,
	// red-white, green-blue; CR 105.1). A fact about the source's whole set of
	// colours, so it is its own kind and Value is empty. Appended last so
	// every earlier kind keeps its value.
	ProtectionQualityEnemyColoredMulticolored
	// ProtectionQualityNonSubtype is "protection from non-<creature type>s"
	// (CR 702.16a, Emrakul and Chatterfang's "protection from non-Squirrels",
	// S82 gap7 f056): ANY source without the creature type Value, whatever
	// its card types, so a Squirrel is the only thing that can touch the
	// holder. A changeling has every type (CR 702.73a) and so is never "non-".
	// Value is the canonical creature type. Appended last so every earlier
	// kind keeps its value.
	ProtectionQualityNonSubtype
	// ProtectionQualityBlackBordered is "protection from black borders"
	// (Knight of the Kitchen Sink, S82 gap7 f168): the source card's printing
	// has a black border (PrintedFacts.BorderColor, S7-10). Unstable's reading
	// of "nothing with a black border": a token, a copy of a card and an
	// ability of a source with no printing have no border. Appended last so
	// every earlier kind keeps its value.
	ProtectionQualityBlackBordered
	// ProtectionQualityWatermarked is "protection from watermarks": the
	// source card's printing has a watermark of any kind.
	ProtectionQualityWatermarked
	// ProtectionQualityCollectorOdd and ProtectionQualityCollectorEven are
	// "protection from odd collector numbers" / "from even collector
	// numbers": the source card's printing has a collector number whose
	// number part, its leading digits ("12a" is 12), is odd or even. A
	// collector number with no digits is neither.
	ProtectionQualityCollectorOdd
	ProtectionQualityCollectorEven
	// ProtectionQualityTwoWordNames is "protection from two-word names": the
	// source has exactly two words in its name, a hyphenated word counting as
	// one (Unstable). Read off the source's name as the layers give it.
	ProtectionQualityTwoWordNames
	// ProtectionQualityNamelessCreatures is "protection from creatures with no
	// names" (CR 702.16a, Fear of Forgetting Names, S82 gap7 f179): the source
	// is a creature, a creature spell included (CR 702.16a's exception to
	// CR 109.2), whose name as the layers leave it is empty: one that lost its
	// name, or a face-down one (CR 708.2). Appended last so every earlier kind
	// keeps its value.
	ProtectionQualityNamelessCreatures
	// ProtectionQualityDieRolls is "protection from die rolls" (Proper
	// Laboratory Attire, S82 seam S8-12): "Nothing that lets a player roll a
	// die can block, target, deal damage to, or attach to" the holder. The
	// source's rules text instructs a player to roll a die (CR 706.1;
	// OracleFacts.RollsDie, read through its oracle ID, so a copy is judged
	// by the text it copied). A source whose text is not known matches
	// nothing. Appended last so every earlier kind keeps its value.
	ProtectionQualityDieRolls
	// ProtectionQualityHybridMana is "protection from hybrid mana" (Tinfoil
	// Helm, S8-12): the source's mana cost has a hybrid mana symbol (CR
	// 107.4e, ManaCostHasHybrid). Appended last so every earlier kind keeps
	// its value.
	ProtectionQualityHybridMana
	// ProtectionQualityArtist is "protection from the artist <name>"
	// (Fascist Art Director's "protection from the artist of your choice",
	// S82 seam S8-35): the source card's printing credits that artist
	// (ArtBy). A token, a copy and an ability of a source with no printing
	// have art by no one. Value is the artist's name. Appended last so
	// every earlier kind keeps its value.
	ProtectionQualityArtist
	// ProtectionQualityNonShinyCards is "protection from non-shiny cards"
	// (Secret Lair, the plane; S82 seam S8-39, owner answer Q21 c): the
	// source is a CARD that is not shiny. "Foil cards and Secret Lair cards
	// are shiny": a copy whose deck entry was marked foil
	// (PrintedFacts.Foil) or whose printing is a Secret Lair one. Only a
	// card has a printing (a token, a copy of a card or spell and an
	// ability of either have none, CR 707.10), so a source with no printing
	// is not a card and is not stopped. Appended last so every earlier kind
	// keeps its value.
	ProtectionQualityNonShinyCards
	// ProtectionQualityNameStickerLetter is "protection from names that
	// start with the same letter as a name sticker on it" (Knight in _____
	// Armor, S82 S9-20): the source's name as the layers give it starts
	// with the first letter of a name sticker on the protected object (CR
	// 123.6). The letters live on the protected card, not in the token, so
	// the reader binds them into Value (bindProtectionQuality), and no
	// sticker binds nothing, which matches no source. Appended last so every
	// earlier kind keeps its value.
	ProtectionQualityNameStickerLetter
	// ProtectionQualityModifiedCreatures is "protection from modified
	// creatures" (Louvaq, the Aberrant, S82 S9-20): a creature source
	// whose power, toughness or abilities differ from its printed ones
	// (modified.go, Characteristic.SourceModified). Appended last.
	ProtectionQualityModifiedCreatures
	// ProtectionQualityArtTag is a quality of the source's artwork: Value is
	// a Scryfall Tagger slug (cards/art_tags.json) the art is known to show.
	// "Protection from loose lips" (Knight of the Kitchen Sink, Unstable:
	// "Nothing with an open mouth in its artwork can block, target, deal
	// damage to, or attach to this creature.") is the slug "open-mouth". An
	// artwork whose tags are unknown is not stopped. S82 GAP9, owner answer
	// Q25 (b). Appended last.
	ProtectionQualityArtTag
)

// protectionArtist heads the token of ProtectionQualityArtist, lowercase.
const protectionArtist = "the artist "

// ProtectionFromArtist is the token for "protection from the artist
// <name>". Empty for an empty name.
func ProtectionFromArtist(name string) string {
	if strings.TrimSpace(name) == "" {
		return ""
	}
	return protectionPrefix + protectionArtist + strings.TrimSpace(name)
}

// ProtectionFromNonShinyCards is the token for "protection from non-shiny
// cards" (Secret Lair, the plane).
const ProtectionFromNonShinyCards = protectionPrefix + "non-shiny cards"

// ProtectionFromLooseLips is the token for "protection from loose lips"
// (Knight of the Kitchen Sink): nothing with an open mouth in its artwork.
const ProtectionFromLooseLips = protectionPrefix + "loose lips"

// protectionArtQualities maps an art quality's printed words to the Tagger
// slug it reads.
var protectionArtQualities = map[string]string{
	"loose lips": "open-mouth",
}

// ProtectionFromModifiedCreatures is the token for "protection from
// modified creatures" (Louvaq, the Aberrant).
const ProtectionFromModifiedCreatures = protectionPrefix + "modified creatures"

// ProtectionFromNameStickerLetters is the token for "protection from names
// that start with the same letter as a name sticker on it" (Knight in _____
// Armor).
const ProtectionFromNameStickerLetters = protectionPrefix + protectionNameStickerLetters

// protectionNameStickerLetters is the quality of ProtectionFromNameStickerLetters,
// lowercase.
const protectionNameStickerLetters = "names that start with the same letter as a name sticker on it"

// nameStickerInitials are the first letters, lowercased, of the name
// stickers on c, without repeats, in the order they went on.
func nameStickerInitials(c *Card) string {
	var out []rune
	for _, w := range nameStickerWords(c.Stickers) {
		if r, ok := firstLetter(w); ok && !strings.ContainsRune(string(out), r) {
			out = append(out, r)
		}
	}
	return string(out)
}

// firstLetter is the first letter of s, lowercased, skipping anything that
// is not a letter (CR 123.6d's reading of a sticker's letters, as
// StickerBeginsWith).
func firstLetter(s string) (rune, bool) {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return unicode.ToLower(r), true
		}
	}
	return 0, false
}

// ProtectionFromNamelessCreatures is the token for "protection from creatures
// with no names" (Fear of Forgetting Names).
const ProtectionFromNamelessCreatures = protectionPrefix + "creatures with no names"

// ProtectionFromEnemyColoredMulticolored is the token for "protection from
// enemy-colored multicolored" (Frenemy of the Guildpact).
const ProtectionFromEnemyColoredMulticolored = protectionPrefix + "enemy-colored multicolored"

// enemyColorPair reports whether the colours are exactly two, and enemy
// colours: the two letters of one of the five pairs that are not neighbours on
// the wheel W U B R G (CR 105.1).
func enemyColorPair(colors []string) bool {
	if len(colors) != 2 {
		return false
	}
	for _, pair := range [][2]string{{"W", "B"}, {"U", "R"}, {"B", "G"}, {"R", "W"}, {"G", "U"}} {
		if typeListHas(colors, pair[0]) && typeListHas(colors, pair[1]) {
			return true
		}
	}
	return false
}

// ProtectionFromSnow is the token for "protection from snow" (Ronom Hulk).
const ProtectionFromSnow = protectionPrefix + "snow"

// protectionOpponentsCreatures is the token of
// ProtectionQualityOpponentsCreatures, lowercase (#6253).
const protectionOpponentsCreatures = "creatures your opponents control"

// ProtectionFromOpponentsCreatures is the token for "protection from
// creatures your opponents control" (Crypsis).
const ProtectionFromOpponentsCreatures = protectionPrefix + protectionOpponentsCreatures

// ProtectionFromNonSubtypeCreatures is the token for "protection from
// non-<creature type> creatures" (Spare from Evil: "Human").
func ProtectionFromNonSubtypeCreatures(creatureType string) string {
	return protectionPrefix + "non-" + creatureType + " creatures"
}

// protectionCardNamed heads the token of ProtectionQualityCardName,
// lowercase: "protection from the card named Lightning Bolt".
const protectionCardNamed = "the card named "

// protectionCreaturesOfType heads the token of ProtectionQualityCreatureSubtype,
// lowercase: "protection from creatures of type Vampire".
const protectionCreaturesOfType = "creatures of type "

// ProtectionFromLegendaryCreatures is the token for "protection from
// legendary creatures" (Tsabo Tavoc).
const ProtectionFromLegendaryCreatures = protectionPrefix + "legendary creatures"

// ProtectionFromCreaturesOfType is the token for protection from creatures
// of one creature type.
func ProtectionFromCreaturesOfType(creatureType string) string {
	return protectionPrefix + protectionCreaturesOfType + creatureType
}

// String is the stable wire token for a quality kind, for the
// protocol projection (and through it the client's badge and the
// bot's exchange maths, neither of which may parse a protection
// token itself — ADR 0033 §3 forbids the bot this package at all).
// A token never changes spelling once shipped.
func (k ProtectionQualityKind) String() string {
	switch k {
	case ProtectionQualityColor:
		return "color"
	case ProtectionQualityCardType:
		return "card_type"
	case ProtectionQualitySubtype:
		return "subtype"
	case ProtectionQualityEverything:
		return "everything"
	case ProtectionQualityPlayer:
		return "player"
	case ProtectionQualityManaValueAtMost:
		return "mana_value_at_most"
	case ProtectionQualityRingBearer:
		return "ring_bearer"
	case ProtectionQualityOpponents:
		return "opponents"
	case ProtectionQualityMonocolored:
		return "monocolored"
	case ProtectionQualityAnyColor:
		return "any_color"
	case ProtectionQualityManaValueOdd:
		return "mana_value_odd"
	case ProtectionQualityManaValueEven:
		return "mana_value_even"
	case ProtectionQualityMultitypedCreatures:
		return "multityped_creatures"
	case ProtectionQualityNoncreaturePermanents:
		return "noncreature_permanents"
	case ProtectionQualityMulticolored:
		return "multicolored"
	case ProtectionQualityManaValueAtLeast:
		return "mana_value_at_least"
	case ProtectionQualityColorless:
		return "colorless"
	case ProtectionQualityColoredSpells:
		return "colored_spells"
	case ProtectionQualityLegendaryCreatures:
		return "legendary_creatures"
	case ProtectionQualityEnemyColoredMulticolored:
		return "enemy_colored_multicolored"
	case ProtectionQualityCreatureSubtype:
		// Same wire kind as a creature-type quality: the badge reads Value.
		return "subtype"
	case ProtectionQualityManaValue:
		return "mana_value"
	case ProtectionQualityPermanentsWithCounter:
		return "permanents_with_counter"
	case ProtectionQualitySpells:
		return "spells"
	case ProtectionQualityPermanentsCastThisTurn:
		return "permanents_cast_this_turn"
	case ProtectionQualityOpponentsCreatures:
		return "opponents_creatures"
	case ProtectionQualityNonSubtypeCreatures:
		return "non_subtype_creatures"
	case ProtectionQualitySnow:
		return "snow"
	case ProtectionQualityNonSubtype:
		return "non_subtype"
	case ProtectionQualityBlackBordered:
		return "black_bordered"
	case ProtectionQualityWatermarked:
		return "watermarked"
	case ProtectionQualityCollectorOdd:
		return "collector_number_odd"
	case ProtectionQualityCollectorEven:
		return "collector_number_even"
	case ProtectionQualityTwoWordNames:
		return "two_word_names"
	case ProtectionQualityNamelessCreatures:
		return "nameless_creatures"
	case ProtectionQualityArtist:
		return "artist"
	case ProtectionQualityNonShinyCards:
		return "non_shiny_cards"
	case ProtectionQualityDieRolls:
		return "die_rolls"
	case ProtectionQualityHybridMana:
		return "hybrid_mana"
	case ProtectionQualityNameStickerLetter:
		return "name_sticker_letter"
	case ProtectionQualityModifiedCreatures:
		return "modified_creatures"
	case ProtectionQualityArtTag:
		return "art_tag"
	}
	return ""
}

// ProtectionQuality is one parsed "protection from <quality>".
//
// Printed carries the quality EXACTLY as the token spells it
// ("Demons", "red", "artifacts") because the client's badge tooltip
// shows the quality, and "Protection from Demon" is not what the card
// says. Kind and Value are what the rules read.
type ProtectionQuality struct {
	Kind    ProtectionQualityKind
	Value   string
	Printed string

	// Player is the seat a ProtectionQualityPlayer quality names, and
	// uuid.Nil for every other kind (CR 702.16k, #980).
	//
	// It is RESOLVED BY THE READER, not by the parser: the token says
	// "the chosen player" and nothing else, and which player that is
	// lives on the protected permanent (Card.ChosenPlayer). So
	// ParseProtectionQuality leaves this zero and ProtectionQualities /
	// MatchedProtection fill it in from the card they were handed. A
	// zero Player on a player quality means nobody has been chosen
	// yet — the window between the Nemesis entering and its controller
	// answering — and matches no source at all, which is the weaker
	// direction.
	//
	// This is why no raw UUID ever reaches a display string: Printed
	// stays the card's own words and the badge renders that, while the
	// id sits here for the rules to compare.
	Player uuid.UUID

	// Holder is the seat "your" means in a ProtectionQualityOpponents
	// quality, and uuid.Nil for every other kind (#2745). Resolved by
	// the reader like Player: a player's protection binds it to the
	// player's own seat (bindPlayerProtectionQuality), a permanent's to
	// its controller (bindProtectionQuality). Zero matches no source,
	// the weaker direction.
	Holder uuid.UUID

	// SparesAura is the one Aura this instance of protection does not
	// remove, and uuid.Nil for nearly every instance (CR 702.16n, #4843):
	// "Enchanted creature has protection from the chosen color. This
	// effect doesn't remove this Aura" (Flickering Ward, Ward of Lights).
	//
	// Unlike Player it is PARSED, not bound by the reader, because it is
	// a fact about the instance and not about the protected permanent:
	// the granting Aura writes its own id into the token it mints
	// (ProtectionSparingAura), so two Auras granting the same quality
	// mint two tokens and the ability list keeps both. That is CR
	// 702.16n's last sentence for free — "If the creature has other
	// instances of protection from the same quality, those instances
	// affect Auras as normal" — because the other instance is another
	// token that spares nothing, or spares another Aura.
	//
	// Read by exactly one consumer, the CR 704.5m attachment check
	// (ProtectedFromAttachment). Targeting, damage and blocking ignore
	// it: CR 702.16n is about the state-based action and nothing else.
	SparesAura uuid.UUID

	// SparesAuras is CR 702.16n's other form, "This effect doesn't
	// remove Auras": the instance removes no Aura at all
	// (ProtectionSparingAuras).
	SparesAuras bool

	// SparesAttachedOf is CR 702.16p's form, Benevolent Blessing's "This
	// effect doesn't remove Auras and Equipment you control that are already
	// attached to it": the instance removes no Aura and no Equipment that
	// this player controls (ProtectionSparingAttachedOf), and uuid.Nil for
	// every other instance. "Already attached" needs no field of its own:
	// protection from the quality stops anything else with it from becoming
	// attached (CR 303.4d, 301.5c), so the permanents it can spare are
	// exactly the ones attached when it began to apply. Read, like the
	// others, only by the CR 704.5m attachment check.
	SparesAttachedOf uuid.UUID
}

// protectionSparesHead opens the CR 702.16n exemption a token can end
// with: "protection from white (doesn't remove <aura id>)" or
// "protection from white (doesn't remove Auras)". The suffix is never
// part of Printed, so the badge, the block sentence and the client's
// protection row read the quality exactly as before (the client
// already drops raw "protection from " abilities and renders
// card.protection).
const (
	protectionSparesHead  = " (doesn't remove "
	protectionSparesAuras = "Auras"
	// protectionSparesAttached opens the CR 702.16p exemption's controller:
	// "(doesn't remove Auras and Equipment controlled by <player id>)".
	protectionSparesAttached = "Auras and Equipment controlled by "
)

// ProtectionSparingAura is `tok` (a "protection from <quality>" token)
// for an instance of protection that doesn't remove the Aura `aura`
// (CR 702.16n): the token Flickering Ward's static mints with its own
// id. "" for a token the grammar cannot parse, or a nil id, so a
// mistake mints no protection rather than an unexempted one.
func ProtectionSparingAura(tok string, aura uuid.UUID) string {
	if aura == uuid.Nil {
		return ""
	}
	if _, ok := ParseProtectionQuality(tok); !ok || strings.Contains(tok, protectionSparesHead) {
		return ""
	}
	return tok + protectionSparesHead + aura.String() + ")"
}

// ProtectionSparingAuras is ProtectionSparingAura for "This effect
// doesn't remove Auras" (CR 702.16n's "or all Auras").
func ProtectionSparingAuras(tok string) string {
	if _, ok := ParseProtectionQuality(tok); !ok || strings.Contains(tok, protectionSparesHead) {
		return ""
	}
	return tok + protectionSparesHead + protectionSparesAuras + ")"
}

// ProtectionSparingAttachedOf is ProtectionSparingAura for "This effect
// doesn't remove Auras and Equipment you control that are already attached
// to it" (CR 702.16p, Benevolent Blessing): `controller` is the player "you"
// means, the granting Aura's controller. "" for a token the grammar cannot
// parse, or a nil player.
func ProtectionSparingAttachedOf(tok string, controller uuid.UUID) string {
	if controller == uuid.Nil {
		return ""
	}
	if _, ok := ParseProtectionQuality(tok); !ok || strings.Contains(tok, protectionSparesHead) {
		return ""
	}
	return tok + protectionSparesHead + protectionSparesAttached + controller.String() + ")"
}

// Spares reports whether this instance of protection leaves the
// attachment `att` alone under CR 702.16n and CR 702.16p: `att` is an Aura
// the instance says it doesn't remove (that Aura, or all Auras), or an Aura
// or Equipment controlled by the player a Benevolent Blessing names.
func (q ProtectionQuality) Spares(att *Card) bool {
	if att == nil {
		return false
	}
	if q.SparesAttachedOf != uuid.Nil && att.Controller == q.SparesAttachedOf &&
		(att.IsAura() || att.HasSubtype("Equipment")) {
		return true
	}
	if !att.IsAura() {
		return false
	}
	return q.SparesAuras || (q.SparesAura != uuid.Nil && q.SparesAura == att.InstanceID)
}

// Token is the canonical wire token this quality was parsed from.
func (q ProtectionQuality) Token() string {
	tok := protectionPrefix + q.Printed
	switch {
	case q.SparesAttachedOf != uuid.Nil:
		return tok + protectionSparesHead + protectionSparesAttached + q.SparesAttachedOf.String() + ")"
	case q.SparesAuras:
		return tok + protectionSparesHead + protectionSparesAuras + ")"
	case q.SparesAura != uuid.Nil:
		return tok + protectionSparesHead + q.SparesAura.String() + ")"
	}
	return tok
}

// ParseProtectionQuality parses one whole token, "protection from
// <quality>". Reports false for anything else, including a bare
// "protection", a quality outside the closed grammar, and a clause
// naming two qualities (use ProtectionTokens for printed text).
func ParseProtectionQuality(token string) (ProtectionQuality, bool) {
	t := strings.TrimSpace(token)
	if len(t) <= len(protectionPrefix) || !strings.EqualFold(t[:len(protectionPrefix)], protectionPrefix) {
		return ProtectionQuality{}, false
	}
	rest := t[len(protectionPrefix):]
	// CR 702.16n's exemption, if the token carries one. A malformed
	// suffix parses as nothing at all, the weaker direction: no
	// protection rather than protection that removes the Aura it
	// promised to spare.
	var (
		sparesAura     uuid.UUID
		sparesAuras    bool
		sparesAttached uuid.UUID
	)
	if i := strings.Index(rest, protectionSparesHead); i >= 0 {
		what, closed := strings.CutSuffix(rest[i+len(protectionSparesHead):], ")")
		if !closed {
			return ProtectionQuality{}, false
		}
		if strings.EqualFold(what, protectionSparesAuras) {
			sparesAuras = true
		} else if who, ok := strings.CutPrefix(what, protectionSparesAttached); ok {
			id, err := uuid.Parse(who)
			if err != nil || id == uuid.Nil {
				return ProtectionQuality{}, false
			}
			sparesAttached = id
		} else if id, err := uuid.Parse(what); err == nil && id != uuid.Nil {
			sparesAura = id
		} else {
			return ProtectionQuality{}, false
		}
		rest = rest[:i]
	}
	q, ok := parseQuality(rest)
	if !ok {
		return ProtectionQuality{}, false
	}
	q.SparesAura, q.SparesAuras, q.SparesAttachedOf = sparesAura, sparesAuras, sparesAttached
	return q, true
}

// parseQuality parses the part after "protection from ". The closed
// grammar, in the order a printed card is most likely to use it.
func parseQuality(raw string) (ProtectionQuality, bool) {
	printed := strings.TrimSpace(raw)
	if printed == "" || strings.Contains(strings.ToLower(printed), protectionAndFrom) {
		return ProtectionQuality{}, false
	}
	lower := strings.ToLower(printed)

	// CR 702.16j. "Protection from everything" is one word and it is
	// checked first because it is not a characteristic lookup at all.
	if lower == "everything" {
		return ProtectionQuality{Kind: ProtectionQualityEverything, Printed: printed}, true
	}
	// CR 702.16k, and the grammar's one PLAYER quality. Also not a
	// characteristic lookup: the source is tested by its controller.
	// The seat is not in the token — it is on the permanent — so the
	// reader resolves it and the parser records only the kind.
	if lower == protectionChosenPlayer {
		return ProtectionQuality{Kind: ProtectionQualityPlayer, Printed: printed}, true
	}
	// The same quality with the seat already named, for an effect that
	// hands a creature protection from a player the GRANTING permanent
	// chose (Concerted Effort sharing True-Name Nemesis's protection):
	// the grantee made no choice of its own, so the token carries the
	// seat. Tested by controller exactly like the chosen-player form.
	if rest, ok := strings.CutPrefix(lower, protectionNamedPlayer); ok {
		if id, err := uuid.Parse(rest); err == nil && id != uuid.Nil {
			return ProtectionQuality{Kind: ProtectionQualityPlayer, Printed: printed, Player: id}, true
		}
		return ProtectionQuality{}, false
	}
	// CR 702.16i over CR 702.16k: a SET of players, each an opponent
	// of whoever has the ability. Tested by controller like the one
	// above, and resolved by the reader for the same reason. #2745.
	if lower == protectionEachOfYourOpponents {
		return ProtectionQuality{Kind: ProtectionQualityOpponents, Printed: printed}, true
	}
	// #6253: a card type qualified by its controller, bound like the
	// opponents quality above.
	if lower == protectionOpponentsCreatures {
		return ProtectionQuality{Kind: ProtectionQualityOpponentsCreatures, Printed: printed}, true
	}
	// #6253: "non-<creature type> creatures".
	if rest, ok := strings.CutPrefix(lower, "non-"); ok {
		if st, ok := strings.CutSuffix(rest, " creatures"); ok {
			if ct, ok := CanonicalCreatureType(strings.TrimSpace(st)); ok {
				return ProtectionQuality{Kind: ProtectionQualityNonSubtypeCreatures, Value: ct, Printed: printed}, true
			}
		} else {
			// "non-Squirrels": the plural of a creature type, no "creatures".
			for _, cand := range singulars(printed[len("non-"):]) {
				if ct, ok := CanonicalCreatureType(cand); ok {
					return ProtectionQuality{Kind: ProtectionQualityNonSubtype, Value: ct, Printed: printed}, true
				}
			}
		}
	}
	// CR 702.16a with a mana value bound. The one grammar shape that
	// carries a number, so it is matched whole: "mana value N or less".
	if n, ok := parseManaValueAtMost(lower); ok {
		return ProtectionQuality{Kind: ProtectionQualityManaValueAtMost, Value: strconv.Itoa(n), Printed: printed}, true
	}
	if n, ok := parseManaValueAtLeast(lower); ok {
		return ProtectionQuality{Kind: ProtectionQualityManaValueAtLeast, Value: strconv.Itoa(n), Printed: printed}, true
	}
	if n, ok := parseManaValueBound(lower, ""); ok {
		return ProtectionQuality{Kind: ProtectionQualityManaValue, Value: strconv.Itoa(n), Printed: printed}, true
	}
	// "permanents with <kind> counters on them" (#6149). The kind is one
	// word, as every printed counter name the quality could carry is.
	if rest, ok := strings.CutPrefix(lower, protectionPermanentsWith); ok {
		if kind, ok := strings.CutSuffix(rest, protectionCountersOnThem); ok && kind != "" && !strings.ContainsAny(kind, " ,") {
			return ProtectionQuality{Kind: ProtectionQualityPermanentsWithCounter, Value: kind, Printed: printed}, true
		}
		return ProtectionQuality{}, false
	}
	// Mana value parity, and two qualities of an object that are not a
	// single characteristic (#4307). Whole phrases, as printed: the grammar
	// stays closed.
	switch lower {
	case "odd mana values":
		return ProtectionQuality{Kind: ProtectionQualityManaValueOdd, Printed: printed}, true
	case "even mana values":
		return ProtectionQuality{Kind: ProtectionQualityManaValueEven, Printed: printed}, true
	case "creatures with two or more creature types":
		return ProtectionQuality{Kind: ProtectionQualityMultitypedCreatures, Printed: printed}, true
	case "noncreature permanents":
		return ProtectionQuality{Kind: ProtectionQualityNoncreaturePermanents, Printed: printed}, true
	case "multicolored":
		return ProtectionQuality{Kind: ProtectionQualityMulticolored, Printed: printed}, true
	case "enemy-colored multicolored":
		return ProtectionQuality{Kind: ProtectionQualityEnemyColoredMulticolored, Printed: printed}, true
	case "spells that are one or more colors":
		return ProtectionQuality{Kind: ProtectionQualityColoredSpells, Printed: printed}, true
	case "spells":
		return ProtectionQuality{Kind: ProtectionQualitySpells, Printed: printed}, true
	case "permanents that were cast this turn":
		return ProtectionQuality{Kind: ProtectionQualityPermanentsCastThisTurn, Printed: printed}, true
	case "legendary creatures":
		return ProtectionQuality{Kind: ProtectionQualityLegendaryCreatures, Printed: printed}, true
	case "creatures with no names":
		return ProtectionQuality{Kind: ProtectionQualityNamelessCreatures, Printed: printed}, true
	case "non-shiny cards":
		return ProtectionQuality{Kind: ProtectionQualityNonShinyCards, Printed: printed}, true
	case "snow":
		return ProtectionQuality{Kind: ProtectionQualitySnow, Printed: printed}, true
	case "black borders":
		return ProtectionQuality{Kind: ProtectionQualityBlackBordered, Printed: printed}, true
	case "watermarks":
		return ProtectionQuality{Kind: ProtectionQualityWatermarked, Printed: printed}, true
	case "odd collector numbers":
		return ProtectionQuality{Kind: ProtectionQualityCollectorOdd, Printed: printed}, true
	case "even collector numbers":
		return ProtectionQuality{Kind: ProtectionQualityCollectorEven, Printed: printed}, true
	case "two-word names":
		return ProtectionQuality{Kind: ProtectionQualityTwoWordNames, Printed: printed}, true
	case "die rolls":
		return ProtectionQuality{Kind: ProtectionQualityDieRolls, Printed: printed}, true
	case "hybrid mana":
		return ProtectionQuality{Kind: ProtectionQualityHybridMana, Printed: printed}, true
	case protectionNameStickerLetters:
		return ProtectionQuality{Kind: ProtectionQualityNameStickerLetter, Printed: printed}, true
	case "modified creatures":
		return ProtectionQuality{Kind: ProtectionQualityModifiedCreatures, Printed: printed}, true
	}
	if slug, ok := protectionArtQualities[lower]; ok {
		return ProtectionQuality{Kind: ProtectionQualityArtTag, Value: slug, Printed: printed}, true
	}
	switch lower {
	case protectionColorless:
		return ProtectionQuality{Kind: ProtectionQualityColorless, Printed: printed}, true
	}
	// A designation as a quality (CR 701.54b). Plural, as printed.
	if lower == protectionRingBearers {
		return ProtectionQuality{Kind: ProtectionQualityRingBearer, Printed: printed}, true
	}
	if col, ok := protectionColors[lower]; ok {
		return ProtectionQuality{Kind: ProtectionQualityColor, Value: col, Printed: printed}, true
	}
	if ct, ok := protectionCardTypes[lower]; ok {
		return ProtectionQuality{Kind: ProtectionQualityCardType, Value: ct, Printed: printed}, true
	}
	if strings.HasPrefix(lower, protectionArtist) {
		// The name keeps its printed case; matching ignores it.
		if name := strings.TrimSpace(printed[len(protectionArtist):]); name != "" {
			return ProtectionQuality{Kind: ProtectionQualityArtist, Value: name, Printed: printed}, true
		}
		return ProtectionQuality{}, false
	}
	if strings.HasPrefix(lower, protectionCardNamed) {
		// The name keeps its printed case; matching ignores it.
		if name := strings.TrimSpace(printed[len(protectionCardNamed):]); name != "" {
			return ProtectionQuality{Kind: ProtectionQualityCardName, Value: name, Printed: printed}, true
		}
		return ProtectionQuality{}, false
	}
	if rest, ok := strings.CutPrefix(lower, protectionCreaturesOfType); ok {
		if ct, ok := CanonicalCreatureType(strings.TrimSpace(rest)); ok {
			return ProtectionQuality{Kind: ProtectionQualityCreatureSubtype, Value: ct, Printed: printed}, true
		}
		return ProtectionQuality{}, false
	}
	// "<creature type> creatures" (Sigrid, God-Favored's "protection from God
	// creatures"): the same quality as "creatures of type <T>", a source that
	// is a CREATURE of the type, so a noncreature God does not match.
	if rest, ok := strings.CutSuffix(lower, " creatures"); ok {
		if ct, ok := CanonicalCreatureType(strings.TrimSpace(rest)); ok {
			return ProtectionQuality{Kind: ProtectionQualityCreatureSubtype, Value: ct, Printed: printed}, true
		}
	}
	// A subtype, and only a CREATURE type: those are the ones printed
	// protection names (Demons, Dragons, Goblins) and the ones
	// CanonicalCreatureType can validate. An artifact or enchantment
	// subtype ("protection from Equipment") joins the grammar with the
	// first card that prints one.
	for _, cand := range singulars(printed) {
		if ct, ok := CanonicalCreatureType(cand); ok {
			return ProtectionQuality{Kind: ProtectionQualitySubtype, Value: ct, Printed: printed}, true
		}
	}
	// "Arcane" is a spell type (CR 205.3k), not a creature type, and the
	// one such word a printed protection names (Kitsune Riftwalker:
	// "protection from Spirits and from Arcane"): a source with the
	// subtype, which an Arcane spell on the stack has. It has no plural
	// and no changeling reading, so the subtype comparison of
	// ProtectionQualitySubtype is the whole of it.
	if strings.EqualFold(printed, protectionArcane) {
		return ProtectionQuality{Kind: ProtectionQualitySubtype, Value: "Arcane", Printed: printed}, true
	}
	return ProtectionQuality{}, false
}

// protectionArcane is the spell subtype a printed "protection from Arcane"
// names (Kitsune Riftwalker).
const protectionArcane = "arcane"

// protectionPermanentsWith and protectionCountersOnThem frame the
// counter quality, "permanents with <kind> counters on them" (#6149).
const (
	protectionPermanentsWith = "permanents with "
	protectionCountersOnThem = " counters on them"
)

// ProtectionFromManaValue is the token of "protection from mana value N"
// (#6149): one of the separate abilities CR 702.16i's "protection from
// each mana value among …" stands for. "" for a negative N.
func ProtectionFromManaValue(n int) string {
	if n < 0 {
		return ""
	}
	return "protection from mana value " + strconv.Itoa(n)
}

// protectionRingBearers is the printed quality of "protection from
// Ring-bearers", lowercased for the parser's comparison. #2145.
const protectionRingBearers = "ring-bearers"

// parseManaValueAtMost reads "mana value N or less" (lowercase, whole
// quality) and returns N. "N or more" stays outside the grammar.
func parseManaValueAtMost(lower string) (int, bool) {
	return parseManaValueBound(lower, " or less")
}

// parseManaValueAtLeast reads "mana value N or greater" (Mistmeadow Skulk).
func parseManaValueAtLeast(lower string) (int, bool) {
	return parseManaValueBound(lower, " or greater")
}

func parseManaValueBound(lower, tail string) (int, bool) {
	const head = "mana value "
	if !strings.HasPrefix(lower, head) || !strings.HasSuffix(lower, tail) || len(lower) <= len(head)+len(tail) {
		return 0, false
	}
	digits := lower[len(head) : len(lower)-len(tail)]
	for _, r := range digits {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0, false
	}
	return n, true
}

// protectionColors maps the printed colour word to the engine's
// one-letter wire colour. The five colours and nothing else:
// "protection from all colors", "from monocolored" and "from
// multicolored" are outside the grammar on purpose (ADR 0072 §10), except
// "multicolored" alone, which Stonecoil Serpent prints (#4834), and
// "colorless", which Angelic Intervention grants (#5650); parseQuality
// reads each as a whole phrase. Colorless is not a colour (CR 105.4), so
// it is not in this map.
var protectionColors = map[string]string{
	"white": "W",
	"blue":  "U",
	"black": "B",
	"red":   "R",
	"green": "G",
}

// protectionCardTypes maps the printed card-type word, singular or
// plural, to the lowercase type HasCardType compares against. CR
// 300.1's list, minus the types no card prints protection from.
var protectionCardTypes = map[string]string{
	"artifact":      "artifact",
	"artifacts":     "artifact",
	"battle":        "battle",
	"battles":       "battle",
	"creature":      "creature",
	"creatures":     "creature",
	"enchantment":   "enchantment",
	"enchantments":  "enchantment",
	"instant":       "instant",
	"instants":      "instant",
	"land":          "land",
	"lands":         "land",
	"planeswalker":  "planeswalker",
	"planeswalkers": "planeswalker",
	"sorcery":       "sorcery",
	"sorceries":     "sorcery",
	// Kindred has no plural: "protection from kindred". Offered by the
	// chosen-card-type prompt (#2742), so the grammar has to read it.
	"kindred": "kindred",
}

// singulars returns the candidate singular spellings of a printed
// subtype word, most likely first. Protection names its subtypes in
// the plural ("protection from Demons"), and the vocabulary in
// creature_types.go is singular; CanonicalCreatureType validates each
// candidate, so a wrong guess simply fails to match rather than
// inventing a type.
func singulars(word string) []string {
	out := []string{word}
	switch {
	case strings.HasSuffix(word, "ves"):
		// Elves, Dwarves, Wolves.
		out = append(out, word[:len(word)-3]+"f")
	case strings.HasSuffix(word, "s"):
		// Demons, Dragons, Faeries ("Faerie" + "s"), Zombies.
		out = append(out, word[:len(word)-1])
	case strings.HasSuffix(word, "en"):
		// Oxen (S9-04, Taught by Bruce Tarl's "protection from Oxen").
		out = append(out, word[:len(word)-2])
	}
	return out
}

// ProtectionTokens turns ONE printed keyword-ability clause into the
// engine's protection tokens, reporting false when the clause is not
// protection at all or names a quality the grammar cannot parse.
//
// "Protection from Demons and from Dragons" is two abilities
// (CR 702.16m) and so two tokens. A clause whose qualities are not
// ALL parseable yields nothing at all: half a protection is not a
// weaker protection, it is a different card.
//
// This is the parser behind CanonicalKeywords, and through it behind
// the deck importer (deck.printedKeywords) and the ADR 0037 coverage
// signal (coverage.keywordOnlyLine) alike — so what the importer
// stamps and what the badge claims can never drift.
func ProtectionTokens(clause string) ([]string, bool) {
	c := strings.TrimSpace(clause)
	if len(c) <= len(protectionPrefix) || !strings.EqualFold(c[:len(protectionPrefix)], protectionPrefix) {
		return nil, false
	}
	rest := c[len(protectionPrefix):]
	// Split case-insensitively on " and from ", which is how every
	// printed multi-quality protection reads.
	parts := splitAndFrom(rest)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		q, ok := parseQuality(p)
		if !ok {
			return nil, false
		}
		out = append(out, q.Token())
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

// splitAndFrom splits on " and from " case-insensitively, preserving
// each quality's printed spelling.
func splitAndFrom(s string) []string {
	var out []string
	lower := strings.ToLower(s)
	for {
		i := strings.Index(lower, protectionAndFrom)
		if i < 0 {
			out = append(out, s)
			return out
		}
		out = append(out, s[:i])
		s = s[i+len(protectionAndFrom):]
		lower = lower[i+len(protectionAndFrom):]
	}
}

// ProtectionFromColor is the token for "protection from <colour>",
// given the engine's one-letter wire colour ("R"). Empty for anything
// that is not one of the five.
//
// The one place a colour PICK becomes a protection token — the Mother
// of Runes family, whose colour arrives from the choose_color prompt
// (#742) as a wire letter. A card file never spells a token itself,
// for the same reason nothing but this file parses one: the grammar
// has exactly one owner.
func ProtectionFromColor(color string) string {
	for word, letter := range protectionColors {
		if letter == color {
			return protectionPrefix + word
		}
	}
	return ""
}

// protectionColorless is the printed quality of "protection from
// colorless", lowercased for the parser's comparison. #5650.
const protectionColorless = "colorless"

// ProtectionFromColorless is the token for "protection from colorless"
// (CR 702.16a: the quality "can be any characteristic value or
// information", and CR 105.2c: "A colorless object has no color").
// Exported for the reason ProtectionFromChosenPlayer is. #5650.
const ProtectionFromColorless = protectionPrefix + protectionColorless

// ProtectionFromColorOrColorless is the token for the answer to
// "protection from colorless or from the color of your choice" (Angelic
// Intervention, #5650): ColorlessChoice is protection from colorless,
// and a colour letter is ProtectionFromColor of it. Empty for anything
// else.
//
// The place that answer becomes a token, beside ProtectionFromColor,
// which stays the five colours: a prompt that offers only colours never
// hands a colourless answer to it.
func ProtectionFromColorOrColorless(answer string) string {
	if answer == ColorlessChoice {
		return ProtectionFromColorless
	}
	return ProtectionFromColor(answer)
}

// ChoosableCardTypes is the answer list for "choose a card type"
// (Serra's Emissary, #2742): CR 205.2a's card types, minus the six that
// exist only in other formats (conspiracy, dungeon, phenomenon, plane,
// scheme, vanguard), in that rule's order and capitalised as a type
// line spells them. Each one is a type ProtectionFromCardType can turn
// into a token.
var ChoosableCardTypes = []string{
	"Artifact", "Battle", "Creature", "Enchantment", "Instant",
	"Kindred", "Land", "Planeswalker", "Sorcery",
}

// protectionCardTypePlurals is how a protection token spells each
// choosable card type: the printed plural ("protection from
// creatures"), which keeps the badge in a card's own words.
var protectionCardTypePlurals = map[string]string{
	"artifact": "artifacts", "battle": "battles", "creature": "creatures",
	"enchantment": "enchantments", "instant": "instants", "kindred": "kindred",
	"land": "lands", "planeswalker": "planeswalkers", "sorcery": "sorceries",
}

// ProtectionFromCardType is the token for "protection from <card
// type>", given a card type in any case ("Creature"). Empty for a word
// that is not a card type in the grammar.
//
// The one place a card-type PICK becomes a protection token, as
// ProtectionFromColor is for a colour pick (#2742).
func ProtectionFromCardType(cardType string) string {
	if plural, ok := protectionCardTypePlurals[strings.ToLower(strings.TrimSpace(cardType))]; ok {
		return protectionPrefix + plural
	}
	return ""
}

// ProtectionFromTheChosenCardType is "protection from the chosen card
// type" as a PLAYER keyword (Serra's Emissary's "You … have protection
// from the chosen card type", #2742).
//
// It is not a quality the grammar parses, and it never reaches a
// permanent's ability list. It is a placeholder in a Spec's
// PlayerKeywords that the player walk (playerAbilityTokensLocked)
// replaces with ProtectionFromCardType of the granting permanent's
// answer, which lives on that permanent (Card.ChosenOption). Unanswered,
// it grants nothing.
const ProtectionFromTheChosenCardType = protectionPrefix + "the chosen card type"

// ProtectionFromCardName is the token for "protection from the card named
// X" (Runed Halo). Empty for an empty name.
func ProtectionFromCardName(name string) string {
	if strings.TrimSpace(name) == "" {
		return ""
	}
	return protectionPrefix + protectionCardNamed + strings.TrimSpace(name)
}

// ProtectionFromTheChosenCardName is "protection from the chosen card name"
// as a PLAYER keyword (Runed Halo's "You have protection from the chosen
// card name"): a placeholder in a Spec's PlayerKeywords that the player walk
// replaces with ProtectionFromCardName of the granting permanent's chosen
// name (Card.ChosenName), as ProtectionFromTheChosenCardType does for a card
// type. Unanswered, it grants nothing.
const ProtectionFromTheChosenCardName = protectionPrefix + "the chosen card name"

// ProtectionQualities is THE reader: every protection this card has
// right now, parsed.
//
// Reads the same ability list HasKeyword does — Effective().Abilities
// on the battlefield, so a Sword of Fire and Ice's layer-6 grant
// counts; the card's own printed keywords and then the catalog's
// PrintedKeywords slot off it (CR 113.6: a granted ability does not
// apply outside the battlefield, a printed one is still printed).
//
// Zone-agnostic on purpose. Each consumer applies its own zone rule:
// CanBeTargetedBy gates on the battlefield exactly as ADR 0038 §3
// does for hexproof, and the damage, block and attachment checks are
// battlefield-only by construction.
//
// nil card returns nil.
func ProtectionQualities(c *Card) []ProtectionQuality {
	var out []ProtectionQuality
	forEachAbilityToken(c, func(tok string) bool {
		if q, ok := ParseProtectionQuality(tok); ok {
			out = append(out, bindProtectionQuality(c, q))
		}
		return true
	})
	return out
}

// bindProtectionQuality resolves the part of a quality that lives on
// the PROTECTED card rather than in the token (CR 702.16k, #980).
//
// Only the player quality has one, and this is the single place it is
// read: "the chosen player" is whoever the permanent's CR 614.12
// as-enters choice named, so the reader that already holds the card
// fills it in and every consumer downstream — Matches, the view, the
// block sentence — works on a quality that is complete. Splitting it
// the other way, with each consumer asking the card, would be four
// copies of the one rule the grammar exists to keep in one place.
//
// A nil card, or one whose choice has not been made yet, leaves Player
// zero and the quality then matches nothing.
//
// The opponents quality (#2745) is the other one: "your" is the
// permanent's controller, read off its effective characteristics so a
// control change moves the protection with it.
func bindProtectionQuality(c *Card, q ProtectionQuality) ProtectionQuality {
	if c == nil {
		return q
	}
	switch q.Kind {
	case ProtectionQualityPlayer:
		if q.Player == uuid.Nil {
			q.Player = c.ChosenPlayer
		}
	case ProtectionQualityOpponents, ProtectionQualityOpponentsCreatures:
		q.Holder = c.Effective().Controller
		if q.Holder == uuid.Nil {
			q.Holder = c.Controller
		}
	case ProtectionQualityNameStickerLetter:
		q.Value = nameStickerInitials(c)
	}
	return q
}

// bindPlayerProtectionQuality is bindProtectionQuality for a quality a
// PLAYER has (player_statics.go). Only the opponents quality has a part
// to fill in: "your opponents" are the opponents of the player who has
// it. The chosen-player quality stays unbound, because a player has no
// as-enters choice to read it from (see PlayerProtectedFromLocked).
func bindPlayerProtectionQuality(holder uuid.UUID, q ProtectionQuality) ProtectionQuality {
	if q.Kind == ProtectionQualityOpponents || q.Kind == ProtectionQualityOpponentsCreatures {
		q.Holder = holder
	}
	return q
}

// HasProtection reports whether the card has any protection at all —
// the cheap pre-test every consumer runs before building a source
// snapshot, and the honest answer to the bot's "is this creature
// hard to remove?".
func HasProtection(c *Card) bool {
	found := false
	forEachAbilityToken(c, func(tok string) bool {
		if _, ok := ParseProtectionQuality(tok); ok {
			found = true
			return false
		}
		return true
	})
	return found
}

// Matches reports whether a source with these characteristics has
// the quality (CR 702.16b).
//
// src nil means the source is unknown — a sandbox verb with no source
// card, an effect that names none. Nothing matches an unknown source,
// which lets the damage through and errs weaker; "protection from
// everything" is the one exception, because CR 702.16j names no
// characteristic to look up.
//
// CR 702.16k's player quality ("protection from the chosen player")
// compares Characteristic.Controller rather than a characteristic —
// which is why the snapshot carries a controller at all — and reads
// the seat off ProtectionQuality.Player, which only the reader can
// fill in. A quality parsed straight out of a token and matched by
// hand therefore protects from nobody; get one from
// ProtectionQualities. #980, ADR 0072 §7.
func (q ProtectionQuality) Matches(src *Characteristic) bool {
	if q.Kind == ProtectionQualityEverything {
		return true
	}
	if src == nil {
		return false
	}
	switch q.Kind {
	case ProtectionQualityPlayer:
		// Nobody chosen (yet) is nobody, not everybody: the window
		// between the permanent entering and the prompt being answered
		// errs weaker, the way every unchosen value in this engine
		// does. A source with no controller — a sandbox verb's
		// source-less damage — matches nothing for the same reason.
		return q.Player != uuid.Nil && src.Controller == q.Player
	case ProtectionQualityOpponents:
		// Every other player: a quality holds no game to read the teams
		// from, so matchesAt takes the teammates out. An unbound holder
		// or a source with no controller matches nothing, as above.
		return q.Holder != uuid.Nil && src.Controller != uuid.Nil && src.Controller != q.Holder
	case ProtectionQualityManaValueAtMost:
		// An unreadable cost matches nothing, the weaker direction: a
		// source whose value the engine could not price is not "0".
		n, err := strconv.Atoi(q.Value)
		return err == nil && src.SourceManaValueKnown && src.SourceManaValue <= n
	case ProtectionQualityManaValueAtLeast:
		n, err := strconv.Atoi(q.Value)
		return err == nil && src.SourceManaValueKnown && src.SourceManaValue >= n
	case ProtectionQualityManaValue:
		n, err := strconv.Atoi(q.Value)
		return err == nil && src.SourceManaValueKnown && src.SourceManaValue == n
	case ProtectionQualityPermanentsWithCounter:
		return src.SourceIsPermanent && src.SourceCounters[q.Value] > 0
	case ProtectionQualityManaValueOdd:
		return src.SourceManaValueKnown && src.SourceManaValue%2 == 1
	case ProtectionQualityManaValueEven:
		return src.SourceManaValueKnown && src.SourceManaValue%2 == 0
	case ProtectionQualityMultitypedCreatures:
		return typeListHas(src.Types, "creature") && creatureTypeCount(src) >= 2
	case ProtectionQualityNoncreaturePermanents:
		return src.SourceIsPermanent && !typeListHas(src.Types, "creature")
	case ProtectionQualityRingBearer:
		return src.SourceRingBearer
	case ProtectionQualityMonocolored:
		return len(src.Colors) == 1
	case ProtectionQualityAnyColor:
		return len(src.Colors) > 0
	case ProtectionQualityMulticolored:
		return len(src.Colors) >= 2
	case ProtectionQualityEnemyColoredMulticolored:
		return enemyColorPair(src.Colors)
	case ProtectionQualityColoredSpells:
		return src.SourceIsSpell && len(src.Colors) >= 1
	case ProtectionQualitySpells:
		return src.SourceIsSpell
	case ProtectionQualityPermanentsCastThisTurn:
		return src.SourceIsPermanent && !src.SourceIsSpell && src.SourceCastThisTurn
	case ProtectionQualityLegendaryCreatures:
		return typeListHas(src.Types, "creature") && typeListHas(src.Supertypes, "legendary")
	case ProtectionQualityNamelessCreatures:
		return typeListHas(src.Types, "creature") && strings.TrimSpace(src.Name) == ""
	case ProtectionQualityNonShinyCards:
		p := src.SourcePrinted
		return p != nil && !p.Foil && !strings.HasPrefix(p.SetName, SecretLairSetPrefix)
	case ProtectionQualitySnow:
		return typeListHas(src.Supertypes, "snow")
	case ProtectionQualityOpponentsCreatures:
		return typeListHas(src.Types, "creature") &&
			q.Holder != uuid.Nil && src.Controller != uuid.Nil && src.Controller != q.Holder
	case ProtectionQualityNonSubtypeCreatures:
		return typeListHas(src.Types, "creature") && !src.AllCreatureTypes && !typeListHas(src.Subtypes, q.Value)
	case ProtectionQualityNonSubtype:
		return !src.AllCreatureTypes && !typeListHas(src.Subtypes, q.Value)
	case ProtectionQualityBlackBordered:
		return src.SourcePrinted != nil && strings.EqualFold(src.SourcePrinted.BorderColor, "black")
	case ProtectionQualityWatermarked:
		return src.SourcePrinted != nil && src.SourcePrinted.Watermark != ""
	case ProtectionQualityCollectorOdd:
		n, ok := CollectorNumberValue(src.SourcePrinted)
		return ok && n%2 == 1
	case ProtectionQualityCollectorEven:
		n, ok := CollectorNumberValue(src.SourcePrinted)
		return ok && n%2 == 0
	case ProtectionQualityTwoWordNames:
		return len(strings.Fields(src.Name)) == 2
	case ProtectionQualityArtist:
		return src.SourcePrinted != nil && ArtistCredited(src.SourcePrinted.Artist, q.Value)
	case ProtectionQualityDieRolls:
		return src.SourceRollsDie
	case ProtectionQualityHybridMana:
		return src.SourceHybridCost
	case ProtectionQualityModifiedCreatures:
		return typeListHas(src.Types, "creature") && src.SourceModified
	case ProtectionQualityNameStickerLetter:
		// The name's first character: a name that starts with no letter
		// ("_____ Goblin") starts with none of the stickers' letters.
		for _, r := range strings.TrimSpace(src.Name) {
			return unicode.IsLetter(r) && strings.ContainsRune(q.Value, unicode.ToLower(r))
		}
		return false
	case ProtectionQualityArtTag:
		return src.SourceArtTagged && slices.ContainsFunc(src.SourceArtTags, func(t string) bool { return strings.EqualFold(t, q.Value) })
	case ProtectionQualityColorless:
		// CR 105.2c. The snapshot's colours are the post-layer ones, so
		// an artifact an effect made red is not colourless and a
		// creature an effect made colourless is (CR 105.3).
		return len(src.Colors) == 0
	case ProtectionQualityColor:
		return typeListHas(src.Colors, q.Value)
	case ProtectionQualityCardType:
		return typeListHas(src.Types, q.Value)
	case ProtectionQualityCardName:
		// S11-14: a name set counts (CR 201.2a).
		return CharacteristicHasName(*src, q.Value)
	case ProtectionQualityCreatureSubtype:
		return typeListHas(src.Types, "creature") &&
			(typeListHas(src.Subtypes, q.Value) || (src.AllCreatureTypes && IsCreatureType(q.Value)))
	case ProtectionQualitySubtype:
		if typeListHas(src.Subtypes, q.Value) {
			return true
		}
		// CR 702.73a via #939's layer-4 flag: a changeling source is
		// every creature type, so it is a Demon to Baneslayer Angel
		// without ~345 entries in Subtypes.
		return src.AllCreatureTypes && IsCreatureType(q.Value)
	}
	return false
}

// matchesAt is Matches at g's table: "your opponents" leaves out the
// holder's teammates (CR 102.3), whom Matches, holding no game, can't tell
// apart. A nil g is a table without teams.
func (q ProtectionQuality) matchesAt(g *Game, src *Characteristic) bool {
	if !q.Matches(src) {
		return false
	}
	if q.Kind != ProtectionQualityOpponents && q.Kind != ProtectionQualityOpponentsCreatures {
		return true
	}
	return opponentsOrNoGame(g, q.Holder, src.Controller)
}

// creatureTypeCount is how many creature types a source has (CR 205.3m):
// every one for a changeling (CR 702.73a), else the creature types among
// its subtypes. Artifact and other subtypes ("Equipment") are not creature
// types.
func creatureTypeCount(src *Characteristic) int {
	if src.AllCreatureTypes {
		return len(AllCreatureTypes)
	}
	seen := map[string]bool{}
	for _, st := range src.Subtypes {
		if canon, ok := CanonicalCreatureType(st); ok {
			seen[canon] = true
		}
	}
	return len(seen)
}

// ProtectedFrom reports whether `protected` has protection from a
// source with these characteristics — the one predicate all four
// DEBT checks call.
//
// A nil protected card, or one with no protection, returns false.
func ProtectedFrom(g *Game, protected *Card, src *Characteristic) bool {
	_, ok := MatchedProtection(g, protected, src)
	return ok
}

// MatchedProtection is ProtectedFrom with the answer: WHICH quality
// refused, in printed order. The player-facing block sentence needs
// it ("Baneslayer Angel has protection from Demons"), and naming the
// quality is the whole reason the token keeps the card's own spelling.
func MatchedProtection(g *Game, protected *Card, src *Characteristic) (ProtectionQuality, bool) {
	var (
		out   ProtectionQuality
		found bool
	)
	forEachAbilityToken(protected, func(tok string) bool {
		q, ok := ParseProtectionQuality(tok)
		if !ok {
			return true
		}
		// Bound before it is asked, so the player quality reaches the
		// matcher knowing which seat it means (#980). Every DEBT check
		// comes through here, which is what makes this the one place
		// that has to remember.
		q = bindProtectionQuality(protected, q)
		if q.matchesAt(g, src) {
			out, found = q, true
			return false
		}
		return true
	})
	return out, found
}

// ProtectedFromAttachment is ProtectedFrom for CR 702.16c-d's
// attachment half as the CR 704.5m state-based action asks it: does
// `host` have an instance of protection that `att`'s characteristics
// match and that does not spare `att` (CR 702.16n)?
//
// The instances are the tokens, one per granting effect, so a
// Flickering Ward that chose white stays on its creature through its
// own instance and falls off it the moment a second instance of
// protection from white arrives from anything else.
func ProtectedFromAttachment(g *Game, host, att *Card) bool {
	if host == nil || att == nil {
		return false
	}
	src := SourceCharacteristics(att)
	found := false
	forEachAbilityToken(host, func(tok string) bool {
		q, ok := ParseProtectionQuality(tok)
		if !ok || q.Spares(att) {
			return true
		}
		if bindProtectionQuality(host, q).matchesAt(g, src) {
			found = true
			return false
		}
		return true
	})
	return found
}

// SourceCharacteristics is the source snapshot every consumer that
// holds a live *Card builds: the card's post-layer characteristics
// with its controller materialised, so one value answers both halves
// of CR 702.16 (the quality and, for #929's player quality, who
// controls it).
//
// Returns nil for a nil card, which is how "no source" reaches the
// matcher.
func SourceCharacteristics(c *Card) *Characteristic {
	if c == nil {
		return nil
	}
	ch := c.Effective()
	// Layer 2 only writes Controller on the battlefield; off it, the
	// card's own field is the answer (a spell on the stack is
	// controlled by its caster).
	if ch.Controller == uuid.Nil {
		ch.Controller = c.Controller
	}
	stampSourceFacts(&ch, c, 0)
	return &ch
}

// SourceCharacteristicsX is SourceCharacteristics for a SPELL whose
// announced X is known: CR 202.3e counts {X} as the value chosen for
// it while the spell is on the stack, and "protection from mana value
// N or less" reads that (#2181).
func SourceCharacteristicsX(c *Card, x int) *Characteristic {
	ch := SourceCharacteristics(c)
	if ch != nil {
		stampSourceFacts(ch, c, x)
	}
	return ch
}

// stampSourceFacts writes the facts about a protection SOURCE that are
// not characteristics a layer computes: its mana value (CR 202.3),
// whether it is its controller's Ring-bearer (CR 701.54e) and whether it
// is a permanent. x is
// the announced X of a spell on the stack, zero everywhere else. A
// face-down permanent has no mana cost (CR 708.2a), so it is 0.
func stampSourceFacts(ch *Characteristic, c *Card, x int) {
	if cost, err := ParseCost(manaCostForValue(*c)); err == nil {
		ch.SourceManaValue, ch.SourceManaValueKnown = cost.ManaValueWithX(x), true
	} else {
		ch.SourceManaValue, ch.SourceManaValueKnown = 0, false
	}
	ch.SourceRingBearer = IsRingBearerOf(*c, ch.Controller)
	// A permanent has a layered characteristic; a spell on the stack, or a
	// card anywhere else, has none (#4307).
	ch.SourceIsPermanent = c.effective != nil
	// #6098: a permanent whose spell was cast this turn.
	ch.SourceCastThisTurn = c.effective != nil && c.Provenance.CastThisTurn
	// S82 S9-20: a permanent the last layer pass found modified.
	ch.SourceModified = c.effective != nil && c.IsModified()
	// The counters on the source (#6149). Only a permanent's are read
	// (ProtectionQualityPermanentsWithCounter asks SourceIsPermanent too).
	ch.SourceCounters = copyCounterMap(c.Counters)
	// The printing's facts (S7-10): the border, watermark and collector
	// number qualities of S82 gap7 f168.
	// S11-04: as the permanent shows them now, an until-end-of-turn
	// artist or symbol change included.
	ch.SourcePrinted = c.Facts()
	// S8-12: the die-roll and hybrid-mana qualities. A face-down object
	// has neither text nor mana cost (CR 708.2a).
	f, _ := CardOracleFacts(*c)
	ch.SourceRollsDie = f.RollsDie
	ch.SourceHybridCost = !c.FaceDown && ManaCostHasHybrid(manaCostForValue(*c))
	// What its artwork shows, for the face that is up (S82 GAP9, Q25 b).
	ch.SourceArtTags, ch.SourceArtTagged = c.printedArt()
}

// stampLastKnownOracleFacts writes the S8-12 source facts of a departed
// permanent from its last copiable values (CR 707.2): what its text and its
// mana cost were as it left.
func stampLastKnownOracleFacts(ch *Characteristic, copiable *PrintedValues) {
	if copiable == nil {
		return
	}
	if copiable.OracleID != "" && OracleTextFacts != nil {
		f, _ := OracleTextFacts.OracleFacts(copiable.OracleID, -1)
		ch.SourceRollsDie = f.RollsDie
	}
	ch.SourceHybridCost = ManaCostHasHybrid(copiable.ManaCost)
}
