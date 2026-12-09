package game

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// card_facts_answer.go — S82 S11-15 (#6479, owner answer Q32 (a)): the
// structured answer of The Fact Checker,
//
//	"They tell you its mana cost, type line, power, and toughness."
//
// The owner chose a closed answer over free text: a mana cost built from
// mana symbols, a type line from a typeahead over the type lines Scryfall
// prints, and two numbers, each of which may be "none". It is the S8-35
// word prompt (word_prompt.go) over a third vocabulary,
// WordVocabularyCardFacts, so it adds no prompt kind and no wire field:
// the answer is one `word` of four parts joined by CardFactsSeparator,
// which the server parses (ParseCardFactsAnswer) and stores in its
// canonical spelling. A part the chooser leaves blank reads as "none".
//
// What the engine compares against is the card's; the comparison is the
// card's own (CardFactsAnswer.Matches), so every reader judges the same.

// WordVocabularyCardFacts is "tell its mana cost, type line, power and
// toughness": four facts about a card, answered together.
const WordVocabularyCardFacts = "card_facts"

// CardFactsSeparator joins the four parts of a card-facts answer:
// mana cost, type line, power, toughness.
const CardFactsSeparator = " | "

// CardFactsNone is the part that says the card has no such fact (no
// mana cost, no power, no toughness).
const CardFactsNone = "none"

// TypeLineSource is the card database's vocabulary of type lines: every
// type line Scryfall prints, each face's on its own. Installed by the
// server (deck.Collection); nil in a bare engine.
type TypeLineSource interface {
	// CanonicalTypeLine returns the database's spelling of `line`,
	// compared case-insensitively with dashes and spaces normalised.
	CanonicalTypeLine(line string) (string, bool)
	// SearchTypeLines returns up to `limit` type lines containing `q`,
	// best match first (exact, then prefix, then contains).
	SearchTypeLines(q string, limit int) []string
}

// TypeLines is the installed source, or nil when the server runs with no
// card index. A package hook, never a field of Game.
var TypeLines TypeLineSource

// CardFactsAnswer is a parsed card-facts answer. ManaCost is "" for
// "none" (no mana cost), otherwise the symbols as given ("{1}{W}{U}").
// Power and Toughness are nil for "none".
type CardFactsAnswer struct {
	ManaCost         string
	TypeLine         string
	Power, Toughness *int
}

// cardFactsSymbol is one mana symbol a printed cost can carry: a colour,
// colourless, snow, a variable, a generic number, a hybrid (two colours,
// two and a colour, colourless and a colour) and a Phyrexian symbol,
// hybrid or not.
var cardFactsSymbol = regexp.MustCompile(`^\{(?:[WUBRGCSXYZ]|[0-9]{1,2}|[WUBRG]/[WUBRG]|[2C]/[WUBRG]|[WUBRGC]/P|[WUBRG]/[WUBRG]/P)\}$`)

// splitManaSymbols splits "{1}{W}{U}" into its symbols, or false when the
// text is not a run of symbols.
func splitManaSymbols(s string) ([]string, bool) {
	var out []string
	for s != "" {
		if s[0] != '{' {
			return nil, false
		}
		end := strings.IndexByte(s, '}')
		if end < 0 {
			return nil, false
		}
		out = append(out, strings.ToUpper(s[:end+1]))
		s = s[end+1:]
	}
	return out, true
}

// normaliseTypeLine folds case, the em dash a type line prints and runs
// of spaces, so "creature - human wizard" and "Creature — Human Wizard"
// compare equal.
func normaliseTypeLine(s string) string {
	s = strings.ReplaceAll(s, "—", "-")
	s = strings.ReplaceAll(s, "–", "-")
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// typeLineShapeOK is a bare engine's check of a typed type line: letters,
// spaces, hyphens, dashes, apostrophes, commas and full stops, as type
// lines print them.
func typeLineShapeOK(s string) bool {
	if s == "" || len(s) > MaxChosenNameLen {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !strings.ContainsRune(" -—–'’,.", r) {
			return false
		}
	}
	return true
}

// parseCardFactsNumber reads a power or toughness part: "none" (or
// blank), or a whole number from -99 to 999 (Spinal Parasite prints -1).
func parseCardFactsNumber(s string) (*int, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.EqualFold(s, CardFactsNone) {
		return nil, true
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < -99 || n > 999 {
		return nil, false
	}
	return &n, true
}

// ParseCardFactsAnswer reads a card-facts answer: four parts joined by
// CardFactsSeparator. The mana cost is "none" or a run of mana symbols;
// the type line must be one the card database prints (any shaped type
// line in a bare engine), or "none" for a card with no type line; power
// and toughness are "none" or whole numbers.
func ParseCardFactsAnswer(s string) (CardFactsAnswer, bool) {
	parts := strings.Split(s, "|")
	if len(parts) != 4 {
		return CardFactsAnswer{}, false
	}
	var a CardFactsAnswer
	mana := strings.TrimSpace(parts[0])
	if mana != "" && !strings.EqualFold(mana, CardFactsNone) {
		syms, ok := splitManaSymbols(strings.ReplaceAll(mana, " ", ""))
		if !ok || len(syms) == 0 || len(syms) > 20 {
			return CardFactsAnswer{}, false
		}
		for _, sym := range syms {
			if !cardFactsSymbol.MatchString(sym) {
				return CardFactsAnswer{}, false
			}
		}
		a.ManaCost = strings.Join(syms, "")
	}
	line := strings.Join(strings.Fields(parts[1]), " ")
	switch {
	case line == "" || strings.EqualFold(line, CardFactsNone):
	case TypeLines != nil:
		canonical, ok := TypeLines.CanonicalTypeLine(line)
		if !ok {
			return CardFactsAnswer{}, false
		}
		a.TypeLine = canonical
	case typeLineShapeOK(line):
		a.TypeLine = line
	default:
		return CardFactsAnswer{}, false
	}
	var ok bool
	if a.Power, ok = parseCardFactsNumber(parts[2]); !ok {
		return CardFactsAnswer{}, false
	}
	if a.Toughness, ok = parseCardFactsNumber(parts[3]); !ok {
		return CardFactsAnswer{}, false
	}
	return a, true
}

// String spells the answer in its canonical form, the one stored and
// logged.
func (a CardFactsAnswer) String() string {
	part := func(s string) string {
		if s == "" {
			return CardFactsNone
		}
		return s
	}
	num := func(n *int) string {
		if n == nil {
			return CardFactsNone
		}
		return strconv.Itoa(*n)
	}
	return strings.Join([]string{part(a.ManaCost), part(a.TypeLine), num(a.Power), num(a.Toughness)}, CardFactsSeparator)
}

// SameTypeLine reports whether two type lines are the same, ignoring
// case, dash style and spacing.
func SameTypeLine(a, b string) bool {
	return normaliseTypeLine(a) == normaliseTypeLine(b)
}

// FrontTypeLine is the type line a card has in a library: the front
// face's of a card whose type line names two faces ("A // B"). A split
// card has both halves' (CR 709.4c), so its whole line is kept.
func FrontTypeLine(c Card) string {
	line := c.TypeLine
	if IsSplitCard(c) {
		if line == "" {
			names := make([]string, len(c.Faces))
			for i, f := range c.Faces {
				names[i] = f.TypeLine
			}
			line = strings.Join(names, " // ")
		}
		return line
	}
	if i := strings.Index(line, " // "); i >= 0 {
		line = line[:i]
	}
	return line
}

// FrontManaCost is the mana cost a card has in a library: the front
// face's of a card whose cost names two faces. A split card's is the
// combined cost of its two halves (CR 709.4b).
func FrontManaCost(c Card) string {
	cost := c.ManaCost
	if IsSplitCard(c) {
		var b strings.Builder
		for _, f := range c.Faces {
			b.WriteString(f.ManaCost)
		}
		return b.String()
	}
	if i := strings.Index(cost, " // "); i >= 0 {
		cost = cost[:i]
	}
	return cost
}
