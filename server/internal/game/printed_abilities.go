package game

import (
	"reflect"
	"strconv"
	"strings"
	"unicode"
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
	// Slots names the other CardDef slots that implement the ability
	// (a casting permission, a block rule, a cost modifier): a field
	// name, the whole field, or "Name~i", element i of a slice field.
	// The derivation never fills it; only a declared grouping does.
	// Slots may name a slot another entry names too: one slot can
	// implement two paragraphs (escape's cost and "escapes with").
	Slots []string
	// NoRows says the ability is no row or slot of the definition: it
	// works outside a game (deck construction, the draft, a second
	// commander), the engine reads it off the printed card (prototype),
	// or the card does not implement it (a card whose Completeness is
	// not Full says which in its caveats). It names nothing else, and a
	// part lends its text alone. Only a declared grouping sets it.
	NoRows bool
	// Shared says the entry's rows also implement another paragraph's
	// ability: one catalog row for a keyword and its payoff (exploit's
	// reflexive "when this creature exploits a creature" trigger,
	// tribute's "if tribute wasn't paid"). Only such an entry may name
	// a row another entry names; lent, it lends the whole row.
	Shared bool
}

// empty reports whether the entry names no row and no slot at all.
func (r PrintedAbilityRows) empty() bool {
	return len(r.Triggered)+len(r.Activated)+len(r.Mana)+len(r.Static)+len(r.Replacements)+len(r.Slots) == 0
}

// lendable reports whether the entry says what implements the ability:
// rows or slots, or NoRows and nothing else.
func (r PrintedAbilityRows) lendable() bool {
	return r.empty() == r.NoRows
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
	n := 0
	for _, p := range paras {
		if p.keywords == nil {
			n++
		}
	}
	var rows []PrintedAbilityRows
	if n > 0 {
		if d == nil {
			return nil, false
		}
		var ok bool
		if rows, ok = declaredPrintedRows(d, n); !ok {
			if rows, ok = derivedPrintedRows(d, paras); !ok {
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

// PrintedAbilityParagraphs is the rules text cut as PrintedAbilitiesOf
// cuts it: each non-keyword paragraph's text, in printed order. A
// declared grouping (CardDef.PrintedAbilityRows) has one entry per
// paragraph here; the declaration generator reads it.
func PrintedAbilityParagraphs(text string) []string {
	var out []string
	for _, p := range splitPrintedParagraphs(text) {
		if p.keywords == nil {
			out = append(out, p.text)
		}
	}
	return out
}

// PrintedAbilityKeywordTokens is every keyword token the keyword lines
// of `text` print, in order.
func PrintedAbilityKeywordTokens(text string) []string {
	var out []string
	for _, p := range splitPrintedParagraphs(text) {
		out = append(out, p.keywords...)
	}
	return out
}

// PrintedParagraphClass names how PrintedAbilitiesOf classes a
// non-keyword paragraph: "triggered", "activated", "mana" or "static".
func PrintedParagraphClass(paragraph string) string {
	return [...]string{"static", "triggered", "activated", "mana"}[classifyParagraph(paragraph)]
}

// declaredPrintedRows is the definition's own grouping, when it declares
// one for exactly `n` paragraphs, every entry names a row or a slot, and
// every index and slot names something the definition has, once.
func declaredPrintedRows(d *CardDef, n int) ([]PrintedAbilityRows, bool) {
	if len(d.PrintedAbilityRows) == 0 || len(d.PrintedAbilityRows) != n {
		return nil, false
	}
	seen := map[[2]int]bool{}
	for _, r := range d.PrintedAbilityRows {
		if !r.lendable() {
			return nil, false
		}
		for kind, idx := range [][]int{r.Triggered, r.Activated, r.Mana, r.Static, r.Replacements} {
			limit := rowCount(d, kind)
			for _, i := range idx {
				if i < 0 || i >= limit {
					return nil, false
				}
				// A row is one entry's; a Shared entry may name it too.
				if !r.Shared {
					if seen[[2]int{kind, i}] {
						return nil, false
					}
					seen[[2]int{kind, i}] = true
				}
			}
		}
		for _, s := range r.Slots {
			name, i, ok := parsePrintedSlot(s)
			if !ok || !printedSlotIn(d, name, i) {
				return nil, false
			}
		}
	}
	return d.PrintedAbilityRows, true
}

// parsePrintedSlot reads a slot name: "Name" (i = -1) or "Name~i".
func parsePrintedSlot(s string) (name string, i int, ok bool) {
	name, idx, found := strings.Cut(s, "~")
	if name == "" || !isFieldName(name) {
		return "", 0, false
	}
	if !found {
		return name, -1, true
	}
	n, err := strconv.Atoi(idx)
	if err != nil || n < 0 || strconv.Itoa(n) != idx {
		return "", 0, false
	}
	return name, n, true
}

// isFieldName: an exported Go identifier of letters and digits.
func isFieldName(s string) bool {
	if s == "" || s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// printedKeywordsSlot is the one neutral slot a declaration may name: a
// printed keyword the engine reads off the definition rather than the
// ability list ("hexproof from artifacts", "protection from
// monocolored"), whose paragraph is therefore no keyword line. A part
// lending it is marked MergedComponent, the mark under which a part's
// printed keywords merge (copy_grants.go).
const printedKeywordsSlot = "PrintedKeywords"

// printedSlotIn reports whether the definition has the slot set: an
// exported CardDef field outside printedAbilityNeutralSlots (bar
// PrintedKeywords) that is not its zero value, and for an element
// (i >= 0) a slice with element i.
func printedSlotIn(d *CardDef, name string, i int) bool {
	if name != printedKeywordsSlot && (printedAbilityNeutralSlots[name] || printedAbilityMetadataSlots[name]) {
		return false
	}
	f := reflect.ValueOf(d).Elem().FieldByName(name)
	if !f.IsValid() || f.IsZero() {
		return false
	}
	if i < 0 {
		return true
	}
	return f.Kind() == reflect.Slice && i < f.Len()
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

// derivedPrintedRows is the grouping the text forces, in three steps,
// none of which reads row order or guesses:
//
//  1. An activated row whose printed label is a paragraph's text (or
//     one keyword of it, "swampcycling {2}"), else whose cost is the
//     cost of exactly one paragraph, else whose keyword ("Specialize")
//     begins exactly one paragraph, belongs to that paragraph. A row
//     the catalog marks as a keyword's (cycling, equip, …) that no
//     paragraph claims this way leaves the grouping unknown.
//  2. A triggered row or static row the catalog marks as a keyword's
//     own belongs to that keyword: to the keyword line that prints it
//     (lent as its token, so the row is no paragraph's), or to the one
//     paragraph that begins with the keyword.
//  3. The paragraphs and rows left: at most one paragraph of each class
//     (triggered, activated, mana, static), each with exactly the rows
//     of its kind (Static and Replacements together for the static
//     paragraph), and beside a keyword line the static paragraph
//     claims one Static row and no replacement.
//
// A definition with anything in a slot outside the five (apart from
// hints that are not abilities) has no derived grouping.
func derivedPrintedRows(d *CardDef, paras []printedParagraph) ([]PrintedAbilityRows, bool) {
	if !onlyRowSlots(d) {
		return nil, false
	}
	var rules []int
	keywordLine := false
	for i, p := range paras {
		if p.keywords == nil {
			rules = append(rules, i)
		} else {
			keywordLine = true
		}
	}
	out := make([]PrintedAbilityRows, len(rules))
	claimed := make([]bool, len(rules))
	var leftAct []int
	for i, a := range d.Activated {
		if j := activatedParagraph(a.Label, paras, rules); j >= 0 {
			out[j].Activated = append(out[j].Activated, i)
			claimed[j] = true
			continue
		}
		if a.Cycling || a.Equip || a.Ninjutsu || a.Unearth || a.Reconfigure || a.ClassLevel || a.Boast || a.PowerUp {
			return nil, false
		}
		leftAct = append(leftAct, i)
	}
	var leftTrig []int
	for i, r := range d.Triggered {
		if r.Keyword == "" {
			leftTrig = append(leftTrig, i)
			continue
		}
		j, ok := keywordRowParagraph(r.Keyword, paras, rules)
		if !ok {
			return nil, false
		}
		if j >= 0 {
			out[j].Triggered = append(out[j].Triggered, i)
			claimed[j] = true
		}
	}
	var leftStatic []int
	for i, r := range d.Static {
		if len(r.Keywords) == 0 {
			leftStatic = append(leftStatic, i)
			continue
		}
		owner := -1
		for _, kw := range r.Keywords {
			j, ok := keywordRowParagraph(kw, paras, rules)
			if !ok || (owner >= 0 && j != owner) {
				return nil, false
			}
			owner = j
		}
		if owner >= 0 {
			out[owner].Static = append(out[owner].Static, i)
			claimed[owner] = true
		}
	}
	var count [4]int
	for j, pi := range rules {
		if !claimed[j] {
			count[paras[pi].class]++
		}
	}
	statics := len(leftStatic) + len(d.Replacements)
	if count[paragraphTriggered] != len(leftTrig) || count[paragraphTriggered] > 1 ||
		count[paragraphActivated] != len(leftAct) || count[paragraphActivated] > 1 ||
		count[paragraphMana] != len(d.ManaAbilities) || count[paragraphMana] > 1 ||
		count[paragraphStatic] > 1 || (count[paragraphStatic] == 1) != (statics > 0) {
		return nil, false
	}
	// Beside a keyword line, a second static row or a replacement may
	// be that keyword's own (many keywords are unmarked catalog rows:
	// ADR 0155's 2026-12-09 (2) amendment), which the static paragraph
	// must not absorb. One static row is the paragraph's.
	if keywordLine && (len(leftStatic) > 1 || len(d.Replacements) > 0) {
		return nil, false
	}
	for j, pi := range rules {
		if claimed[j] {
			continue
		}
		switch paras[pi].class {
		case paragraphTriggered:
			out[j].Triggered = leftTrig
		case paragraphActivated:
			out[j].Activated = leftAct
		case paragraphMana:
			out[j].Mana = indexes(len(d.ManaAbilities))
		default:
			out[j].Static = leftStatic
			out[j].Replacements = indexes(len(d.Replacements))
		}
	}
	return out, true
}

// activatedParagraph is the one rules paragraph (an index into rules)
// an activated row's label names, by the first of three readings that
// finds any: the label is the paragraph's text or one comma-separated
// part of it; the label's cost is the paragraph's; the label is a bare
// keyword the paragraph begins with. -1 when that reading finds none or
// more than one.
func activatedParagraph(label string, paras []printedParagraph, rules []int) int {
	l := normPrintedText(label)
	if l == "" {
		return -1
	}
	lcost, lhasCost := printedCost(l)
	readings := []func(text string) bool{
		func(text string) bool {
			for _, form := range printedForms(text) {
				if normPrintedText(form) == l {
					return true
				}
			}
			return false
		},
		func(text string) bool {
			cost, ok := printedCost(normPrintedText(text))
			return lhasCost && ok && cost == lcost
		},
		func(text string) bool {
			t := normPrintedText(text)
			return !lhasCost && !strings.ContainsAny(l, "{:") && (t == l || strings.HasPrefix(t, l+" "))
		},
	}
	for _, reads := range readings {
		found := -1
		for j, pi := range rules {
			if !reads(paras[pi].text) {
				continue
			}
			if found >= 0 {
				return -1
			}
			found = j
		}
		if found >= 0 {
			return found
		}
	}
	return -1
}

// keywordRowParagraph is the owner of a row the catalog marks as the
// keyword kw's: (-1, true) when a keyword line prints kw (the row is
// the keyword's, lent with its token), (j, true) when kw begins exactly
// one rules paragraph j, and (_, false) otherwise.
func keywordRowParagraph(kw string, paras []printedParagraph, rules []int) (int, bool) {
	kw = strings.ToLower(strings.TrimSpace(kw))
	if kw == "" {
		return -1, false
	}
	for _, p := range paras {
		for _, tok := range p.keywords {
			if tok == kw || strings.HasPrefix(tok, kw+" ") {
				return -1, true
			}
		}
	}
	found := -1
	for j, pi := range rules {
		t := normPrintedText(paras[pi].text)
		if t == kw || strings.HasPrefix(t, kw+" ") || strings.HasPrefix(t, kw+",") {
			if found >= 0 {
				return -1, false
			}
			found = j
		}
	}
	return found, found >= 0
}

// normPrintedText is printed text as the readings compare it: reminder
// text cut, lower case, curly apostrophes straightened, runs of space
// collapsed and a final period dropped.
func normPrintedText(s string) string {
	s = strings.ToLower(stripReminderText(s))
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSuffix(s, ".")
}

// printedForms are the texts a label may be: the paragraph, its body
// after an ability word, and each comma-separated part of it.
func printedForms(text string) []string {
	forms := []string{text}
	if _, body, ok := cutAbilityWord(text); ok {
		forms = append(forms, body)
	}
	if strings.ContainsAny(text, ",;") {
		forms = append(forms, KeywordLineParts(text)...)
	}
	return forms
}

// printedCost is the cost of an activated ability's text ("{2}, {t}"
// of "{2}, {t}: draw a card"), after any ability word; false when the
// text has none.
func printedCost(text string) (string, bool) {
	body := text
	if _, rest, found := cutAbilityWord(text); found {
		body = rest
	}
	cost, _, ok := strings.Cut(body, ": ")
	if !ok || strings.ContainsAny(cost, "\".") {
		return "", false
	}
	return strings.TrimSpace(cost), true
}

// cutAbilityWord splits "Landfall — Whenever …" at its ability word (CR
// 207.2c): a short label before " — " with no cost, quote or sentence
// in it.
func cutAbilityWord(line string) (word, body string, ok bool) {
	word, body, ok = strings.Cut(line, " — ")
	if !ok || strings.ContainsAny(word, "{:.\"") || len(strings.Fields(word)) > 4 {
		return "", line, false
	}
	return word, body, true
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

// printedAbilityMetadataSlots are hints the engine keeps about a card
// that are not abilities of it: what the auto-tapper and the legal-move
// enumerator should prefer (XMatters, WantsColors, …) and the printed
// words of a clause implemented elsewhere (CastConditionLabel,
// AugmentText). A grouping ignores them and no ability is made of them.
var printedAbilityMetadataSlots = map[string]bool{
	"XMatters": true, "ReadsManaSpent": true, "WantsColors": true, "WantsColorCount": true, "WantsDistinctColors": true,
	"WantsManaFrom": true, "CastConditionLabel": true, "AugmentText": true,
}

// onlyRowSlots reports whether every CardDef slot outside
// printedAbilityNeutralSlots and printedAbilityMetadataSlots is its zero
// value: a definition whose abilities live only in rows the grouping
// can name.
func onlyRowSlots(d *CardDef) bool {
	return len(PrintedAbilitySlotsOf(d)) == 0
}

// PrintedAbilitySlotsOf names every CardDef slot of d outside the five
// row slots, the printed keywords and the hints that are not abilities
// (printedAbilityMetadataSlots) that is not its zero value: the slots a
// declared grouping may name.
func PrintedAbilitySlotsOf(d *CardDef) []string {
	var out []string
	v := reflect.ValueOf(d).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() || printedAbilityNeutralSlots[f.Name] || printedAbilityMetadataSlots[f.Name] {
			continue
		}
		if !v.Field(i).IsZero() {
			out = append(out, f.Name)
		}
	}
	return out
}

// splitPrintedParagraphs cuts rules text into its paragraphs (CR
// 113.2c), reminder text removed and empty paragraphs dropped. A line
// that only continues the ability above it is joined to it: a mode's
// bullet (CR 700.2), a row of a die's results table (CR 706.3b), and
// every line of a level band up to the next one (CR 711.2a: the band is
// one static ability). A paragraph whose every comma- or
// semicolon-separated item is a keyword the engine knows is a keyword
// line; any other is classed.
func splitPrintedParagraphs(text string) []printedParagraph {
	var lines []string
	inBand := false
	for _, raw := range strings.Split(stripReminderText(text), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		band := strings.HasPrefix(line, "LEVEL ")
		if len(lines) > 0 && !band && (inBand || continuesAbility(line) || continuesSentence(lines[len(lines)-1], line)) {
			lines[len(lines)-1] += "\n" + line
			continue
		}
		inBand = band
		lines = append(lines, line)
	}
	out := make([]printedParagraph, 0, len(lines))
	for _, line := range lines {
		if kws, parts, ok := keywordLineAbilities(line); ok {
			out = append(out, printedParagraph{text: line, keywords: kws, parts: parts})
			continue
		}
		out = append(out, printedParagraph{text: line, class: classifyParagraph(line)})
	}
	return out
}

// continuesAbility reports whether a line is part of the ability above
// it: a mode's bullet, or a row of a die's results table ("1—9 | …",
// "20 | …", "9 or less | …").
func continuesAbility(line string) bool {
	if strings.HasPrefix(line, "•") {
		return true
	}
	head, _, ok := strings.Cut(line, " | ")
	if !ok {
		return false
	}
	head = strings.NewReplacer("—", "", "–", "", "-", "", "+", "", " or less", "", " or more", "", " or higher", "", " or lower", "").Replace(head)
	_, err := strconv.Atoi(strings.TrimSpace(head))
	return err == nil
}

// continuesSentence reports whether a line finishes the sentence the
// line above it left open: it starts in lower case (a card whose text
// is printed across a split frame, B.F.M.). A line that ends in a comma
// is not enough: an augment card's half ability ends in one, and the
// keyword after it is an ability of its own.
func continuesSentence(_, line string) bool {
	r := []rune(line)
	return len(r) > 0 && unicode.IsLower(r[0])
}

// keywordLineAbilities reads a keyword line: every item a keyword the
// engine knows, one token per ability (CR 702.16g: "protection from
// Demons and from Dragons" is two). parts is each ability's printed
// text, aligned with the tokens.
func keywordLineAbilities(line string) (kws, parts []string, ok bool) {
	items := KeywordLineParts(line)
	if strings.HasSuffix(line, ".") || strings.Contains(line, "\n") {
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
// meaning); a chapter ability ("I, II — ", CR 714.2b) is triggered.
func classifyParagraph(line string) paragraphClass {
	word, body, _ := cutAbilityWord(line)
	if isChapterSymbols(word) {
		return paragraphTriggered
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

// isChapterSymbols reports whether s is a Saga's chapter numbers ("I",
// "II, III").
func isChapterSymbols(s string) bool {
	if s == "" {
		return false
	}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" || strings.Trim(part, "IVX") != "" {
			return false
		}
	}
	return true
}

// PrintedAbilityPartPrefix marks a granted-ability part as "one printed
// ability of the card whose catalog key follows the rows". It carries
// GrantKeyPrefix, so GrantKey leaves it alone.
const PrintedAbilityPartPrefix = GrantKeyPrefix + "printed-ability:"

// PrintedAbilityPart is the part for the printed ability `rows` of the
// card whose catalog key is `key` (a grant riding on that key is not the
// card's text and is dropped). Empty for an empty key or an entry that
// names nothing (a keyword ability is lent as its token, not a part); a
// NoRows entry is the part "x", which lends the ability's text alone.
//
// The rows are written "t0.a1.m0.s0.r2" (kind letter and index, in
// PrintedAbilityRows' field order) and any slots after them
// ("fBlockRules", "fCostModifiers~0"), so the part says what it lends.
func PrintedAbilityPart(key string, rows PrintedAbilityRows) string {
	base := BaseCatalogKey(key)
	spec, ok := formatRowsSpec(rows)
	if base == "" || !ok {
		return ""
	}
	return PrintedAbilityPartPrefix + spec + ":" + base
}

// formatRowsSpec writes one entry's rows and slots ("t1.s0.fBlockRules");
// false for an empty entry or a malformed slot.
func formatRowsSpec(rows PrintedAbilityRows) (string, bool) {
	if !rows.lendable() {
		return "", false
	}
	if rows.NoRows {
		return string(printedNoRowsLetter), true
	}
	var items []string
	for kind, idx := range [][]int{rows.Triggered, rows.Activated, rows.Mana, rows.Static, rows.Replacements} {
		for _, i := range idx {
			items = append(items, string(printedRowLetters[kind])+strconv.Itoa(i))
		}
	}
	for _, slot := range rows.Slots {
		if _, _, ok := parsePrintedSlot(slot); !ok {
			return "", false
		}
		items = append(items, string(printedSlotLetter)+slot)
	}
	if rows.Shared {
		items = append(items, string(printedSharedLetter))
	}
	return strings.Join(items, "."), true
}

// parseRowsSpec reads what formatRowsSpec writes.
func parseRowsSpec(spec string) (rows PrintedAbilityRows, ok bool) {
	if spec == "" {
		return PrintedAbilityRows{}, false
	}
	if spec == string(printedNoRowsLetter) {
		return PrintedAbilityRows{NoRows: true}, true
	}
	items := strings.Split(spec, ".")
	if len(items) > 1 && items[len(items)-1] == string(printedSharedLetter) {
		rows.Shared = true
		items = items[:len(items)-1]
	}
	for _, item := range items {
		if len(item) < 2 {
			return PrintedAbilityRows{}, false
		}
		if item[0] == printedSlotLetter {
			if _, _, ok := parsePrintedSlot(item[1:]); !ok {
				return PrintedAbilityRows{}, false
			}
			rows.Slots = append(rows.Slots, item[1:])
			continue
		}
		kind := strings.IndexByte(printedRowLetters, item[0])
		i, err := strconv.Atoi(item[1:])
		if kind < 0 || err != nil || i < 0 || strconv.Itoa(i) != item[1:] {
			return PrintedAbilityRows{}, false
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
	return rows, true
}

// FormatPrintedAbilityRows writes a declared grouping as the catalog's
// declaration file spells it: one entry per paragraph, joined by " | ",
// each entry's rows and slots as a PrintedAbilityPart names them
// ("t0 | a1.s0 | fBlockRules~1"). False when an entry is empty.
func FormatPrintedAbilityRows(rows []PrintedAbilityRows) (string, bool) {
	entries := make([]string, len(rows))
	for i, r := range rows {
		e, ok := formatRowsSpec(r)
		if !ok {
			return "", false
		}
		entries[i] = e
	}
	return strings.Join(entries, " | "), len(rows) > 0
}

// ParsePrintedAbilityRows reads what FormatPrintedAbilityRows writes.
func ParsePrintedAbilityRows(s string) ([]PrintedAbilityRows, bool) {
	var out []PrintedAbilityRows
	for _, e := range strings.Split(s, "|") {
		r, ok := parseRowsSpec(strings.TrimSpace(e))
		if !ok {
			return nil, false
		}
		out = append(out, r)
	}
	return out, true
}

// printedRowLetters are the kind letters of PrintedAbilityPart, in
// PrintedAbilityRows' field order.
const printedRowLetters = "tamsr"

// printedSlotLetter marks a slot of PrintedAbilityRows.Slots in a part:
// "fBlockRules", "fCastPermissions~1".
const printedSlotLetter = 'f'

// printedNoRowsLetter is a NoRows entry, alone: "x".
const printedNoRowsLetter = 'x'

// printedSharedLetter ends a Shared entry: "t0.u".
const printedSharedLetter = 'u'

// PrintedAbilityPartLender reads a PrintedAbilityPart: the lender's
// catalog key and the rows. ok is false for any other key.
func PrintedAbilityPartLender(part string) (key string, rows PrintedAbilityRows, ok bool) {
	rest, found := strings.CutPrefix(part, PrintedAbilityPartPrefix)
	if !found {
		return "", PrintedAbilityRows{}, false
	}
	spec, key, found := strings.Cut(rest, ":")
	if !found || key == "" {
		return "", PrintedAbilityRows{}, false
	}
	if rows, ok = parseRowsSpec(spec); !ok {
		return "", PrintedAbilityRows{}, false
	}
	return key, rows, true
}

// PrintedAbilityPartDef is the definition a PrintedAbilityPart resolves
// to: the lender's named rows and slots and nothing else (none for a
// NoRows entry), with `text` as the line a player reads. Replacements are carried as GrantedReplacements, the
// slot a part's replacements merge from (copy_grants.go). Triggered rows
// keep the lender's catalog stamp, so the result is NOT passed to
// IdentifyCatalogRows. Nil for a nil lender or an index the lender does
// not have.
func PrintedAbilityPartDef(lender *CardDef, rows PrintedAbilityRows, text string) *CardDef {
	if lender == nil || !rows.lendable() {
		return nil
	}
	d := &CardDef{GrantText: text}
	if rows.NoRows {
		return d
	}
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
	if len(rows.Slots) > 0 && !copyPrintedSlots(d, lender, rows.Slots) {
		return nil
	}
	return d
}

// copyPrintedSlots copies the named slots of the lender into d: a whole
// field, or one element of a slice field appended. False when a slot is
// not one the lender has (printedSlotIn).
func copyPrintedSlots(d, lender *CardDef, slots []string) bool {
	src, dst := reflect.ValueOf(lender).Elem(), reflect.ValueOf(d).Elem()
	for _, slot := range slots {
		name, i, ok := parsePrintedSlot(slot)
		if !ok || !printedSlotIn(lender, name, i) {
			return false
		}
		if name == printedKeywordsSlot {
			d.MergedComponent = true
		}
		from, to := src.FieldByName(name), dst.FieldByName(name)
		if i < 0 {
			to.Set(from)
			continue
		}
		to.Set(reflect.Append(to, from.Index(i)))
	}
	return true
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
