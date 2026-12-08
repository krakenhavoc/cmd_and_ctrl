package effects

import (
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printed_token_match.go — S82 GAP10 seam S10-11 (#6479): a printed token
// card (game.PrintedToken, from Scryfall's all_parts) matched to the C2
// token templates that make it, so "create a token of the type of your
// choice that card can create" (The Traveling Postman) creates the token the
// catalog itself makes.
//
// A template matches a printed token when it has the printed name, card
// types, subtypes, colours and (for a creature) power and toughness, as
// TestRealDumpEveryTokenTemplateMatchesAPrintedToken compares them, and the
// same keywords; and it has abilities beyond its keywords exactly when the
// printed token's text does. When several templates match, one whose printed
// text is the token's own (Text, read loosely) is preferred. A printed token
// no template makes has no match: the catalog has never made it.

// PrintedTokenMatch is one C2 token a printed token is.
type PrintedTokenMatch struct {
	// ID names the template: "table:<key>" for a tokens_table.go row,
	// "token:<slug>" for a catalog template. Stable while the template's
	// key or slug is (both are on-disk identities).
	ID string
	// Card is the token, ready to mint.
	Card game.Card
}

// tokenCandidates is every template a printed token can match: the table's
// rows and the catalog's templates, in a fixed order.
func tokenCandidates() []PrintedTokenMatch {
	out := make([]PrintedTokenMatch, 0, len(TokenTable)+len(TokenTemplates))
	for _, k := range TokenKeys() {
		out = append(out, PrintedTokenMatch{ID: "table:" + k, Card: TokenCard(k)})
	}
	for _, build := range TokenTemplates {
		t := build()
		c := TokenFromCatalog(build)
		c.TokenKey = game.TokenKey(t.Slug)
		out = append(out, PrintedTokenMatch{ID: c.TokenKey, Card: c})
	}
	return out
}

// TokenMatchByID is the template a PrintedTokenMatch.ID names, or false.
func TokenMatchByID(id string) (game.Card, bool) {
	if k, ok := strings.CutPrefix(id, "table:"); ok {
		if _, known := TokenTable[k]; known {
			return TokenCard(k), true
		}
		return game.Card{}, false
	}
	for _, build := range TokenTemplates {
		if game.TokenKey(build().Slug) == id {
			return TokenFromCatalog(build), true
		}
	}
	return game.Card{}, false
}

// MatchPrintedToken is the C2 tokens a printed token is, best first (a
// template whose text is the printed text before one that only has the same
// characteristics). A vanilla printed token (keywords the engine enforces and
// nothing else) that no template matches is built from its printed
// characteristics as a table row would be ("printed:" ID). Empty when the
// catalog cannot make it.
func MatchPrintedToken(p game.PrintedToken) []PrintedTokenMatch {
	kws, ability, ok := printedTokenAbilities(p)
	if !ok {
		return nil
	}
	var exact, loose []PrintedTokenMatch
	for _, m := range tokenCandidates() {
		if p.Transforms != (m.Card.Layout == game.LayoutTransform && len(m.Card.Faces) == 2) {
			continue
		}
		if !sameTokenCharacteristics(p, m.Card) || !sameFoldSet(kws, keywordFamilies(m.Card.Keywords)) {
			continue
		}
		text := game.TokenTextForCard(m.Card)
		if (text != "") != (ability != "") {
			continue
		}
		if text != "" && looseText(text) == looseText(ability) {
			exact = append(exact, m)
		} else {
			loose = append(loose, m)
		}
	}
	if out := append(exact, loose...); len(out) > 0 || ability != "" || p.Transforms {
		return out
	}
	if c, ok := vanillaPrintedToken(p, kws); ok {
		return []PrintedTokenMatch{{ID: "printed:" + p.ScryfallID, Card: c}}
	}
	return nil
}

// printedTokenAbilities reads a printed token's text: the keyword abilities
// its keyword lines list (engine tokens, CanonicalKeywords), and the rest of
// its text with reminder text cut (what a template's Text holds). ok is
// false for a token this file does not make: an Aura, which enters attached
// to what the effect making it names or its controller chooses (CR 303.4f),
// a choice no "create a token of that type" carries.
func printedTokenAbilities(p game.PrintedToken) (kws []string, ability string, ok bool) {
	if _, _, subs := game.ParseTypeLine(p.TypeLine); slices.Contains(subs, "Aura") {
		return nil, "", false
	}
	var rest []string
	for _, line := range strings.Split(p.Text, "\n") {
		bare := strings.TrimSpace(withoutReminder(line))
		if bare == "" {
			continue
		}
		var lineKWs []string
		allKW := true
		for _, part := range game.KeywordLineParts(bare) {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			k, isKW := game.CanonicalKeywords(part)
			if !isKW {
				allKW = false
				break
			}
			lineKWs = append(lineKWs, k...)
		}
		if allKW {
			kws = append(kws, lineKWs...)
			continue
		}
		rest = append(rest, bare)
	}
	return keywordFamilies(kws), strings.Join(rest, "\n"), true
}

// withoutReminder cuts parenthesised reminder text from a line.
func withoutReminder(line string) string {
	var b strings.Builder
	depth := 0
	for _, r := range line {
		switch {
		case r == '(':
			depth++
		case r == ')' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// vanillaPrintedToken builds a printed token with no ability beyond its
// keywords, as a tokens_table.go row is: name, type line, colours, keywords,
// and a creature's power and toughness ("*" is 0: the effect that makes the
// token sets it, and this one sets nothing).
func vanillaPrintedToken(p game.PrintedToken, kws []string) (game.Card, bool) {
	if p.Name == "" || p.TypeLine == "" || strings.Contains(p.TypeLine, "//") {
		return game.Card{}, false
	}
	_, types, _ := game.ParseTypeLine(p.TypeLine)
	if len(types) == 0 || slices.Contains(types, "Planeswalker") || slices.Contains(types, "Battle") {
		return game.Card{}, false
	}
	c := game.Card{
		Name:     p.Name,
		TypeLine: p.TypeLine,
		Colors:   append([]string(nil), p.Colors...),
		Keywords: append([]string(nil), kws...),
	}
	if slices.Contains(types, "Creature") {
		c.Power, c.Toughness = printedStat(p.Power), printedStat(p.Toughness)
	}
	return c, true
}

// printedStat is a printed power or toughness as a number, "*" (and
// anything else that is not one) as 0.
func printedStat(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}

// sameTokenCharacteristics compares the printed name, card types, subtypes,
// colours, and power and toughness (a creature's). A transforming token is
// compared by its front face.
func sameTokenCharacteristics(p game.PrintedToken, c game.Card) bool {
	if p.Transforms && len(c.Faces) == 2 {
		f := c.Faces[0]
		c.Name, c.TypeLine, c.Colors = f.Name, f.TypeLine, f.Colors
	}
	if normalizedTokenName(p.Name) != normalizedTokenName(c.Name) {
		return false
	}
	_, pTypes, pSubs := game.ParseTypeLine(p.TypeLine)
	_, cTypes, cSubs := game.ParseTypeLine(c.TypeLine)
	if !sameFoldSet(pTypes, cTypes) || !sameFoldSet(pSubs, cSubs) {
		return false
	}
	if slices.Contains(cTypes, "Creature") {
		if printedStat(p.Power) != c.Power || printedStat(p.Toughness) != c.Toughness {
			return false
		}
	}
	return sameFoldSet(p.Colors, c.Colors)
}

// keywordFamilies is the lower-case keyword tokens, sorted and distinct.
func keywordFamilies(ks []string) []string {
	out := make([]string, 0, len(ks))
	for _, k := range ks {
		if k = strings.ToLower(strings.TrimSpace(k)); k != "" {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func normalizedTokenName(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// looseText is a text with case, punctuation and "this token"/"this
// creature"/"this artifact" wording evened out, for preferring the template
// whose text is the printed one.
func looseText(s string) string {
	s = strings.ToLower(s)
	for _, w := range []string{"this token", "this creature", "this artifact", "this enchantment"} {
		s = strings.ReplaceAll(s, w, "this")
	}
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '{' || r == '}')
	}), " ")
}

func sameFoldSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	as := make([]string, len(a))
	bs := make([]string, len(b))
	for i := range a {
		as[i] = strings.ToLower(a[i])
	}
	for i := range b {
		bs[i] = strings.ToLower(b[i])
	}
	slices.Sort(as)
	slices.Sort(bs)
	return slices.Equal(as, bs)
}

// TokenTypesACardCanCreate is "a token of the type of your choice that card
// can create" (The Traveling Postman): one C2 token for each printed token
// other than a copy that the catalog card with this oracle ID can create
// (OracleFacts.Tokens), the best match of each, in the database's order and
// without repeats. Empty when no card database is installed, the card makes
// no such token, or the catalog can make none of its tokens.
func TokenTypesACardCanCreate(oracleID string) []PrintedTokenMatch {
	if game.OracleTextFacts == nil || oracleID == "" {
		return nil
	}
	f, ok := game.OracleTextFacts.OracleFacts(oracleID, -1)
	if !ok {
		return nil
	}
	var out []PrintedTokenMatch
	seen := map[string]bool{}
	for _, p := range f.Tokens {
		if p.IsCopyToken() {
			continue
		}
		ms := MatchPrintedToken(p)
		if len(ms) == 0 || seen[ms[0].ID] {
			continue
		}
		seen[ms[0].ID] = true
		out = append(out, ms[0])
	}
	return out
}

// TokenTypeACardCanCreate is the token TokenTypesACardCanCreate names id for
// the card with this oracle ID, fresh to mint, or false.
func TokenTypeACardCanCreate(oracleID, id string) (game.Card, bool) {
	for _, m := range TokenTypesACardCanCreate(oracleID) {
		if m.ID == id {
			if c, ok := TokenMatchByID(id); ok {
				return c, true
			}
			return m.Card, true
		}
	}
	return game.Card{}, false
}

// DescribeTokenType is a token's name as a choice reads it: "1/1 white
// Soldier creature token", "Food token".
func DescribeTokenType(c game.Card) string {
	_, types, _ := game.ParseTypeLine(c.TypeLine)
	words := []string{}
	if slices.Contains(types, "Creature") {
		words = append(words, strconv.Itoa(c.Power)+"/"+strconv.Itoa(c.Toughness))
	}
	names := map[string]string{"W": "white", "U": "blue", "B": "black", "R": "red", "G": "green"}
	var cols []string
	for _, col := range c.Colors {
		if n, ok := names[strings.ToUpper(col)]; ok {
			cols = append(cols, n)
		}
	}
	switch {
	case len(cols) == 1:
		words = append(words, cols[0])
	case len(cols) > 1:
		words = append(words, strings.Join(cols[:len(cols)-1], ", ")+" and "+cols[len(cols)-1])
	case slices.Contains(types, "Creature"):
		words = append(words, "colorless")
	}
	words = append(words, c.Name)
	if slices.Contains(types, "Creature") {
		words = append(words, "creature")
	}
	words = append(words, "token")
	if len(c.Keywords) > 0 {
		words = append(words, "with "+strings.Join(c.Keywords, ", "))
	}
	return strings.Join(words, " ")
}
