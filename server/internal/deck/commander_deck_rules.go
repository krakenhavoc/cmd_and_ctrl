package deck

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// commander_deck_rules.go — S82 GAP8 seam S8-14 (#6479): more deck-construction
// rules a commander prints, accepted as each card says (owner answer Q7 (a)).
// Like rulebreaker.go and commander_variants.go they are read off the
// commander's oracle text (CR 903.3a: such an ability "modifies the rules for
// deck construction, and it functions before the game begins"), so the cards
// are the table and not a list here:
//
//   - "Rulebreaker — If Arvad of the Weatherlight is your Commander, you may
//     include legendary permanents of any color in your deck regardless of
//     color identity." The classes printed are "legendary permanents"
//     (Arvad), "creature cards of power 4 or greater" (Hadran, Naya
//     Sunseeder) and "instant and sorcery cards" (Daxiver, Izzet
//     Electromancer).
//   - "If The Paradise Bird is your commander, your deck can include cards of
//     any color identity."
//   - "If The Covert Blue Mage is your commander, your starting deck can
//     contain any number of cards beyond the maximum deck size": no maximum,
//     as Whtz's rulebreaker.
//   - "As long as Mister Cheddar is your commander, Sliver cards in your deck
//     have "Your deck may contain any number of this card."": the singleton
//     rule (CR 903.5b) does not count cards of that subtype.
//   - "Partner with Knight (You may select any legendary Knight to be this
//     creature's partner. ...)" is commander_variants.go's pair rule.
//
// A sentence this file does not recognise grants nothing: the strict
// direction.

var (
	// commanderAnyColorClass is "If <Name> is your Commander, you may include
	// <class> of any color in your deck regardless of color identity".
	commanderAnyColorClass = regexp.MustCompile(`(?i)is your commander, you may include (.+?) of any colou?r in your deck regardless of colou?r identity`)
	// commanderAnyIdentity is "If <Name> is your commander, your deck can
	// include cards of any color identity."
	commanderAnyIdentity = regexp.MustCompile(`(?i)is your commander, your deck can include cards of any colou?r identity`)
	// commanderNoMaximum is "If <Name> is your commander, your starting deck
	// can contain any number of cards beyond the maximum deck size".
	commanderNoMaximum = regexp.MustCompile(`(?i)is your commander, your starting deck can contain any number of cards beyond the maximum deck size`)
	// commanderAnyNumberOfType is "As long as <Name> is your commander, <Type>
	// cards in your deck have "Your deck may contain any number of this
	// card.""
	// commanderMinDeckSize is "If <Name> is your commander, your minimum
	// deck size is N" (The Zonian Brawler, S82 seam S10-20, owner answer
	// Q27 (a)): N in place of Commander's 100 as the minimum; the maximum
	// stays 100.
	commanderMinDeckSize     = regexp.MustCompile(`(?i)is your commander, your minimum deck size is (\d+)`)
	commanderAnyNumberOfType = regexp.MustCompile(`(?i)is your commander, (\w+) cards in your deck have ["“]Your deck may contain any number of this card`)
	// commanderFoodMakers is The Waffle Restaurant's "<Name> can be your
	// commander. If it is, your deck can contain any basic land cards and
	// cards of any color identity that can create Food tokens." (S82 GAP10
	// seam S10-11, owner answer Q24 (a)).
	commanderFoodMakers = regexp.MustCompile(`(?i)if it is, your deck can contain any basic land cards and cards of any colou?r identity that can create Food tokens`)
)

// The identity classes commanderAnyColorClass names.
const (
	anyColorLegendaryPermanents = "legendary permanents"
	anyColorBigCreatures        = "creature cards of power 4 or greater"
	anyColorInstantsSorceries   = "instant and sorcery cards"
	// anyColorMinPower is Hadran's "power 4 or greater".
	anyColorMinPower = 4
)

// commanderDeckRules is what a deck's commanders let it hold under this file.
type commanderDeckRules struct {
	anyIdentity           bool
	noMaxDeckSize         bool
	legendaryPermanents   bool
	bigCreatures          bool
	instantsAndSorceries  bool
	anyNumberWithSubtypes []string
	// anyNumberNamed are the names a commander's "your deck may have any
	// number of cards named A, B, and C" lets the deck repeat (The
	// Wondrous Architect, S82 seam S9-07).
	anyNumberNamed []string
	// basicsAndFoodMakers is The Waffle Restaurant's rule: basic land cards
	// and cards that can create Food tokens (CanCreateFoodTokens), of any
	// colour identity.
	basicsAndFoodMakers bool

	// minDeckSize is a commander's "your minimum deck size is N" (The
	// Zonian Brawler); zero is Commander's own minimum. The smallest wins.
	minDeckSize int
}

func commanderDeckRulesOf(commanders []cards.Card) commanderDeckRules {
	var r commanderDeckRules
	for _, cmd := range commanders {
		for _, text := range oracleTexts(cmd) {
			if commanderAnyIdentity.MatchString(text) {
				r.anyIdentity = true
			}
			if commanderNoMaximum.MatchString(text) {
				r.noMaxDeckSize = true
			}
			if commanderFoodMakers.MatchString(text) {
				r.basicsAndFoodMakers = true
			}
			if m := commanderMinDeckSize.FindStringSubmatch(text); m != nil {
				if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && (r.minDeckSize == 0 || n < r.minDeckSize) {
					r.minDeckSize = n
				}
			}
			for _, m := range commanderAnyColorClass.FindAllStringSubmatch(text, -1) {
				switch strings.ToLower(strings.TrimSpace(m[1])) {
				case anyColorLegendaryPermanents:
					r.legendaryPermanents = true
				case anyColorBigCreatures:
					r.bigCreatures = true
				case anyColorInstantsSorceries:
					r.instantsAndSorceries = true
				}
			}
			for _, m := range commanderAnyNumberOfType.FindAllStringSubmatch(text, -1) {
				r.anyNumberWithSubtypes = append(r.anyNumberWithSubtypes, m[1])
			}
			for _, m := range commanderAnyNumberNamed.FindAllStringSubmatch(text, -1) {
				r.anyNumberNamed = append(r.anyNumberNamed, splitNameList(m[1])...)
			}
		}
	}
	return r
}

// identityExempt reports whether c may be in the deck whatever its colour
// identity under these rules.
func (r commanderDeckRules) identityExempt(c cards.Card) bool {
	switch {
	case r.anyIdentity:
		return true
	case r.legendaryPermanents && isLegendaryPermanentCard(c):
		return true
	case r.bigCreatures && isCreatureCardWithPowerAtLeast(c, anyColorMinPower):
		return true
	case r.instantsAndSorceries && isInstantOrSorcery(c):
		return true
	case r.basicsAndFoodMakers && (isBasicLand(c) || CanCreateFoodTokens(c)):
		return true
	}
	return false
}

// HasFoodMakersDeckRule reports whether c prints The Waffle Restaurant's
// deck rule ("cards of any color identity that can create Food tokens").
func HasFoodMakersDeckRule(c cards.Card) bool {
	for _, text := range oracleTexts(c) {
		if commanderFoodMakers.MatchString(text) {
			return true
		}
	}
	return false
}

// symbolColorIdentity is CR 903.4's colour identity read off the card itself:
// the colours of the mana symbols in its mana costs and rules text, and its
// colour indicators. The Waffle Restaurant's record carries all five colours
// though it prints no coloured symbol; its own deck rule ("cards of any color
// identity that can create Food tokens") is only a rule because its identity
// is the colourless one CR 903.4 gives it, so a commander printing that rule
// is judged by this reading, in the deck check and in the game.
func symbolColorIdentity(c cards.Card) []string {
	texts := []string{c.ManaCost, c.OracleText}
	for _, f := range c.CardFaces {
		texts = append(texts, f.ManaCost, f.OracleText)
	}
	seen := map[string]bool{}
	for _, f := range c.CardFaces {
		for _, col := range f.ColorIndicator {
			seen[col] = true
		}
	}
	for _, t := range texts {
		for _, m := range manaSymbolRE.FindAllString(t, -1) {
			for _, part := range strings.Split(strings.ToUpper(strings.Trim(m, "{}")), "/") {
				if strings.Contains("WUBRG", part) && len(part) == 1 {
					seen[part] = true
				}
			}
		}
	}
	var out []string
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		if seen[col] {
			out = append(out, col)
		}
	}
	return out
}

// commanderColorIdentity is the colour identity a commander counts with:
// its record's, or symbolColorIdentity for one printing the Food-makers rule.
func commanderColorIdentity(c cards.Card) []string {
	if HasFoodMakersDeckRule(c) {
		return symbolColorIdentity(c)
	}
	return c.ColorIdentity
}

// anyNumber reports whether c is a card the commander lets the deck hold any
// number of (Mister Cheddar's Slivers).
func (r commanderDeckRules) anyNumber(c cards.Card) bool {
	for _, name := range r.anyNumberNamed {
		if strings.EqualFold(c.Name, name) {
			return true
		}
	}
	for _, sub := range r.anyNumberWithSubtypes {
		if cardHasSubtype(c, sub) {
			return true
		}
	}
	return false
}

// frontTypeLine is the card's type line as it is in the deck: the front
// face's for a card with faces.
func frontTypeLine(c cards.Card) string {
	if c.TypeLine == "" && len(c.CardFaces) > 0 {
		return c.CardFaces[0].TypeLine
	}
	if i := strings.Index(c.TypeLine, " // "); i >= 0 {
		return c.TypeLine[:i]
	}
	return c.TypeLine
}

// isLegendaryPermanentCard is a legendary card whose front face has a
// permanent card type (CR 110.4a).
func isLegendaryPermanentCard(c cards.Card) bool {
	types, _ := splitTypeLine(frontTypeLine(c))
	if !strings.Contains(types, "Legendary") {
		return false
	}
	for _, t := range []string{"Artifact", "Battle", "Creature", "Enchantment", "Land", "Planeswalker"} {
		if strings.Contains(types, t) {
			return true
		}
	}
	return false
}

// isCreatureCardWithPowerAtLeast is a creature card whose printed power is a
// number of at least n. A power that is not a number ("*") is not read as
// one: the strict direction.
func isCreatureCardWithPowerAtLeast(c cards.Card, n int) bool {
	types, _ := splitTypeLine(frontTypeLine(c))
	if !strings.Contains(types, "Creature") {
		return false
	}
	pow := c.Power
	if pow == "" && len(c.CardFaces) > 0 {
		pow = c.CardFaces[0].Power
	}
	v, err := strconv.Atoi(strings.TrimSpace(pow))
	return err == nil && v >= n
}

// cardHasSubtype reports whether one of c's type lines holds the subtype.
func cardHasSubtype(c cards.Card, sub string) bool {
	for _, line := range typeLines(c) {
		_, subs := splitTypeLine(line)
		for _, s := range strings.Fields(subs) {
			if strings.EqualFold(s, sub) {
				return true
			}
		}
	}
	return false
}

// commanderAnyNumberNamed is The Wondrous Architect's "If <Name> is your
// commander, your deck may have any number of cards named A, B, and C."
var commanderAnyNumberNamed = regexp.MustCompile(`is your commander, your deck may have any number of cards named ([^.]+)\.`)

// splitNameList reads "A, B, and C" (or "A and B") into its names.
func splitNameList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		for _, name := range strings.Split(part, " and ") {
			name = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(name), "and "))
			if name != "" {
				out = append(out, name)
			}
		}
	}
	return out
}
