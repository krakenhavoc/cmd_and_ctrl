package game

import (
	"reflect"
	"strconv"
	"strings"
)

// printed_abilities.go — which catalog rows make up each PRINTED ability
// of a card (S82 GAP12, #6479). The Whiteboarder is the card that asks:
// "Whenever you cast a creature spell, note its power, toughness, or one
// of its abilities" and "It has noted power and toughness and up to two
// noted abilities."
//
// # The problem
//
// CR 113.2c: "each paragraph break in a card's text marks a separate
// ability", and keyword abilities strung together on one line are each
// an ability. The catalog does not file a card that way: a definition is
// rows by KIND (Triggered, Activated, ManaAbilities, Static,
// Replacements, and many narrower slots), a printed static can be
// several Static rows (one per layer) plus a replacement, and printed
// keywords ride the ability list rather than a row. Nothing said which
// rows are "one of its abilities", so one could be neither offered nor
// lent whole.
//
// # The grouping
//
// A PrintedAbility is one paragraph (or one keyword of a keyword line)
// with the rows that implement it: PrintedAbilityRows, row indexes into
// the definition's five row slots. It is DATA, answered two ways:
//
//   - Declared. A definition may list PrintedAbilityRows itself
//     (CardDef.PrintedAbilityRows), one entry per non-keyword paragraph
//     in printed order. That is the way to file a card the derivation
//     below cannot read.
//   - Derived. Otherwise PrintedAbilitiesOf derives the grouping from
//     the card's Oracle text, but only where the answer is forced: each
//     non-keyword paragraph is classed as triggered (When / Whenever /
//     At, after any ability word), activated ("cost: effect"; a mana
//     ability when the effect adds mana) or static, and each class must
//     have at most one paragraph and exactly as many rows of its kind
//     (Static and Replacements together for the static paragraph). A
//     definition that fills any slot outside the five row slots, or
//     whose counts disagree in any class, has no derived grouping
//     (ok = false): a row the engine wrote for a keyword (cycling,
//     ninjutsu, a triggered keyword's row) is a row no paragraph claims,
//     so the counts catch it. Nothing is guessed from row order or from
//     a row's label.
//
// # Lending one
//
// A printed ability is lent as a granted-ability PART, as copy_grants.go
// and triggers_of_key.go lend theirs: PrintedAbilityPart names the
// lender's catalog key and the rows, and the catalog answers it with
// PrintedAbilityPartDef, a definition holding those rows and nothing
// else. Carried on Card.GrantedAbilities it is part of the object's own
// text (a token created "with" the ability, CR 111.3); carried as a
// layer-6 grant it is a granted ability. The rows are encoded in the key
// itself, so resolving it needs no Oracle text and no game. Triggered
// rows keep the lender's catalog stamp (IdentifyCatalogRows), so a
// trigger harvested off the borrower is keyed own:<i> under the lender's
// key and restores with no new effect key, exactly as a "triggers of"
// part's do. A keyword ability is lent as its token on the ability
// list, which is how every other grant gives a keyword.
//
// Nothing is stored on the Game and no func is reachable from it: the
// grouping is a pure function of a definition and a string, and the
// part is a string on a field the snapshot already carries.

// PrintedAbilityRows names the rows of one printed ability: indexes into
// a definition's Triggered, Activated, ManaAbilities, Static and
// Replacements. The zero value names no row.
type PrintedAbilityRows struct {
	Triggered    []int
	Activated    []int
	Mana         []int
	Static       []int
	Replacements []int
}

// empty reports whether the entry names no row at all.
func (r PrintedAbilityRows) empty() bool {
	return len(r.Triggered)+len(r.Activated)+len(r.Mana)+len(r.Static)+len(r.Replacements) == 0
}

// PrintedAbility is one printed ability of a card (CR 113.2c): its text
// as printed (reminder text cut), and either the keyword token it is
// (Keyword, lent on the ability list) or the rows that implement it.
type PrintedAbility struct {
	Text    string
	Keyword string
	Rows    PrintedAbilityRows
}

// paragraphClass is how a non-keyword paragraph reads.
type paragraphClass int

const (
	paragraphStatic paragraphClass = iota
	paragraphTriggered
	paragraphActivated
	paragraphMana
)

// printedParagraph is one paragraph of rules text: a keyword line's
// tokens, or a non-keyword paragraph's class.
type printedParagraph struct {
	text     string
	keywords []string
	parts    []string
	class    paragraphClass
}

// PrintedAbilitiesOf groups a definition's rows into the printed
// abilities of `text` (one face's Oracle text), in printed order. ok is
// false when the grouping is not known: the definition declares none and
// the text does not force one (see the file comment), or a declared one
// does not fit the text. A vanilla text has no abilities and is ok.
func PrintedAbilitiesOf(d *CardDef, text string) ([]PrintedAbility, bool) {
	paras := splitPrintedParagraphs(text)
	var rules []printedParagraph
	for _, p := range paras {
		if p.keywords == nil {
			rules = append(rules, p)
		}
	}
	var rows []PrintedAbilityRows
	if len(rules) > 0 {
		if d == nil {
			return nil, false
		}
		var ok bool
		if rows, ok = declaredPrintedRows(d, len(rules)); !ok {
			if rows, ok = derivedPrintedRows(d, rules, len(rules) < len(paras)); !ok {
				return nil, false
			}
		}
	}
	var out []PrintedAbility
	for _, p := range paras {
		if p.keywords == nil {
			out = append(out, PrintedAbility{Text: p.text, Rows: rows[0]})
			rows = rows[1:]
			continue
		}
		for i, kw := range p.keywords {
			out = append(out, PrintedAbility{Text: p.parts[i], Keyword: kw})
		}
	}
	return out, true
}

// declaredPrintedRows is the definition's own grouping, when it declares
// one for exactly `n` paragraphs and every index names a row once.
func declaredPrintedRows(d *CardDef, n int) ([]PrintedAbilityRows, bool) {
	if len(d.PrintedAbilityRows) == 0 || len(d.PrintedAbilityRows) != n {
		return nil, false
	}
	seen := map[[2]int]bool{}
	for _, r := range d.PrintedAbilityRows {
		for kind, idx := range [][]int{r.Triggered, r.Activated, r.Mana, r.Static, r.Replacements} {
			limit := rowCount(d, kind)
			for _, i := range idx {
				if i < 0 || i >= limit || seen[[2]int{kind, i}] {
					return nil, false
				}
				seen[[2]int{kind, i}] = true
			}
		}
	}
	return d.PrintedAbilityRows, true
}

// rowCount is the number of rows of one kind, in PrintedAbilityRows'
// field order.
func rowCount(d *CardDef, kind int) int {
	switch kind {
	case 0:
		return len(d.Triggered)
	case 1:
		return len(d.Activated)
	case 2:
		return len(d.ManaAbilities)
	case 3:
		return len(d.Static)
	default:
		return len(d.Replacements)
	}
}

// derivedPrintedRows is the forced grouping: at most one paragraph of
// each class, each with exactly the rows of its kind, and nothing in any
// slot outside the five.
func derivedPrintedRows(d *CardDef, rules []printedParagraph, keywordLine bool) ([]PrintedAbilityRows, bool) {
	if !onlyRowSlots(d) || hasKeywordRow(d) {
		return nil, false
	}
	var count [4]int
	for _, p := range rules {
		count[p.class]++
	}
	statics := len(d.Static) + len(d.Replacements)
	if count[paragraphTriggered] != len(d.Triggered) || count[paragraphTriggered] > 1 ||
		count[paragraphActivated] != len(d.Activated) || count[paragraphActivated] > 1 ||
		count[paragraphMana] != len(d.ManaAbilities) || count[paragraphMana] > 1 ||
		count[paragraphStatic] > 1 || (count[paragraphStatic] == 1) != (statics > 0) {
		return nil, false
	}
	// Beside a keyword line, a second static row or a replacement may
	// be that keyword's own (many keywords are unmarked catalog rows:
	// ADR 0155's 2026-12-09 (2) amendment), which the static paragraph
	// must not absorb. One static row is the paragraph's.
	if keywordLine && (len(d.Static) > 1 || len(d.Replacements) > 0) {
		return nil, false
	}
	out := make([]PrintedAbilityRows, len(rules))
	for i, p := range rules {
		switch p.class {
		case paragraphTriggered:
			out[i].Triggered = []int{0}
		case paragraphActivated:
			out[i].Activated = []int{0}
		case paragraphMana:
			out[i].Mana = []int{0}
		default:
			out[i].Static = indexes(len(d.Static))
			out[i].Replacements = indexes(len(d.Replacements))
		}
	}
	return out, true
}

// hasKeywordRow reports whether the definition has a row the catalog
// marks as a keyword ability's own (a triggered keyword, a keyword
// static, cycling, equip and their kin): its keyword line claims it,
// so no derived paragraph may.
func hasKeywordRow(d *CardDef) bool {
	for _, r := range d.Triggered {
		if r.Keyword != "" {
			return true
		}
	}
	for _, r := range d.Static {
		if len(r.Keywords) > 0 {
			return true
		}
	}
	for _, r := range d.Activated {
		if r.Cycling || r.Equip || r.Ninjutsu || r.Unearth || r.Reconfigure || r.ClassLevel || r.Boast || r.PowerUp {
			return true
		}
	}
	return false
}

// indexes is 0..n-1, nil for n == 0.
func indexes(n int) []int {
	if n == 0 {
		return nil
	}
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// printedAbilityNeutralSlots are the CardDef slots a derived grouping
// may ignore: the five row slots it groups, the printed keywords (the
// ability list, grouped by the keyword lines), the declared grouping
// itself, and data that is not an ability (an AI purpose, display text).
var printedAbilityNeutralSlots = map[string]bool{
	"Triggered": true, "Activated": true, "ManaAbilities": true, "Static": true, "Replacements": true,
	"PrintedKeywords": true, "PrintedAbilityRows": true, "Purpose": true, "GrantText": true, "TokenText": true,
}

// onlyRowSlots reports whether every CardDef slot outside
// printedAbilityNeutralSlots is its zero value: a definition whose
// abilities live only in rows the grouping can name.
func onlyRowSlots(d *CardDef) bool {
	v := reflect.ValueOf(d).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() || printedAbilityNeutralSlots[f.Name] {
			continue
		}
		if !v.Field(i).IsZero() {
			return false
		}
	}
	return true
}

// splitPrintedParagraphs cuts rules text into its paragraphs (CR
// 113.2c), reminder text removed and empty paragraphs dropped. A
// paragraph whose every comma- or semicolon-separated item is a keyword
// the engine knows is a keyword line; any other is classed.
func splitPrintedParagraphs(text string) []printedParagraph {
	var out []printedParagraph
	for _, raw := range strings.Split(stripReminderText(text), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if kws, parts, ok := keywordLineAbilities(line); ok {
			out = append(out, printedParagraph{text: line, keywords: kws, parts: parts})
			continue
		}
		out = append(out, printedParagraph{text: line, class: classifyParagraph(line)})
	}
	return out
}

// keywordLineAbilities reads a keyword line: every item a keyword the
// engine knows, one token per ability (CR 702.16g: "protection from
// Demons and from Dragons" is two). parts is each ability's printed
// text, aligned with the tokens.
func keywordLineAbilities(line string) (kws, parts []string, ok bool) {
	items := KeywordLineParts(line)
	if strings.HasSuffix(line, ".") {
		return nil, nil, false
	}
	for _, it := range items {
		toks, known := CanonicalKeywords(it)
		if !known {
			return nil, nil, false
		}
		for _, tok := range toks {
			kws = append(kws, tok)
			if len(toks) == 1 {
				parts = append(parts, strings.TrimSpace(it))
			} else {
				parts = append(parts, tok)
			}
		}
	}
	return kws, parts, len(kws) > 0
}

// classifyParagraph classes a non-keyword paragraph. An ability word
// ("Landfall — ") is dropped first (CR 207.2c: it has no rules
// meaning).
func classifyParagraph(line string) paragraphClass {
	body := line
	if word, rest, ok := strings.Cut(line, " — "); ok && !strings.ContainsAny(word, "{:.\"") && len(strings.Fields(word)) <= 4 {
		body = rest
	}
	for _, p := range []string{"When ", "Whenever ", "At "} {
		if strings.HasPrefix(body, p) {
			return paragraphTriggered
		}
	}
	if cost, effect, ok := strings.Cut(body, ": "); ok && !strings.ContainsAny(cost, "\".") {
		if strings.HasPrefix(effect, "Add ") {
			return paragraphMana
		}
		return paragraphActivated
	}
	return paragraphStatic
}

// PrintedAbilityPartPrefix marks a granted-ability part as "one printed
// ability of the card whose catalog key follows the rows". It carries
// GrantKeyPrefix, so GrantKey leaves it alone.
const PrintedAbilityPartPrefix = GrantKeyPrefix + "printed-ability:"

// PrintedAbilityPart is the part for the printed ability `rows` of the
// card whose catalog key is `key` (a grant riding on that key is not the
// card's text and is dropped). Empty for an empty key or no rows: a
// keyword ability is lent as its token, not a part.
//
// The rows are written "t0.a1.m0.s0.r2" (kind letter and index, in
// PrintedAbilityRows' field order), so the part says what it lends.
func PrintedAbilityPart(key string, rows PrintedAbilityRows) string {
	base := BaseCatalogKey(key)
	if base == "" || rows.empty() {
		return ""
	}
	var b strings.Builder
	b.WriteString(PrintedAbilityPartPrefix)
	first := true
	for kind, idx := range [][]int{rows.Triggered, rows.Activated, rows.Mana, rows.Static, rows.Replacements} {
		for _, i := range idx {
			if !first {
				b.WriteByte('.')
			}
			first = false
			b.WriteByte(printedRowLetters[kind])
			b.WriteString(strconv.Itoa(i))
		}
	}
	b.WriteByte(':')
	b.WriteString(base)
	return b.String()
}

// printedRowLetters are the kind letters of PrintedAbilityPart, in
// PrintedAbilityRows' field order.
const printedRowLetters = "tamsr"

// PrintedAbilityPartLender reads a PrintedAbilityPart: the lender's
// catalog key and the rows. ok is false for any other key.
func PrintedAbilityPartLender(part string) (key string, rows PrintedAbilityRows, ok bool) {
	rest, found := strings.CutPrefix(part, PrintedAbilityPartPrefix)
	if !found {
		return "", PrintedAbilityRows{}, false
	}
	spec, key, found := strings.Cut(rest, ":")
	if !found || key == "" || spec == "" {
		return "", PrintedAbilityRows{}, false
	}
	for _, item := range strings.Split(spec, ".") {
		if len(item) < 2 {
			return "", PrintedAbilityRows{}, false
		}
		kind := strings.IndexByte(printedRowLetters, item[0])
		i, err := strconv.Atoi(item[1:])
		if kind < 0 || err != nil || i < 0 {
			return "", PrintedAbilityRows{}, false
		}
		switch kind {
		case 0:
			rows.Triggered = append(rows.Triggered, i)
		case 1:
			rows.Activated = append(rows.Activated, i)
		case 2:
			rows.Mana = append(rows.Mana, i)
		case 3:
			rows.Static = append(rows.Static, i)
		default:
			rows.Replacements = append(rows.Replacements, i)
		}
	}
	return key, rows, true
}

// PrintedAbilityPartDef is the definition a PrintedAbilityPart resolves
// to: the lender's named rows and nothing else, with `text` as the line
// a player reads. Replacements are carried as GrantedReplacements, the
// slot a part's replacements merge from (copy_grants.go). Triggered rows
// keep the lender's catalog stamp, so the result is NOT passed to
// IdentifyCatalogRows. Nil for a nil lender or an index the lender does
// not have.
func PrintedAbilityPartDef(lender *CardDef, rows PrintedAbilityRows, text string) *CardDef {
	if lender == nil || rows.empty() {
		return nil
	}
	d := &CardDef{GrantText: text}
	for _, i := range rows.Triggered {
		if i >= len(lender.Triggered) {
			return nil
		}
		d.Triggered = append(d.Triggered, lender.Triggered[i])
	}
	for _, i := range rows.Activated {
		if i >= len(lender.Activated) {
			return nil
		}
		d.Activated = append(d.Activated, lender.Activated[i])
	}
	for _, i := range rows.Mana {
		if i >= len(lender.ManaAbilities) {
			return nil
		}
		d.ManaAbilities = append(d.ManaAbilities, lender.ManaAbilities[i])
	}
	for _, i := range rows.Static {
		if i >= len(lender.Static) {
			return nil
		}
		d.Static = append(d.Static, lender.Static[i])
	}
	for _, i := range rows.Replacements {
		if i >= len(lender.Replacements) {
			return nil
		}
		d.GrantedReplacements = append(d.GrantedReplacements, lender.Replacements[i])
	}
	return d
}

// PrintedAbilitiesOfCard is PrintedAbilitiesOf for an object as it is
// where it is: its own printed text (a face-down object has none, CR
// 708.2a) and its catalog definition. parts[i] lends abilities[i]: a
// PrintedAbilityPart for a rows ability, "" for a keyword (lent as its
// token). ok is false when the grouping is not known.
func PrintedAbilitiesOfCard(c Card) (abilities []PrintedAbility, parts []string, ok bool) {
	if c.FaceDown {
		return nil, nil, true
	}
	key := BaseCatalogKey(underlyingTextKeyOf(&c))
	abilities, ok = PrintedAbilitiesOf(catalogDef(key), RulesTextOf(&c))
	if !ok {
		return nil, nil, false
	}
	parts = make([]string, len(abilities))
	for i, a := range abilities {
		if a.Keyword != "" {
			continue
		}
		if parts[i] = PrintedAbilityPart(key, a.Rows); parts[i] == "" {
			return nil, nil, false
		}
	}
	return abilities, parts, true
}
