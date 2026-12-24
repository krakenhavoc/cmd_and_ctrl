package deck

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// commander_variants.go — S82 GAP7 seam S7-22 (#6479): the commander-rule
// variants that playtest cards print, accepted by the deck checker as each
// card says (owner answer Q7 (a), s82/GAP7PLAN.md). Like the partner
// abilities (partner.go) they are deck-construction rules read off the
// oracle text, since they apply before the game (CR 903.3a: "Some cards
// have an ability that states the card can be your commander. This ability
// modifies the rules for deck construction, and it functions before the
// game begins."). The game half is game/commander_variants.go.
//
// Each clause pairs two commanders, and may also make the second one
// eligible to be a commander at all:
//
//   - "<Name> can be your commander. If she is, a Nissa card can also be
//     your commander." (Gruulfriends, Dinobots, Law and Ardor) and "If
//     Tomik, Devoted to Chaos is your commander, a Ral card can also be your
//     commander.": the second commander is "a <Word> card", a card whose
//     subtypes hold <Word> or whose name is <Word>'s (the name before its
//     first comma or space is <Word>: "Tomik, Distinguished Advokist", not
//     "Nissa's Pilgrimage").
//   - "You may have Kynaios as your commander alongside Tiro." (Slayers of
//     Agnomakhos): the second commander's name holds the word "Tiro".
//   - "Legendary partner (You can have two commanders if this is one of
//     them. The other one is promoted to legendary.)": the second commander
//     is any creature card; it need not be legendary.
//   - "Ready to run (You can have two commanders if both have ready to run.)"
//     (the Unknown Event Runners): both commanders have the word.
//   - "Precious (You can have two commanders if the other one is a
//     legendary noncreature artifact.)".
//   - "Create a Character (Any nonlegendary creature can choose this as its
//     Background. It becomes legendary and can be your commander.)": the
//     second commander is a nonlegendary creature card.
//
// A sentence this file does not recognise grants nothing: the strict
// direction. The cards' legality at a table (they are not Commander-legal
// on Scryfall) is a separate rule, the table's (S7-32).

var (
	// variantAlsoCommander is "If <she|he|it> is, a <Word> card can also be
	// your commander" and "If <Name> is your commander, a <Word> card can
	// also be your commander".
	variantAlsoCommander = regexp.MustCompile(`If (?:she|he|it|they|[^.]+? is your commander)(?: is)?, an? ([A-Z][\w'-]*) card can also be your commander`)
	// variantAlongside is "You may have <Self> as your commander alongside
	// <Other>."
	variantAlongside = regexp.MustCompile(`You may have ([^.]+?) as your commander alongside ([^.]+?)\.`)
	// variantPartnerWithType is "Partner with Knight (You may select any
	// legendary Knight to be this creature's partner. ...)" (S8-14, The
	// Knight of Land Drops): the second commander is any legendary card
	// with that subtype.
	variantPartnerWithType = regexp.MustCompile(`Partner with (\w+) \(You may select any legendary (\w+) to be this creature's partner`)
	// variantAnyLegendOneColor is "You may play <Self> and any other legend
	// with one color identity or less as your commanders as though they
	// each had partner." (Barce, Friend Finder, S10-03): the second
	// commander is any legendary card whose colour identity has one colour
	// or none.
	variantAnyLegendOneColor = regexp.MustCompile(`You may play ([^.]+?) and any other legend with one color identity or less as your commanders as though they each had partner`)
)

// variantKeyword lines, as Scryfall prints them (reminder text dropped).
const (
	variantLegendaryPartner = "Legendary partner"
	variantPrecious         = "Precious"
	variantCreateCharacter  = "Create a Character"
	variantReadyToRun       = "Ready to run"
)

// hasVariantKeyword reports whether one of c's oracle lines is `kw`, with
// any reminder text dropped.
func hasVariantKeyword(c cards.Card, kw string) bool {
	for _, text := range oracleTexts(c) {
		for _, line := range strings.Split(text, "\n") {
			line = strings.TrimSpace(line)
			if i := strings.Index(line, " ("); i >= 0 {
				line = strings.TrimSpace(line[:i])
			}
			if line == kw {
				return true
			}
		}
	}
	return false
}

// isWordCard is "a <word> card": a card with the subtype <word>, or one
// whose name, or a face's, is <word>'s (its first word, before a comma or
// space, is <word>).
func isWordCard(c cards.Card, word string) bool {
	for _, line := range typeLines(c) {
		_, subtypes := splitTypeLine(line)
		for _, s := range strings.Fields(subtypes) {
			if strings.EqualFold(s, word) {
				return true
			}
		}
	}
	for _, name := range cardNames(c) {
		first := strings.FieldsFunc(name, func(r rune) bool { return r == ',' || r == ' ' })
		if len(first) > 0 && strings.EqualFold(first[0], word) {
			return true
		}
	}
	return false
}

// nameHasWord reports whether one of c's names holds `word` as a whole
// word.
func nameHasWord(c cards.Card, word string) bool {
	for _, name := range cardNames(c) {
		for _, w := range strings.FieldsFunc(name, func(r rune) bool { return r == ',' || r == ' ' }) {
			if strings.EqualFold(w, word) {
				return true
			}
		}
	}
	return false
}

// isCreatureCard is a creature card, on the card or on a face.
func isCreatureCard(c cards.Card) bool {
	for _, line := range typeLines(c) {
		types, _ := splitTypeLine(line)
		if strings.Contains(types, "Creature") {
			return true
		}
	}
	return false
}

// isLegendaryCard is a legendary card, on the card or on a face.
func isLegendaryCard(c cards.Card) bool {
	for _, line := range typeLines(c) {
		types, _ := splitTypeLine(line)
		if strings.Contains(types, "Legendary") {
			return true
		}
	}
	return false
}

// isLegendaryNoncreatureArtifact is Precious's other commander.
func isLegendaryNoncreatureArtifact(c cards.Card) bool {
	for _, line := range typeLines(c) {
		types, _ := splitTypeLine(line)
		if strings.Contains(types, "Legendary") && strings.Contains(types, "Artifact") && !strings.Contains(types, "Creature") {
			return true
		}
	}
	return false
}

// variantGrants reports whether a clause on `x` lets `y` be its second
// commander, and whether it also makes `y` eligible to be a commander
// whatever its type line (a nonlegendary creature, "a Nissa card").
func variantGrants(x, y cards.Card) (paired, eligible bool) {
	for _, text := range oracleTexts(x) {
		for _, m := range variantAlsoCommander.FindAllStringSubmatch(text, -1) {
			if isWordCard(y, m[1]) {
				return true, true
			}
		}
		for _, m := range variantPartnerWithType.FindAllStringSubmatch(text, -1) {
			if m[1] == m[2] && isLegendaryCard(y) && cardHasSubtype(y, m[2]) {
				return true, false
			}
		}
		for _, m := range variantAnyLegendOneColor.FindAllStringSubmatch(text, -1) {
			if nameHasWord(x, lastWord(firstWords(m[1]))) && isLegendaryCard(y) && len(y.ColorIdentity) <= 1 {
				return true, true
			}
		}
		for _, m := range variantAlongside.FindAllStringSubmatch(text, -1) {
			self, other := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
			if nameHasWord(x, lastWord(self)) && nameHasWord(y, lastWord(other)) {
				return true, false
			}
		}
	}
	if hasVariantKeyword(x, variantLegendaryPartner) && isCreatureCard(y) {
		return true, true
	}
	if hasVariantKeyword(x, variantCreateCharacter) && isCreatureCard(y) && !isLegendaryCard(y) {
		return true, true
	}
	// "Ready to run (You can have two commanders if both have ready to run.)":
	// the pair needs the word on both, and each is a commander on its own
	// legendary creature type line, so nothing is made eligible.
	if hasVariantKeyword(x, variantReadyToRun) && hasVariantKeyword(y, variantReadyToRun) {
		return true, false
	}
	// Precious lets a card that is no commander by itself be the second.
	if hasVariantKeyword(x, variantPrecious) && isLegendaryNoncreatureArtifact(y) {
		return true, true
	}
	return false, false
}

// firstWords is a card's short name: its name before the first comma
// ("Barce" from "Barce, Friend Finder").
func firstWords(s string) string {
	if i := strings.Index(s, ","); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

// lastWord is the last word of a short name ("Kynaios", "King Tiro").
func lastWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return s
	}
	return f[len(f)-1]
}

// variantPaired reports whether a commander-rule variant on either card
// lets a and b be the deck's two commanders.
func variantPaired(a, b cards.Card) bool {
	if ok, _ := variantGrants(a, b); ok {
		return true
	}
	ok, _ := variantGrants(b, a)
	return ok
}

// variantEligible reports whether the other commander's clause makes `c`
// eligible to be a commander whatever its type line: the creature a
// legendary partner or a Create a Character Background promotes, or "a
// Nissa card" Gruulfriends names. Only for a deck of exactly two.
func variantEligible(commanders []cards.Card, c cards.Card) bool {
	if len(commanders) != 2 {
		return false
	}
	other := commanders[0]
	if other.Name == c.Name && other.OracleID == c.OracleID {
		other = commanders[1]
	}
	_, eligible := variantGrants(other, c)
	return eligible
}
