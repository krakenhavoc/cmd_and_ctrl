package game

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// oracle_facts.go is S82 seam S8-12 (printed-card facts II, #6479): facts
// read off a card's ORACLE TEXT that Un and playtest cards ask about — the
// kinds of counter its text refers to (Giant Fan, Everythingamajig, By Gnome
// Means), its keywords and ability words (Second Stage of Magic Design, The
// Horizon Seeker), whether it creates a token (The Brewing Chef), whether it
// lets a player roll a die (Proper Laboratory Attire's "protection from die
// rolls"), and how many capital letters its rules text has (capital
// offense).
//
// game.Card carries no oracle text. These facts are not stamped on the card
// either: rules text is a copiable value (CR 707.2), so a copy has the
// copied card's text. They are read through the object's oracle ID, which a
// copy takes from what it copies, from the card database the server installs
// at boot (OracleTextFacts), as it installs CreatureCardNames. A package hook,
// never a field of Game, so no closure route is added. With nothing installed
// (a bare engine) nothing is known and every reader answers no.
//
// What the text is: Scryfall's oracle text, the Oracle card reference's
// wording (CR 108.1). For a card with faces, the face that is up for a
// transforming, modal, flip, meld, adventure or prepare card, and both halves
// of a split card, which is its two halves combined outside the stack and
// the battlefield (CR 709.4). A token that is no copy has no oracle ID and so
// no text these readers can see; its keyword abilities are still read off its
// layered characteristics (KeywordAndAbilityWordNames).

// OracleFacts are the facts of one oracle text (a card's, or one face's).
type OracleFacts struct {
	// CounterKinds are the kinds of counter the text refers to, lower case
	// and sorted ("+1/+1", "charge", "flying"), reminder text included: a
	// persist creature refers to -1/-1 counters.
	CounterKinds []string
	// Keywords are Scryfall's keyword list for the text, lower case and
	// sorted: keyword abilities (CR 702), keyword actions (CR 701) and
	// ability words (CR 207.2c), as Scryfall lists them ("flying",
	// "landfall", "scry").
	Keywords []string
	// MakesToken: the text instructs a player to create a token (CR 111.2),
	// reminder text included, so an investigate card creates a Clue.
	MakesToken bool
	// RollsDie: the rules text instructs a player to roll a die (CR 706.1),
	// the planar die and a roll to visit Attractions included. Reminder text
	// is no instruction and is left out.
	RollsDie bool
	// CapitalLetters is how many capital letters the rules text has,
	// reminder text and mana symbols ({T}, {W}) left out.
	CapitalLetters int
	// CreatesFood: the card can create Food tokens (The Waffle Restaurant's
	// deck rule, S82 seam S10-11): its text instructs a player to create a
	// Food token (CR 111.10b), or Scryfall's all_parts links a Food token
	// to it (Peregrin Took's "an additional Food token are created").
	CreatesFood bool
	// Tokens are the printed tokens the card can create, from Scryfall's
	// all_parts joined over every printing (S82 seam S10-11): The Traveling
	// Postman's "a token of the type of your choice that card can create".
	// One entry per distinct printed token, in the database's order. Filled
	// for the whole card (face < 0) by the server's database; a text alone
	// does not carry them (OracleFactsFromText leaves them empty).
	Tokens []PrintedToken
	// Fights: the rules text tells creatures to fight (CR 701.14a).
	// Reminder text is no instruction and is left out (S10-20, #6479).
	Fights bool
	// CountersSpells: the rules text tells a player to counter something
	// ("counter target spell", "counter it"); with a target that is a
	// spell, the spell "would counter a spell" (The Countering Runner,
	// S10-20). Reminder text is left out.
	CountersSpells bool
	// Bites: the rules text tells a creature to deal damage equal to its
	// power to something ("bite", The Zonian Brawler's reminder text).
	// Reminder text is left out (S10-20, #6479).
	Bites bool
	// ReminderActivated is one entry per printed ACTIVATED ability that is
	// not a mana ability, in printed order: whether that ability's line
	// has reminder text (The Gaming Explainer's "activate abilities that
	// have reminder text", S82 seam S11-08; reminder_text_abilities.go).
	ReminderActivated []bool
	// ReminderMana is the same for the printed mana abilities (CR 605.1a).
	ReminderMana []bool
}

// PrintedToken is one printed token card's characteristics as the card
// database records them (S82 seam S10-11): what a token made "of that type"
// is, and the text its capital letters are counted in.
type PrintedToken struct {
	// ScryfallID is the token printing's ID.
	ScryfallID string
	Name       string
	TypeLine   string
	// Power and Toughness are as printed ("1", "*"); empty for a
	// noncreature token.
	Power     string
	Toughness string
	// Colors are WUBRG letters.
	Colors []string
	// Keywords is Scryfall's keyword list for the token.
	Keywords []string
	// Text is the token's oracle text.
	Text string
	// Copy marks a token that is a copy of something: Scryfall's "Copy"
	// token card, and a token named for the card that makes it (embalm,
	// eternalize, encore and the like make a token copy of the card).
	Copy bool
	// Transforms marks a double-faced token that transforms (CR 111.10i,
	// the Incubator): these are its front face's characteristics, and it is
	// one token. A double-faced printing whose faces do not transform is two
	// printed tokens back to back (a pair of Roles) and is read as two.
	Transforms bool
}

// IsCopyToken reports whether the printed token is Scryfall's stand-in for
// "a token that's a copy of" something (a token card named Copy): it is no
// type of token a card creates of its own (The Traveling Postman's "a token
// other than a copy").
func (p PrintedToken) IsCopyToken() bool {
	return p.Copy || strings.EqualFold(strings.TrimSpace(p.Name), "copy")
}

// createFoodRE is an instruction that creates a Food token, inside one
// sentence ("create a Food token", "creates two Food tokens").
var createFoodRE = regexp.MustCompile(`(?i)\bcreates?\b[^.]*?\bFood tokens?\b`)

// TextCreatesFood reports whether an oracle text instructs a player to
// create a Food token (CR 111.10b), reminder text included.
func TextCreatesFood(text string) bool { return createFoodRE.MatchString(text) }

// TokenPrintingFactsSource is an optional reader an OracleFactsSource may
// also be (S82 seam S10-11): the facts of a token PRINTING's oracle text, by
// its Scryfall ID. A token that is no copy has no oracle ID; the printing
// ADR 0078 draws it with is its printed token card, whose text it has
// (capital offense counts a token's capital letters through it).
type TokenPrintingFactsSource interface {
	// TokenPrintingFacts returns the facts of the token printing with this
	// Scryfall ID, false when the database does not know it.
	TokenPrintingFacts(scryfallID string) (OracleFacts, bool)
}

// OracleFactsSource is the card database's oracle-text reader. Installed by
// the server (deck.Collection); nil in a bare engine.
type OracleFactsSource interface {
	// OracleFacts returns the facts of the card with this oracle ID: of
	// face `face` when face >= 0, or of the whole card (every face's text)
	// when face < 0. false for an oracle ID the database does not know.
	OracleFacts(oracleID string, face int) (OracleFacts, bool)
	// PrintedCounterKinds is every kind of counter a card in the Oracle
	// card reference refers to, sorted (By Gnome Means' "any kind of
	// counter a printed card refers to").
	PrintedCounterKinds() []string
	// NonlandCardName returns the canonical spelling of name when it is the
	// name of a card, or of a face of one judged by that face's own type
	// line (CR 201.4b-d), that is not a land; false otherwise (Mise's
	// "choose a nonland card name").
	NonlandCardName(name string) (string, bool)
}

// OracleTextFacts is the installed source, or nil when the server runs with
// no card index. A package hook, never a field of Game.
var OracleTextFacts OracleFactsSource

// oracleFactsFace is the face index whose text is c's, or -1 for every
// face's (a single-faced card has one text; a split card is both halves).
func oracleFactsFace(c Card) int {
	if len(c.Faces) == 0 {
		return -1
	}
	switch c.Layout {
	case LayoutSplit:
		return -1
	}
	return c.ActiveFace
}

// CardOracleFacts returns the facts of c's oracle text, and false when
// nothing is known about it: no database installed, no oracle ID (a token
// that is no copy), or a face-down object, which has no text (CR 708.2a).
func CardOracleFacts(c Card) (OracleFacts, bool) {
	if c.FaceDown || c.OracleID == "" || OracleTextFacts == nil {
		return OracleFacts{}, false
	}
	return OracleTextFacts.OracleFacts(c.OracleID, oracleFactsFace(c))
}

// CounterKindsReferredToBy is the kinds of counter c's text refers to
// (Giant Fan's "if the second permanent refers to any kind of counter").
func CounterKindsReferredToBy(c Card) []string {
	f, _ := CardOracleFacts(c)
	return f.CounterKinds
}

// CreatesAToken reports whether c's text creates a token (The Brewing Chef's
// "a card from among them that creates a token").
func CreatesAToken(c Card) bool {
	f, _ := CardOracleFacts(c)
	return f.MakesToken
}

// RulesTextCapitalLetters is how many capital letters c's rules text has
// (capital offense), reminder text left out. An object that lost all its
// abilities (CR 613.1f) has no rules text left to count.
//
// A token that is no copy has no oracle ID (S82 seam S10-11): its rules text
// is its printed token card's, the printing ADR 0078 drew it with, when the
// database knows that printing; otherwise the text its catalog template
// prints (TokenTextOf) and its printed keywords.
func RulesTextCapitalLetters(c Card) int {
	if c.effective != nil && c.effective.AbilitiesRemoved {
		return 0
	}
	if c.IsToken() && c.OracleID == "" && !c.FaceDown {
		return tokenRulesTextCapitalLetters(&c)
	}
	f, _ := CardOracleFacts(c)
	return f.CapitalLetters
}

// tokenRulesTextCapitalLetters is RulesTextCapitalLetters for a token that is
// no copy.
func tokenRulesTextCapitalLetters(c *Card) int {
	if src, ok := OracleTextFacts.(TokenPrintingFactsSource); ok && c.ScryfallID != "" {
		if f, ok := src.TokenPrintingFacts(c.ScryfallID); ok {
			return f.CapitalLetters
		}
	}
	// The printed keyword line reads "Flying, vigilance": one capital, at
	// the start of the line. A keyword the template's text already prints
	// is counted there.
	text := TokenTextOf(c)
	var kws []string
	for _, k := range c.Keywords {
		if k = strings.ToLower(strings.TrimSpace(k)); k != "" && !strings.Contains(strings.ToLower(text), k) {
			kws = append(kws, k)
		}
	}
	n := OracleFactsFromText(nil, text, nil, false).CapitalLetters
	if len(kws) > 0 {
		n++
	}
	return n
}

// KeywordAndAbilityWordNames is the different keywords and ability words c
// has, lower case and sorted: those of its oracle text, and, for a permanent,
// the keyword abilities its layered characteristics give it (a granted
// flying counts; a token's printed ones too). A permanent that lost all its
// abilities (CR 613.1f) has only those an effect granted it afterwards.
func KeywordAndAbilityWordNames(c Card) []string {
	seen := map[string]bool{}
	// The keyword tokens the object has in its zone, read the way HasKeyword
	// reads them (a permanent's layered list, as the last layer pass left it,
	// so a layer-7 count may call this; a spell's grants; a card's printed
	// keywords elsewhere).
	forEachAbilityToken(&c, func(a string) bool {
		if k := keywordFamilyOf(a); k != "" {
			seen[k] = true
		}
		return true
	})
	if c.effective == nil || !c.effective.AbilitiesRemoved {
		f, _ := CardOracleFacts(c)
		for _, k := range f.Keywords {
			seen[k] = true
		}
	}
	// S82 GAP12: a keyword ability granted or lent as a keyword part
	// (keyword_abilities.go), the ones with no token included.
	for _, g := range layeredGrants(&c) {
		if name, _, ok := KeywordPartLender(g.Key); ok {
			seen[name] = true
		}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

var (
	// counterKindRE finds "<kind> counter(s)": a two-word keyword counter
	// first, then one word of letters, digits, signs and slashes.
	counterKindRE = regexp.MustCompile(`(?i)((?:first|double) strike|[a-z0-9+\-/]+) counters?\b`)
	// createTokenRE is "create(s) ... token(s)" inside one sentence.
	createTokenRE = regexp.MustCompile(`(?i)\bcreates?\b[^.]*?\btokens?\b`)
	// rollDieRE is an instruction to roll a die: "roll a d20", "roll two
	// six-sided dice", "roll the planar die", "roll to visit your
	// Attractions" (CR 702.159a), within one sentence.
	// fightRE is an instruction to fight: "fights", "fight each other".
	fightRE = regexp.MustCompile(`(?i)\bfights?\b`)
	// counterSpellRE is the verb "counter" with what it counters:
	// "counter target spell", "counter up to one target spell", "counter
	// it", "counter that spell", "counter all spells".
	counterSpellRE = regexp.MustCompile(`(?i)\bcounter (?:target|up to (?:one|two|three|four|x) target|any number of target|it\b|them\b|that spell|those spells|all spells|each spell)`)
	// biteRE is "deals damage equal to its power to …" and the older
	// "deals damage to … equal to its power".
	biteRE    = regexp.MustCompile(`(?i)\bdeals? damage equal to (?:its|their) power to\b|\bdeals? damage to [^.]*?\bequal to (?:its|their) power\b`)
	rollDieRE = regexp.MustCompile(`(?i)\brolls?\b[^.]*?(\bdi(?:e|ce)\b|\bd\d+\b)|\broll to visit\b`)
)

// notACounterKind are the words "<word> counter" catches that name no kind
// of counter: articles, quantifiers, numbers and the like ("a counter",
// "each counter", "two counters", "that many counters").
var notACounterKind = map[string]bool{
	"a": true, "an": true, "the": true, "of": true, "more": true, "those": true, "these": true,
	"each": true, "all": true, "with": true, "its": true, "their": true, "his": true, "her": true,
	"had": true, "has": true, "have": true, "no": true, "another": true, "and": true, "or": true,
	"instead": true, "additional": true, "x": true, "that": true, "s": true, "get": true,
	"would": true, "moved": true, "then": true, "may": true, "as": true, "many": true,
	"named": true, "different": true, "same": true, "any": true, "t": true, "one": true,
	"two": true, "three": true, "four": true, "five": true, "six": true, "seven": true,
	"eight": true, "nine": true, "ten": true, "twice": true, "much": true, "such": true,
	"kind": true, "kinds": true, "type": true, "your": true, "my": true, "this": true,
	"if": true, "is": true, "are": true, "was": true, "be": true, "on": true, "from": true,
	"put": true, "remove": true, "removed": true, "there": true, "least": true, "other": true,
	"own": true, "single": true, "extra": true, "number": true, "total": true,
	"double": true, "triple": true, "first": true, "keyword": true, "chosen": true,
	"new": true, "every": true, "some": true, "most": true, "fewer": true, "less": true,
}

// isCounterKindWord reports whether w (lower case) can be a kind of counter:
// not one of notACounterKind's words and not a bare number.
func isCounterKindWord(w string) bool {
	if w == "" || notACounterKind[w] {
		return false
	}
	return strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || r == '/' })
}

// counterIsAVerb reports whether a "<word> counters" match is the verb ("a
// spell or ability you control counters a spell", CR 701.6): "counters"
// followed by what is countered.
func counterIsAVerb(match, rest string) bool {
	if !strings.HasSuffix(strings.ToLower(match), "counters") {
		return false
	}
	rest = strings.ToLower(rest)
	for _, obj := range []string{" a ", " an ", " target", " it", " that ", " the ", " this ", " all ", " each ", " spells", " up to", " one "} {
		if strings.HasPrefix(rest, obj) {
			return true
		}
	}
	return false
}

// OracleFactsFromText computes the facts of one oracle text, with the card's
// own names (names, its and each face's) cut from the text first for the
// counter kinds: Spell Counter refers to no "spell" counter by being called
// that. keywords is
// Scryfall's keyword list for the card; for one face of a card with faces
// pass the card's list and onlyInText true, which keeps the keywords the
// face's own text names (Scryfall lists every face's together).
func OracleFactsFromText(names []string, text string, keywords []string, onlyInText bool) OracleFacts {
	text = strings.ReplaceAll(text, "−", "-")
	rules := withoutReminderText(text)
	var f OracleFacts
	seen := map[string]bool{}
	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			text = strings.ReplaceAll(text, n, "")
		}
	}
	for _, m := range counterKindRE.FindAllStringSubmatchIndex(text, -1) {
		k := strings.ToLower(text[m[2]:m[3]])
		if counterIsAVerb(text[m[0]:m[1]], text[m[1]:]) {
			continue
		}
		if isCounterKindWord(k) && !seen[k] {
			seen[k] = true
			f.CounterKinds = append(f.CounterKinds, k)
		}
	}
	slices.Sort(f.CounterKinds)
	lower := strings.ToLower(text)
	kw := map[string]bool{}
	for _, k := range keywords {
		k = strings.ToLower(strings.TrimSpace(k))
		if k == "" || kw[k] || (onlyInText && !strings.Contains(lower, k)) {
			continue
		}
		kw[k] = true
		f.Keywords = append(f.Keywords, k)
	}
	slices.Sort(f.Keywords)
	f.MakesToken = createTokenRE.MatchString(text)
	f.CreatesFood = TextCreatesFood(text)
	f.RollsDie = rollDieRE.MatchString(rules)
	f.Fights = fightRE.MatchString(rules)
	f.Bites = biteRE.MatchString(rules)
	f.CountersSpells = counterSpellRE.MatchString(rules)
	f.ReminderActivated, f.ReminderMana = activatedReminderLines(text)
	depth := 0
	for _, r := range rules {
		switch {
		case r == '{':
			depth++
		case r == '}' && depth > 0:
			depth--
		case depth == 0 && unicode.IsUpper(r):
			f.CapitalLetters++
		}
	}
	return f
}

// MergeOracleFacts is the facts of several texts read as one (a split card's
// halves): every counter kind and keyword of either, a token or a die roll in
// either, and the capital letters of both.
func MergeOracleFacts(parts ...OracleFacts) OracleFacts {
	var out OracleFacts
	for _, p := range parts {
		out.CounterKinds = append(out.CounterKinds, p.CounterKinds...)
		out.Keywords = append(out.Keywords, p.Keywords...)
		out.MakesToken = out.MakesToken || p.MakesToken
		out.RollsDie = out.RollsDie || p.RollsDie
		out.Fights = out.Fights || p.Fights
		out.Bites = out.Bites || p.Bites
		out.CountersSpells = out.CountersSpells || p.CountersSpells
		out.CapitalLetters += p.CapitalLetters
		out.CreatesFood = out.CreatesFood || p.CreatesFood
		out.Tokens = append(out.Tokens, p.Tokens...)
		out.ReminderActivated = append(out.ReminderActivated, p.ReminderActivated...)
		out.ReminderMana = append(out.ReminderMana, p.ReminderMana...)
	}
	slices.Sort(out.CounterKinds)
	out.CounterKinds = slices.Compact(out.CounterKinds)
	slices.Sort(out.Keywords)
	out.Keywords = slices.Compact(out.Keywords)
	return out
}

// ManaCostHasHybrid reports whether a mana cost has a hybrid mana symbol
// (CR 107.4e): two halves, a colour paired with another colour, with
// colorless, or with a generic number ({W/U}, {2/B}, {C/W}), and the hybrid
// Phyrexian symbols of CR 107.4f ({W/U/P}). A plain Phyrexian symbol ({W/P})
// is not hybrid.
func ManaCostHasHybrid(cost string) bool {
	for {
		open := strings.Index(cost, "{")
		if open < 0 {
			return false
		}
		end := strings.Index(cost[open:], "}")
		if end < 0 {
			return false
		}
		sym := strings.ToUpper(cost[open+1 : open+end])
		cost = cost[open+end+1:]
		parts := strings.Split(sym, "/")
		halves := 0
		for _, p := range parts {
			if p != "P" && p != "" {
				halves++
			}
		}
		if halves >= 2 {
			return true
		}
	}
}

// keywordFamilyOf is the keyword an engine ability token is an instance of,
// lower case: "flying" for "flying", "protection" for "protection from red",
// "toxic" for "toxic 2"; "" for a token that is no keyword.
func keywordFamilyOf(token string) string {
	t := strings.ToLower(strings.TrimSpace(token))
	if _, ok := canonicalKeywords[t]; ok {
		return t
	}
	best := ""
	for k := range canonicalKeywords {
		if len(k) > len(best) && strings.HasPrefix(t, k+" ") {
			best = k
		}
	}
	return best
}

// NonlandCardNameOK is the answer a "choose a nonland card name" prompt
// stores for name, and whether it is one: the database's spelling of a
// nonland card's name (CR 201.4b-d). With no database installed, every
// trimmed, non-empty name is taken as typed, as every card-name prompt
// takes it in a bare engine.
func NonlandCardNameOK(name string) (string, bool) {
	want := strings.TrimSpace(name)
	if want == "" {
		return "", false
	}
	if OracleTextFacts == nil {
		return want, true
	}
	return OracleTextFacts.NonlandCardName(want)
}
