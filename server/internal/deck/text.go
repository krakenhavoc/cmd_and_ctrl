package deck

import (
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// ParseText parses a plain-text decklist. The dialect is the union
// of what Moxfield, Archidekt, TappedOut, and Scryfall all accept:
//
//	# any comment line
//	1 Sol Ring                 // quantity + name
//	1x Sol Ring                // quantity with x suffix ("1 x" too)
//	- 1 Sol Ring               // bulleted
//	1 Sol Ring (C21) 243       // quantity + name + set + collector no
//	1 [C21#243] Sol Ring       // set and number in front
//	1x Sol Ring (c21) 243 [Ramp] ^Have,#37d67a^ #tag  // labels
//	Sol Ring x1                // quantity last
//	1 "Sol Ring"               // name in quotation marks
//	SB: 1 Sol Ring             // sideboard prefix
//	1 Atraxa, Praetors' Voice *CMDR*  // commander tag suffix
//	Commander: Atraxa, Praetors' Voice
//
// Section headings are also recognised (parseHeading), with or without
// a colon, a count, a leading "//" or brackets:
//
//	Commander:                 // or "// Commander", "Commander (1)"
//	Companion:                 // or "// Companion" (ADR 0172 §1)
//	Mainboard:                 // or "Deck:", "[Deck]"
//	Sideboard:
//	Maybeboard:                // or "Considering:", "Tokens:"; left out
//
// A row with no quantity is one copy when it stands under a commander or
// companion heading, or when most of the list's rows have none (#8760).
// In a list of counted rows a bare line is a heading or prose, so it is
// ignored, and pasted lists with stray separators still go through.
//
// Moxfield's text export (and MTGO's Commander export) names no
// commander at all: it ends with the commander rows after a blank
// line, with no header, below the mainboard and any `SIDEBOARD:`
// block. So when no row anywhere is marked commander, a final block of
// one or two rows that has no header of its own is read as the
// commanders (trailingCommanderBlock). A list like that used to parse
// with no commander and fail `missing_commander`, so the rule changes
// nothing that was accepted before. ADR 0172 records the export shape.
func ParseText(src string) ([]Entry, error) {
	lines, err := readLines(src)
	if err != nil {
		return nil, err
	}
	bareRows := mostlyBare(lines)

	var entries []Entry
	// blocks holds each entry's blank-line-separated run of lines; headed
	// says whether that run opened with a section header; left marks the
	// rows of a section that is not part of the deck.
	var blocks []int
	var left []bool
	headed := map[int]bool{}
	section := sectionMain
	// named is true once the open commander or companion section holds a
	// row, namedIn the block that row is in.
	named, namedIn := false, 0
	open := func(s listSection) {
		section, named = s, false
	}
	for _, ln := range lines {
		line, sec, single := ln.text, section, false
		switch ln.heading.kind {
		case headingSection:
			open(ln.heading.section)
			headed[ln.block] = true
			continue
		case headingOther:
			// "Creatures (30)" below a commander: the deck begins.
			if named {
				open(sectionMain)
			}
			continue
		case headingRow:
			line, sec, single = ln.heading.row, ln.heading.section, true
		case headingNone:
			if !ln.counted {
				label := !bareRows && ln.first
				if label && named {
					open(sectionMain)
				}
				if label || (!bareRows && section != sectionCommander && section != sectionCompanion) {
					continue
				}
				line = "1 " + line
			}
			// A commander, a blank line, then the deck with no heading
			// of its own. One or two more rows may be a partner.
			if named && ln.block != namedIn && ln.blockRows > 2 {
				open(sectionMain)
			}
			sec = section
		}
		entry, out, ok, err := parseLine(line, sec)
		if err != nil {
			return nil, fmt.Errorf("deck: line %d: %w", ln.no, err)
		}
		if !ok {
			continue
		}
		entries = append(entries, entry)
		blocks = append(blocks, ln.block)
		left = append(left, out)
		if !single && (section == sectionCommander || section == sectionCompanion) {
			named, namedIn = true, ln.block
		}
	}
	trailingCommanderBlock(entries, blocks, headed)
	kept := entries[:0]
	for i, e := range entries {
		if left[i] && !e.IsCommander {
			continue
		}
		kept = append(kept, e)
	}
	return kept, nil
}

// textLine is one line of a pasted list that is not blank or a comment.
type textLine struct {
	no   int
	text string
	// block numbers the blank-line-separated run the line is in, first
	// says it opens that run, and blockRows is how many rows the run has.
	block     int
	first     bool
	blockRows int
	// counted is true for a row that opens with a quantity.
	counted bool
	heading heading
}

// invisible folds the characters a copy from a web page, a document or a
// phone carries that look like nothing or like a space.
var invisible = strings.NewReplacer(
	"\ufeff", "", "\u200b", "", "\u200e", "", "\u200f", "",
	"\u00a0", " ", "\u2007", " ", "\u2009", " ", "\u202f", " ",
)

// countLast is a row with its quantity after the name: "Sol Ring x1".
var countLast = regexp.MustCompile(`^([^\d\s].*\S)\s+[xX](\d{1,4})$`)

// quoted is a name in quotation marks, as a spreadsheet exports one.
var quoted = regexp.MustCompile(`^["\x{201c}](.+)["\x{201d}]$`)

// readLines splits src into its lines, each classified as a heading, a
// counted row or neither.
func readLines(src string) ([]textLine, error) {
	var lines []textLine
	block, blankSeen := 0, false
	rows := map[int]int{}
	sc := bufio.NewScanner(strings.NewReader(invisible.Replace(src)))
	// Bump the buffer: 99-card decklists fit comfortably, but pasting
	// a 1500-card cube with flavor text shouldn't crash the parser.
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	no := 0
	for sc.Scan() {
		no++
		text := strings.TrimSpace(sc.Text())
		if text == "" {
			blankSeen = true
			continue
		}
		if strings.HasPrefix(text, "#") {
			continue
		}
		for _, bullet := range []string{"- ", "* ", "• "} {
			if rest, ok := strings.CutPrefix(text, bullet); ok {
				text = strings.TrimSpace(rest)
				break
			}
		}
		if blankSeen {
			block++
			blankSeen = false
		}
		text = countLast.ReplaceAllString(text, "$2 $1")
		ln := textLine{no: no, text: text, block: block, counted: startsWithCount(text)}
		ln.first = len(lines) == 0 || lines[len(lines)-1].block != block
		if !ln.counted {
			ln.heading = parseHeading(text)
			if ln.heading.kind == headingNone && !readsAsName(text) {
				continue
			}
		}
		if ln.heading.kind == headingNone {
			rows[block]++
		}
		lines = append(lines, ln)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("deck: scan: %w", err)
	}
	for i := range lines {
		lines[i].blockRows = rows[lines[i].block]
	}
	return lines, nil
}

// mostlyBare reports whether more of the list's rows lack a quantity
// than have one: a list of card names, one a line.
func mostlyBare(lines []textLine) bool {
	bare, counted := 0, 0
	for _, ln := range lines {
		switch {
		case ln.counted:
			counted++
		case ln.heading.kind == headingNone:
			bare++
		}
	}
	return bare > counted
}

// startsWithCount reports whether a line is a row with a quantity:
// "1 Sol Ring", "1x Sol Ring", "SB: 1 Sol Ring".
func startsWithCount(line string) bool {
	line, _ = cutSideboardPrefix(line)
	_, _, ok := cutCount(line)
	return ok
}

// readsAsName reports whether a line with no quantity could be a card's
// name: not a divider ("-----"), and not a link.
func readsAsName(line string) bool {
	return strings.IndexFunc(line, unicode.IsLetter) >= 0 && !strings.Contains(line, "://")
}

// trailingCommanderBlock marks the last block's rows as commanders when
// the list names no commander, the list has more than one block, and
// the last block is one or two rows with no section header of its own.
// See ParseText for the export it reads.
func trailingCommanderBlock(entries []Entry, blocks []int, headed map[int]bool) {
	if len(entries) == 0 {
		return
	}
	for _, e := range entries {
		if e.IsCommander {
			return
		}
	}
	last := blocks[len(blocks)-1]
	if last == blocks[0] || headed[last] {
		return
	}
	first := len(entries)
	for first > 0 && blocks[first-1] == last {
		first--
	}
	if n := len(entries) - first; n < 1 || n > 2 {
		return
	}
	for i := first; i < len(entries); i++ {
		entries[i].IsCommander = true
		entries[i].CommanderInferred = true
		entries[i].IsSideboard = false
		entries[i].IsCompanion = false
	}
}

type listSection int

const (
	sectionMain listSection = iota
	sectionCommander
	sectionSideboard
	sectionCompanion
	// sectionLeftOut is a pile beside the deck: a maybeboard, or the
	// tokens it makes. Its rows are read and dropped.
	sectionLeftOut
)

type headingKind int

const (
	headingNone headingKind = iota
	// headingSection opens a section.
	headingSection
	// headingOther is a heading inside the deck ("Creatures (30)").
	headingOther
	// headingRow is a heading with its row beside it
	// ("Commander: Atraxa, Praetors' Voice"). It opens nothing.
	headingRow
)

type heading struct {
	kind    headingKind
	section listSection
	row     string
}

// sectionNames are the headings that open a section, lower-case.
var sectionNames = map[string]listSection{
	"commander": sectionCommander, "commanders": sectionCommander,
	// #8522: an Oathbreaker list's signature spell. It is read as a
	// command-zone row; the deck check tells the spell from the
	// Oathbreaker by its type (oathbreaker.go).
	"oathbreaker": sectionCommander, "signature spell": sectionCommander, "signature spells": sectionCommander,

	"deck": sectionMain, "mainboard": sectionMain, "main": sectionMain, "main deck": sectionMain, "maindeck": sectionMain,

	"sideboard": sectionSideboard, "side": sectionSideboard,

	"companion": sectionCompanion, "companions": sectionCompanion,

	// ADR 0208 §2: the sticker sheets' heading. Resolve routes every
	// sheet by its type line, so its rows are read as the main deck's, as
	// an Attraction deck's are.
	"stickers": sectionMain, "sticker sheets": sectionMain, "sticker sheet": sectionMain,
	// ADR 0207 §2: an Attraction deck's heading. Its rows are read as the
	// main deck's, and Resolve routes every Attraction card to the
	// Attraction deck by its type line, so a list that names them under no
	// heading at all seats them the same way. A Contraption deck's heading
	// reads the same way.
	"attractions": sectionMain, "attraction": sectionMain, "attraction deck": sectionMain,
	"contraptions": sectionMain, "contraption": sectionMain, "contraption deck": sectionMain,

	"maybeboard": sectionLeftOut, "maybe": sectionLeftOut, "considering": sectionLeftOut,
	"tokens": sectionLeftOut, "token": sectionLeftOut, "tokens & extras": sectionLeftOut,
}

// typeNames are headings that sort the deck by card type.
var typeNames = map[string]bool{
	"creature": true, "creatures": true, "planeswalker": true, "planeswalkers": true,
	"instant": true, "instants": true, "sorcery": true, "sorceries": true,
	"artifact": true, "artifacts": true, "enchantment": true, "enchantments": true,
	"land": true, "lands": true, "battle": true, "battles": true, "spells": true,
}

// headingCount is the count a heading carries: "Commander (1)",
// "Creatures [30]", "Sideboard: 15".
var headingCount = regexp.MustCompile(`(?i)\s*(?:[(\[]\s*\d+\s*(?:cards?)?\s*[)\]]|:\s*\d+)$`)

// parseHeading recognises the ways deck sites and people label the parts
// of a list. The line has no quantity.
func parseHeading(line string) heading {
	name, slashes := strings.CutPrefix(line, "//")
	name = strings.TrimSpace(name)
	marked := slashes
	if n := len(name); n > 2 && name[0] == '[' && name[n-1] == ']' {
		name, marked = name[1:n-1], true
	}
	// "=== Commander ===", "**Commander**"
	if inner := strings.Trim(name, "=-*_ "); inner != name {
		name, marked = inner, true
	}
	name = strings.TrimSpace(strings.TrimSuffix(name, ":"))
	if loc := headingCount.FindStringIndex(name); loc != nil {
		name, marked = strings.TrimSuffix(name[:loc[0]], ":"), true
	}
	marked = marked || strings.HasSuffix(line, ":")
	name = strings.ToLower(strings.TrimSpace(name))
	if s, ok := sectionNames[name]; ok {
		return heading{kind: headingSection, section: s}
	}
	if marked || typeNames[name] {
		return heading{kind: headingOther}
	}
	if label, row, ok := strings.Cut(line, ":"); ok {
		s, known := sectionNames[strings.ToLower(strings.TrimSpace(label))]
		if known && (s == sectionCommander || s == sectionCompanion) {
			row = strings.TrimSpace(row)
			if _, _, counted := cutCount(row); !counted {
				row = "1 " + row
			}
			return heading{kind: headingRow, section: s, row: row}
		}
	}
	return heading{}
}

// cutSideboardPrefix removes the "SB:" of a sideboard row.
func cutSideboardPrefix(line string) (string, bool) {
	if len(line) > 3 && strings.EqualFold(line[:2], "SB") && (line[2] == ':' || line[2] == ' ') {
		return strings.TrimSpace(line[3:]), true
	}
	return line, false
}

// cutCount splits the quantity off the front of a row: "1", "1x", "1X"
// or "1 x".
func cutCount(line string) (qty int, rest string, ok bool) {
	head, rest, ok := cutFirstSpace(line)
	if !ok {
		return 0, "", false
	}
	head = strings.TrimSuffix(head, "x")
	head = strings.TrimSuffix(head, "X")
	qty, err := strconv.Atoi(head)
	if err != nil {
		return 0, "", false
	}
	if x, name, two := cutFirstSpace(rest); two && strings.EqualFold(x, "x") {
		rest = name
	}
	return qty, rest, true
}

var (
	// frontPrinting is a printing written before the name: "[C21]",
	// "[C21#243]".
	frontPrinting = regexp.MustCompile(`^\[([A-Za-z0-9]{2,6})(?:#([^\]\s]+))?\]\s+`)
	// colourLabel is Archidekt's colour tag: "^Have,#37d67a^".
	colourLabel = regexp.MustCompile(`\s+\^[^^]*\^`)
	// categoryLabel is a category after the name: "[Ramp]",
	// "[Maybeboard{noDeck}{noPrice},Draw]". It stands on its own, so
	// "[text](link)" is not one, and no card's name has a bracket.
	categoryLabel = regexp.MustCompile(`\s+\[([^\]]*)\](?:\s+|$)`)
	// categoryFlag is an option inside a category: "{top}", "{noDeck}".
	categoryFlag = regexp.MustCompile(`\{[^}]*\}`)
	// hashLabels is a row's tags: "#ramp #!Commander". No card's name has
	// a word that starts with "#".
	hashLabels      = regexp.MustCompile(`\s+#.*$`)
	commanderMarker = regexp.MustCompile(`(?i)\s*\*(?:cmdr|commander)\*`)
)

// cutLabels removes the labels deck sites write after a row, and returns
// the section one of them names, if any.
func cutLabels(row string) (string, listSection, bool) {
	sec, named := sectionMain, false
	row = colourLabel.ReplaceAllString(row, "")
	if m := categoryLabel.FindStringSubmatch(row); m != nil {
		cats := strings.Split(m[1], ",")
		notInDeck := strings.Contains(strings.ToLower(cats[0]), "{nodeck}")
		for i := range cats {
			cats[i] = categoryFlag.ReplaceAllString(cats[i], "")
		}
		switch board := archidektBoard(cats); {
		case board == boardCommander:
			sec, named = sectionCommander, true
		case board == boardSideboard:
			sec, named = sectionSideboard, true
		case board == boardCompanion:
			sec, named = sectionCompanion, true
		case board == boardMaybeboard, notInDeck:
			sec, named = sectionLeftOut, true
		}
		row = categoryLabel.ReplaceAllString(row, " ")
	}
	if tags := hashLabels.FindString(row); tags != "" {
		if strings.Contains(strings.ToLower(tags), "#!commander") {
			sec, named = sectionCommander, true
		}
		row = strings.TrimSuffix(row, tags)
	}
	if commanderMarker.MatchString(row) {
		sec, named = sectionCommander, true
		row = commanderMarker.ReplaceAllString(row, "")
	}
	return strings.TrimSpace(row), sec, named
}

// parseLine parses a single counted row into an Entry; leftOut is true
// for a row that is not part of the deck (sectionLeftOut). ok is false
// for a quantity of zero or less. ParseText lists the shapes it reads.
//
// A trailing "(SET) number" names the printing (ADR 0192 §2): Resolve
// shows that printing's art when the index has it and it is the same
// card. The name alone still identifies the card, and a suffix that
// names nothing the index holds changes nothing. Brackets that are part
// of a card's own name ("B.F.M. (Big Furry Monster)") stay in LongName.
func parseLine(line string, sec listSection) (entry Entry, leftOut, ok bool, err error) {
	// Sideboard prefix overrides section for this one row.
	line, prefixed := cutSideboardPrefix(line)
	if prefixed {
		sec = sectionSideboard
	}
	qty, rest, ok := cutCount(line)
	if !ok || qty <= 0 {
		return Entry{}, false, false, nil
	}

	// S82 seam S9-07: a "{choice: ...}" marker is the card's
	// deck-building choice (deck_choices.go).
	rest, choices, hasChoice := cutDeckChoice(rest)

	var setCode, collectorNo string
	name := strings.TrimSpace(rest)
	if m := frontPrinting.FindStringSubmatch(name); m != nil {
		setCode, collectorNo = m[1], m[2]
		name = name[len(m[0]):]
	}
	// S8-39: a foil mark ("*F*", or "*E*" for etched foil) anywhere
	// after the name, as Moxfield and Archidekt exports write it.
	name, foil := stripFinishMarkers(name)
	name, labelled, hit := cutLabels(name)
	if hit {
		sec = labelled
	}

	// Split off the set / collector suffix: "Sol Ring (C21) 243" →
	// "Sol Ring" plus set "C21" and number "243".
	longName := ""
	if idx := strings.Index(name, " ("); idx >= 0 {
		full := name
		setCode, collectorNo = parsePrintingSuffix(full[idx+1:])
		name = strings.TrimSpace(full[:idx])
		// #8798: a card's own name can hold brackets, so what stood
		// before the last "(SET) number" is kept for Entry.Find, and
		// that suffix is the printing.
		last := strings.LastIndex(full, " (")
		set, number := parsePrintingSuffix(full[last+1:])
		if number != "" {
			if longName = strings.TrimSpace(full[:last]); longName == name {
				longName = ""
			}
			if longName != "" {
				setCode, collectorNo = set, number
			}
		} else {
			longName = full
		}
	}

	// A few cards' own names are in quotation marks ("Ach! Hans, Run!"), so
	// the name as written is tried first (Entry.Find).
	if m := quoted.FindStringSubmatch(name); m != nil && longName == "" {
		name, longName = strings.TrimSpace(m[1]), name
	}

	if name == "" {
		return Entry{}, false, false, fmt.Errorf("empty card name")
	}
	return Entry{
		Name:        name,
		LongName:    longName,
		Count:       qty,
		IsCommander: sec == sectionCommander,
		IsSideboard: sec == sectionSideboard,
		IsCompanion: sec == sectionCompanion,
		SetCode:     setCode,
		CollectorNo: collectorNo,
		Choice:      choices,
		HasChoice:   hasChoice,
		Foil:        foil,
	}, sec == sectionLeftOut, true, nil
}

// finishMarkers are the foil marks a deck export writes after a row:
// "*F*" foil and "*E*" etched foil, both premium finishes (S8-39).
var finishMarkers = []string{"*F*", "*E*", "*f*", "*e*"}

// stripFinishMarkers removes every whitespace-separated foil mark from a
// row's tail and reports whether there was one. Other text is kept as it
// was written.
func stripFinishMarkers(s string) (string, bool) {
	foil := false
	for {
		hit := false
		for _, m := range finishMarkers {
			for _, sp := range []string{" ", "\t"} {
				if i := strings.Index(s, sp+m); i >= 0 {
					end := i + len(sp) + len(m)
					if end == len(s) || s[end] == ' ' || s[end] == '\t' {
						s = s[:i] + s[end:]
						hit, foil = true, true
					}
				}
			}
		}
		if !hit {
			return strings.TrimSpace(s), foil
		}
	}
}

// parsePrintingSuffix reads "(SNC) 213" or "(SNC) 213 *F*" off the end
// of a row, the way Moxfield, Archidekt and MTGO write a printing. It
// returns empty strings for anything else, and an empty number when
// the row names a set only (or carries a foil marker where the number
// would be).
func parsePrintingSuffix(s string) (set, number string) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(s), "(")
	if !ok {
		return "", ""
	}
	set, rest, ok = strings.Cut(rest, ")")
	set = strings.TrimSpace(set)
	if !ok || set == "" || strings.ContainsAny(set, " \t") {
		return "", ""
	}
	fields := strings.Fields(rest)
	if len(fields) > 0 && !strings.HasPrefix(fields[0], "*") && !strings.HasPrefix(fields[0], "[") {
		number = fields[0]
	}
	return set, number
}

// cutFirstSpace splits at the first ASCII space or tab run and
// returns the head, tail, and whether a split happened. Used instead
// of strings.Fields so we preserve the tail exactly — commas,
// apostrophes, etc. — without allocating a slice.
func cutFirstSpace(s string) (head, rest string, ok bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			return s[:i], strings.TrimLeft(s[i:], " \t"), true
		}
	}
	return s, "", false
}

// Text renders a resolved list as the plain-text dialect ParseText
// reads, so a deck fetched from a link can be stored as a list (ADR
// 0110 owner decision 7) and re-seated without the network. Copies are
// grouped by card name in first-seen order.
func (l *List) Text() string {
	var b strings.Builder
	section := func(header string, cs []cards.Card) {
		if len(cs) == 0 {
			return
		}
		// Copies group by printing, not by name, so a list that holds
		// two printings of one card (basic lands, mostly) keeps both.
		// ADR 0192 §2: a printing with a set and number is written
		// "(SET) number", which ParseText reads back.
		type row struct {
			c cards.Card
			n int
		}
		var order []string
		rows := map[string]*row{}
		for _, c := range cs {
			// S8-39: a foil copy is its own row, written with "*F*".
			k := c.Name + "\x00" + c.SetCode + "\x00" + c.CollectorNo + "\x00" + strconv.FormatBool(c.Foil)
			if rows[k] == nil {
				rows[k] = &row{c: c}
				order = append(order, k)
			}
			rows[k].n++
		}
		b.WriteString(header + "\n")
		for _, k := range order {
			r := rows[k]
			// S8-39's foil mark, then S9-07's deck-building choice;
			// ParseText reads both back in either order.
			foil := ""
			if r.c.Foil {
				foil = " *F*"
			}
			choice := formatDeckChoice(l.DeckChoiceOf(r.c))
			if r.c.SetCode != "" && r.c.CollectorNo != "" {
				fmt.Fprintf(&b, "%d %s (%s) %s%s%s\n", r.n, r.c.Name, strings.ToUpper(r.c.SetCode), r.c.CollectorNo, foil, choice)
				continue
			}
			fmt.Fprintf(&b, "%d %s%s%s\n", r.n, r.c.Name, foil, choice)
		}
	}
	section("Commander:", l.Commanders)
	// ADR 0172 §1: the companion is saved in its own section, so a
	// deck fetched from a link reseats with it. A companion read off a
	// lone sideboard card is written here too, which makes the saved
	// text say what the table will see.
	if l.Companion != nil {
		section("Companion:", []cards.Card{*l.Companion})
	}
	section("Mainboard:", l.Mainboard)
	section("Sideboard:", l.Sideboard)
	section("Attractions:", l.Attractions)
	section("Contraptions:", l.Contraptions)
	section("Stickers:", l.StickerSheets)
	return b.String()
}
