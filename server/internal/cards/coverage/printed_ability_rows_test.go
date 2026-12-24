package coverage

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printed_ability_rows_test.go — every catalogued creature face has a
// complete printed-ability grouping (S82 GAP12, #6479; owner answer Q38),
// so The Whiteboarder can note "one of its abilities" of any creature
// spell.
//
// testdata/creature_faces.txt lists the catalog keys of every creature
// face (both faces of a double-faced card), generated from the Scryfall
// dump: CI has no dump, so the list is what the CI test reads, and
// TestCreatureFaceListIsCurrent (dump-gated, nightly) keeps it honest.
// The text of each face is the oracle fixture's.
//
// With -propose-printed-rows (scripts/printed-ability-rows.sh) the
// proposer (printed_ability_propose_test.go) writes a declaration to
// effects/printed_ability_rows.txt for every creature face that has no
// grouping, keeps every line already there that still fits, rewrites
// creature_faces.txt, and writes what it could not place to
// -printed-rows-report. A line hand-fixed after the proposer ends in a
// fourth field, "hand"; -printed-rows-fresh proposes every other line
// again.

var (
	proposePrintedRowsFlag = flag.Bool("propose-printed-rows", false,
		"TestProposePrintedAbilityRows: write effects/printed_ability_rows.txt and testdata/creature_faces.txt from the dump (needs CMDCTRL_SCRYFALL_DUMP)")
	printedRowsReportFlag = flag.String("printed-rows-report", "",
		"TestProposePrintedAbilityRows: where to write the faces the proposer could not place")
	printedRowsFreshFlag = flag.Bool("printed-rows-fresh", false,
		"TestProposePrintedAbilityRows: propose every line again, keeping only hand-fixed ones (a fourth field \"hand\")")
)

const (
	creatureFacesFile      = "testdata/creature_faces.txt"
	printedAbilityRowsFile = "../effects/printed_ability_rows.txt"
)

// creatureFace is one catalogued creature face.
type creatureFace struct {
	key, name, text string
}

// creatureFacesFromDump lists every catalogued creature face, by key.
func creatureFacesFromDump(t *testing.T, path string) []creatureFace {
	t.Helper()
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatal(err)
	}
	var out []creatureFace
	seen := map[string]bool{}
	for _, s := range effects.All() {
		base, _ := BaseOracleID(s.OracleID)
		if seen[base] {
			continue
		}
		seen[base] = true
		id, err := uuid.Parse(base)
		if err != nil {
			continue
		}
		c, ok := idx.FindByOracleID(id)
		if !ok {
			continue
		}
		faces := []cards.CardFace{{Name: c.Name, TypeLine: c.TypeLine, OracleText: c.OracleText}}
		if len(c.CardFaces) > 0 {
			faces = c.CardFaces
		}
		for i, f := range faces {
			types, _, _ := strings.Cut(f.TypeLine, "—")
			if !containsWord(strings.ToLower(types), "creature") {
				continue
			}
			key := base
			if i > 0 {
				key = base + "#" + strconv.Itoa(i)
			}
			out = append(out, creatureFace{key: key, name: f.Name, text: f.OracleText})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].key < out[b].key })
	return out
}

// readCreatureFaces reads testdata/creature_faces.txt: key and name.
func readCreatureFaces(t *testing.T) []creatureFace {
	t.Helper()
	b, err := os.ReadFile(creatureFacesFile)
	if err != nil {
		t.Fatal(err)
	}
	var out []creatureFace
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, name, _ := strings.Cut(line, "\t")
		out = append(out, creatureFace{key: key, name: name})
	}
	return out
}

func writeCreatureFaces(t *testing.T, faces []creatureFace) {
	t.Helper()
	var b strings.Builder
	b.WriteString("# Every catalogued creature face (both faces of a double-faced card): <catalog key>\\t<face name>.\n")
	b.WriteString("# Generated from the Scryfall dump by scripts/printed-ability-rows.sh; TestCreatureFaceListIsCurrent checks it nightly.\n")
	for _, f := range faces {
		fmt.Fprintf(&b, "%s\t%s\n", f.key, f.name)
	}
	if err := os.WriteFile(creatureFacesFile, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// faceText is a creature face's printed text from the oracle fixture.
func faceText(fixture map[string]OracleCard, key string) (string, bool) {
	base, face := BaseOracleID(key)
	c, ok := fixture[base]
	if !ok {
		return "", false
	}
	faces := c.AllFaces()
	if face >= len(faces) {
		return "", false
	}
	return faces[face].Text, true
}

// TestEveryCreatureFaceHasACompletePrintedGrouping: every creature face
// groups (derived or declared) with an implementation for every printed
// non-keyword ability, and a row or slot no ability claims is only ever
// a keyword's.
func TestEveryCreatureFaceHasACompletePrintedGrouping(t *testing.T) {
	fixture := loadOracleFixture(t)
	faces := readCreatureFaces(t)
	if len(faces) == 0 {
		t.Fatal("creature_faces.txt lists no face")
	}
	var missing []string
	for _, f := range faces {
		text, ok := faceText(fixture, f.key)
		if !ok {
			t.Errorf("%s (%s): no oracle fixture text", f.key, f.name)
			continue
		}
		if msg := groupingProblem(effects.Defs[f.key], text, fullCard(f.key), f.key); msg != "" {
			missing = append(missing, fmt.Sprintf("%s (%s): %s", f.key, f.name, msg))
		}
	}
	if len(missing) > 0 {
		t.Errorf("%d of %d creature faces have no complete printed-ability grouping; run scripts/printed-ability-rows.sh and hand-fix what it reports:\n%s",
			len(missing), len(faces), strings.Join(missing, "\n"))
	}
}

// fullCard reports whether the catalog entry filed under key declares
// every clause implemented.
func fullCard(key string) bool {
	s, ok := effects.Registry[key]
	if !ok {
		base, _ := BaseOracleID(key)
		s = effects.Registry[base]
	}
	return s.Spec().Completeness == effects.CompletenessFull
}

// groupingProblem is why a face's grouping is not complete, "" when it
// is. A NoRows ability is complete when it works outside a game (or the
// engine reads it off the printed card), or when the card is not Full
// (its caveats say what it does not implement).
func groupingProblem(d *game.CardDef, text string, full bool, key string) string {
	abilities, ok := game.PrintedAbilitiesOf(d, text)
	if !ok {
		return "no grouping"
	}
	if d == nil {
		return ""
	}
	claimed := map[string]bool{}
	keywords := false
	para := -1
	for _, a := range abilities {
		if a.Keyword != "" {
			keywords = true
			continue
		}
		para++
		if a.Rows.NoRows && full && !outsideGameRE.MatchString(proposeNorm(a.Text)) && !implementedElsewhere()[fmt.Sprintf("%s\t%d", key, para)] {
			return fmt.Sprintf("%q is declared as no row on a card that declares every clause implemented, and printed_ability_elsewhere.txt does not list it", a.Text)
		}
		for kind, idx := range [][]int{a.Rows.Triggered, a.Rows.Activated, a.Rows.Mana, a.Rows.Static, a.Rows.Replacements} {
			for _, i := range idx {
				claimed[fmt.Sprintf("%c%d", "tamsr"[kind], i)] = true
			}
		}
		for _, s := range a.Rows.Slots {
			name, _, _ := strings.Cut(s, "~")
			claimed["f"+name] = true
		}
	}
	var unclaimed []string
	for kind, n := range []int{len(d.Triggered), len(d.Activated), len(d.ManaAbilities), len(d.Static), len(d.Replacements)} {
		for i := 0; i < n; i++ {
			if !claimed[fmt.Sprintf("%c%d", "tamsr"[kind], i)] && !keywordRow(d, kind, i) {
				unclaimed = append(unclaimed, fmt.Sprintf("%c%d", "tamsr"[kind], i))
			}
		}
	}
	for _, s := range game.PrintedAbilitySlotsOf(d) {
		if !claimed["f"+s] {
			unclaimed = append(unclaimed, "f"+s)
		}
	}
	// A row no printed paragraph claims is a keyword's when the card
	// prints a keyword line, and an intrinsic ability's when it prints
	// no rules text at all (Dryad Arbor's Forest mana ability, CR
	// 305.6).
	if len(unclaimed) > 0 && !keywords && len(abilities) > 0 {
		return fmt.Sprintf("rows and slots no printed ability claims: %v", unclaimed)
	}
	return ""
}

// printedAbilityElsewhereFile lists the printed abilities of Full cards
// that no slot of the card's definition implements: the engine reads
// them off the card's oracle ID or printed data somewhere else (a rule
// in the zone-change path, a hook keyed by name). They are declared
// NoRows, so a part lends their text alone. One line each:
// "<catalog key>\t<paragraph index>\t<where it is implemented>". The
// list may only shrink: moving such an ability into a slot of the
// definition makes it lendable.
const printedAbilityElsewhereFile = "testdata/printed_ability_elsewhere.txt"

var elsewhereCache map[string]bool

// implementedElsewhere is printedAbilityElsewhereFile's key and
// paragraph index pairs.
func implementedElsewhere() map[string]bool {
	if elsewhereCache != nil {
		return elsewhereCache
	}
	elsewhereCache = map[string]bool{}
	b, err := os.ReadFile(printedAbilityElsewhereFile)
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.SplitN(line, "\t", 3)
		if len(f) == 3 {
			elsewhereCache[f[0]+"\t"+f[1]] = true
		}
	}
	return elsewhereCache
}

// keywordRow reports whether the catalog marks a row as a keyword's own.
func keywordRow(d *game.CardDef, kind, i int) bool {
	switch kind {
	case 0:
		return d.Triggered[i].Keyword != ""
	case 1:
		a := d.Activated[i]
		return a.Cycling || a.Equip || a.Ninjutsu || a.Unearth || a.Reconfigure || a.ClassLevel || a.Boast || a.PowerUp
	case 3:
		return len(d.Static[i].Keywords) > 0
	}
	return false
}

// TestCreatureFaceListIsCurrent keeps creature_faces.txt equal to the
// dump's catalogued creature faces. Dump-gated, as the oracle fixture's
// freshness test is.
func TestCreatureFaceListIsCurrent(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" || *proposePrintedRowsFlag {
		t.Skip("CMDCTRL_SCRYFALL_DUMP unset; the creature face list is checked against the dump nightly")
	}
	want := map[string]bool{}
	for _, f := range creatureFacesFromDump(t, path) {
		want[f.key] = true
	}
	got := map[string]bool{}
	for _, f := range readCreatureFaces(t) {
		got[f.key] = true
		if !want[f.key] {
			t.Errorf("creature_faces.txt lists %s (%s), which is not a catalogued creature face in the dump", f.key, f.name)
		}
	}
	for k := range want {
		if !got[k] {
			t.Errorf("catalogued creature face %s is missing from creature_faces.txt; run scripts/printed-ability-rows.sh", k)
		}
	}
}

// TestDeclaredPrintedAbilityRowsAreUsed: every line of
// printed_ability_rows.txt is a catalogued creature face's, and applies
// (a line the card's text no longer fits is a stale declaration).
func TestDeclaredPrintedAbilityRowsAreUsed(t *testing.T) {
	fixture := loadOracleFixture(t)
	faces := map[string]bool{}
	for _, f := range readCreatureFaces(t) {
		faces[f.key] = true
	}
	for _, key := range effects.DeclaredPrintedAbilityKeys() {
		if !faces[key] {
			t.Errorf("printed_ability_rows.txt declares %s, which is not a catalogued creature face", key)
			continue
		}
		d := effects.Defs[key]
		if d == nil {
			t.Errorf("printed_ability_rows.txt declares %s, which has no definition", key)
			continue
		}
		text, _ := faceText(fixture, key)
		if got := len(game.PrintedAbilityParagraphs(text)); got != len(d.PrintedAbilityRows) {
			t.Errorf("%s: declares %d abilities, its text has %d paragraphs", key, len(d.PrintedAbilityRows), got)
		}
	}
}

// TestProposePrintedAbilityRows is the generator; see the file comment.
func TestProposePrintedAbilityRows(t *testing.T) {
	if !*proposePrintedRowsFlag {
		t.Skip("run with -propose-printed-rows (scripts/printed-ability-rows.sh)")
	}
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Fatal("-propose-printed-rows needs CMDCTRL_SCRYFALL_DUMP pointing at the Scryfall dump")
	}
	faces := creatureFacesFromDump(t, path)
	writeCreatureFaces(t, faces)
	// The text the CI test reads is the oracle fixture's; propose
	// against it.
	fixture := loadOracleFixture(t)
	for i := range faces {
		if text, ok := faceText(fixture, faces[i].key); ok {
			faces[i].text = text
		}
	}

	existing := readDeclarationLines(t)
	filed := map[string]bool{}
	for _, k := range effects.DeclaredPrintedAbilityKeys() {
		filed[k] = true
	}
	lines := map[string]string{}
	var report []string
	placed, kept, derived := 0, 0, 0
	for _, f := range faces {
		d := effects.Defs[f.key]
		full := fullCard(f.key)
		// A hand-fixed line is kept even when it no longer fits: the CI
		// test names it, and a person fixes it.
		if line, keep := existing[f.key]; keep && (strings.HasSuffix(line, "\thand") || groupingProblem(d, f.text, full, f.key) == "") {
			lines[f.key] = line
			kept++
			continue
		}
		// The definition as its card file declares it, without a line
		// of the file.
		var probe game.CardDef
		if d != nil {
			probe = *d
			if filed[f.key] {
				probe.PrintedAbilityRows = nil
			}
			if groupingProblem(&probe, f.text, full, f.key) == "" {
				derived++
				continue
			}
		}
		pr := proposePrintedRows(d, f.text, full)
		spec, ok := game.FormatPrintedAbilityRows(pr.rows)
		if ok {
			probe.PrintedAbilityRows = pr.rows
			if msg := groupingProblem(&probe, f.text, full, f.key); msg != "" {
				pr.problems = append(pr.problems, msg)
			} else {
				lines[f.key] = fmt.Sprintf("%s\t%s\t%s", f.key, spec, f.name)
				placed++
			}
		}
		if len(pr.problems) > 0 {
			report = append(report, fmt.Sprintf("%s\t%s\t%s\n\t%s\n\t%s", f.key, f.name, spec,
				strings.Join(pr.problems, "\n\t"), strings.ReplaceAll(f.text, "\n", "\n\t| ")))
		}
	}
	writeDeclarationLines(t, lines)
	t.Logf("%d creature faces: %d derived, %d declarations kept, %d proposed, %d reported", len(faces), derived, kept, placed, len(report))
	if *printedRowsReportFlag != "" {
		if err := os.WriteFile(*printedRowsReportFlag, []byte(strings.Join(report, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func readDeclarationLines(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(printedAbilityRowsFile))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, _, _ := strings.Cut(line, "\t")
		if *printedRowsFreshFlag && !strings.HasSuffix(line, "\thand") {
			continue
		}
		out[key] = line
	}
	return out
}

func writeDeclarationLines(t *testing.T, lines map[string]string) {
	t.Helper()
	keys := make([]string, 0, len(lines))
	for k := range lines {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# printed_ability_rows.txt — declared printed-ability groupings (printed_ability_rows.go).\n")
	b.WriteString("# Written by scripts/printed-ability-rows.sh; one line per catalog key: <key>\\t<grouping>\\t<name>.\n")
	for _, k := range keys {
		b.WriteString(lines[k])
		b.WriteByte('\n')
	}
	if err := os.WriteFile(filepath.FromSlash(printedAbilityRowsFile), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestDerivedPrintedGroupingsMatchTheirParagraphs is the proof that the
// derivation stays exact: for every catalogued creature face whose
// grouping is derived (no declaration), every row lands on a paragraph
// of its own kind. A triggered row the catalog marks as a keyword's
// lands on the paragraph that begins with that keyword, any other on a
// triggered paragraph; an activated row on an activated paragraph or
// the paragraph its label prints (the text, a part of it, its cost or
// its leading keyword: a keyword's row such as cycling's); a
// mana row on a mana paragraph; a static row (unmarked) or a
// replacement on a static paragraph.
func TestDerivedPrintedGroupingsMatchTheirParagraphs(t *testing.T) {
	fixture := loadOracleFixture(t)
	n := 0
	for _, f := range readCreatureFaces(t) {
		d := effects.Defs[f.key]
		if d == nil || len(d.PrintedAbilityRows) > 0 {
			continue
		}
		text, _ := faceText(fixture, f.key)
		abilities, ok := game.PrintedAbilitiesOf(d, text)
		if !ok {
			continue
		}
		for _, a := range abilities {
			if a.Keyword != "" {
				continue
			}
			n++
			class := game.PrintedParagraphClass(a.Text)
			norm := proposeNorm(a.Text)
			bad := func(format string, args ...any) {
				t.Errorf("%s (%s): %q: "+format, append([]any{f.key, f.name, a.Text}, args...)...)
			}
			for _, i := range a.Rows.Triggered {
				if kw := d.Triggered[i].Keyword; kw != "" {
					if !strings.HasPrefix(norm, strings.ToLower(kw)) {
						bad("keyword row t%d (%s) on a paragraph that does not begin with it", i, kw)
					}
				} else if class != "triggered" {
					bad("triggered row t%d on a %s paragraph", i, class)
				}
			}
			for _, i := range a.Rows.Activated {
				if class != "activated" && !labelPrintedBy(d.Activated[i].Label, a.Text) {
					bad("activated row a%d %q is not printed by it", i, d.Activated[i].Label)
				}
			}
			for _, i := range a.Rows.Mana {
				if class != "mana" {
					bad("mana row m%d on a %s paragraph", i, class)
				}
			}
			for _, i := range a.Rows.Static {
				if kws := d.Static[i].Keywords; len(kws) > 0 {
					if !strings.HasPrefix(norm, strings.ToLower(kws[0])) {
						bad("keyword static s%d (%v) on a paragraph that does not begin with it", i, kws)
					}
				} else if class != "static" {
					bad("static row s%d on a %s paragraph", i, class)
				}
			}
			if len(a.Rows.Replacements) > 0 && class != "static" {
				bad("replacements on a %s paragraph", class)
			}
			if len(a.Rows.Slots) > 0 || a.Rows.NoRows || a.Rows.Shared {
				bad("a derived grouping names %+v", a.Rows)
			}
		}
	}
	if n < 10000 {
		t.Errorf("checked %d derived abilities; the derivation should group far more", n)
	}
}

// labelPrintedBy reports whether an activated row's label is printed by
// a paragraph as the derivation reads it: the paragraph's text (or its
// body after an ability word, or one comma-separated part), its cost,
// or the keyword it begins with.
func labelPrintedBy(label, paragraph string) bool {
	l, p := proposeNorm(label), proposeNorm(paragraph)
	if l == p || strings.HasSuffix(p, " — "+l) {
		return true
	}
	for _, part := range strings.FieldsFunc(p, func(r rune) bool { return r == ',' || r == ';' }) {
		if strings.TrimSpace(part) == l {
			return true
		}
	}
	if lc, ok := costOf(l); ok {
		pc, ok := costOf(p)
		return ok && pc == lc
	}
	first := strings.Fields(l)[0]
	return p == l || strings.HasPrefix(p, first+" ") || strings.HasPrefix(p, l)
}

// TestPrintedAbilityElsewhereListIsUsed: every line of
// printed_ability_elsewhere.txt names a creature face whose paragraph
// is declared NoRows on a Full card; a line that no longer applies is
// removed.
func TestPrintedAbilityElsewhereListIsUsed(t *testing.T) {
	fixture := loadOracleFixture(t)
	for k := range implementedElsewhere() {
		key, idx, _ := strings.Cut(k, "\t")
		d := effects.Defs[key]
		text, ok := faceText(fixture, key)
		if d == nil || !ok {
			t.Errorf("printed_ability_elsewhere.txt: %s is no catalogued face", key)
			continue
		}
		abilities, _ := game.PrintedAbilitiesOf(d, text)
		para, found := -1, false
		for _, a := range abilities {
			if a.Keyword != "" {
				continue
			}
			para++
			if fmt.Sprint(para) == idx {
				found = a.Rows.NoRows
			}
		}
		if !found || !fullCard(key) {
			t.Errorf("printed_ability_elsewhere.txt: %s paragraph %s is not a NoRows ability of a Full card; remove the line", key, idx)
		}
	}
}
