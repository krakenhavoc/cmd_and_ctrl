package coverage

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// search_cast_purpose_test.go — #6696: the declarations the bot reads for
// a search on the stack and for a "whenever you cast" engine are held to
// the printed words in both directions.

// searchSentence is a spell's own instruction to search, at the start of
// a paragraph or of a later sentence. A search under a condition, a mode
// or an ability word starts otherwise. The capital S and the full stop
// keep out "if you do, search" and a cost's ": Search".
var searchSentence = regexp.MustCompile(`(?:^|\. )Search your library\b`)

// printsSearch reports whether a face's own text searches the library.
func printsSearch(text string) bool {
	for _, c := range oracletext.Clauses(text, nil) {
		line := oracletext.StripReminder(c.Text)
		if c.Kind != oracletext.ClauseOther || strings.HasPrefix(line, "•") {
			// A trigger's or an activated ability's search is the
			// ability's, not the spell's.
			continue
		}
		for _, at := range searchSentence.FindAllStringIndex(line, -1) {
			// "library and/or graveyard" may leave the library alone.
			if !strings.HasPrefix(line[at[1]:], " and/or") {
				return true
			}
		}
	}
	return false
}

func TestSearchesLibraryMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		base, face, split := strings.Cut(spec.OracleID, "#")
		got := spec.Purpose.SearchesLibrary
		if got {
			declared++
		}
		card, ok := fx[base]
		if !ok {
			if got {
				t.Errorf("%s declares SearchesLibrary and has no oracle fixture", spec.Name)
			}
			continue
		}
		faces := card.AllFaces()
		i := 0
		if split {
			n, err := strconv.Atoi(face)
			if err != nil {
				continue
			}
			i = n
		}
		if i >= len(faces) {
			continue
		}
		if want := printsSearch(faces[i].Text); got != want {
			t.Errorf("%s declares SearchesLibrary %v, its printed text gives %v", spec.Name, got, want)
		}
	}
	if declared == 0 {
		t.Error("no card declares SearchesLibrary")
	}
}

// castDrawWords and castTokenWords are a "whenever you cast" trigger that
// does nothing but draw, or create creature tokens of a printed size,
// with no condition beyond the kind of spell. A capitalised kind is a
// creature subtype, Purpose.FiresSubtype (#8385: Deeproot Waters'
// "Merfolk spell"). Magecraft's "Whenever you cast or copy" is the same
// trigger on a copy too (#10226: Archmage Emeritus).
var (
	castKindWords = `^(?:Magecraft — )?Whenever you cast (?:or copy )?an? (?:(artifact|enchantment|colorless creature|creature|noncreature|legendary|historic|instant or sorcery|[A-Z][a-z]+) )?spell, (?:you may )?`
	castDrawWords = regexp.MustCompile(castKindWords + `draw (a|two) cards?\.$`)
	// castAnyDrawWords is a player's cast that draws its controller a
	// card (#10339: Niv-Mizzet, Parun). The row declares the share the
	// controller's own casts set off, a you_cast row like the above.
	castAnyDrawWords = regexp.MustCompile(`^Whenever a player casts an (instant or sorcery) spell, you draw (a|two) cards?\.$`)
	castTokenWords   = regexp.MustCompile(castKindWords + `create an? (\d+)/(\d+) [^."]*creature token(?: with ([^."]*))?\.$`)
	// castManifestWords is Ugin's Mastery's (#7331).
	castManifestWords = regexp.MustCompile(castKindWords + `manifest the top card of your library\.$`)
	searchPayWords    = regexp.MustCompile(`^Whenever an opponent searches their library, `)
)

// castKinds is CastSpells for each printed kind.
var castKinds = map[string]string{
	"":                   "",
	"artifact":           game.CastSpellsArtifact,
	"creature":           game.CastSpellsCreature,
	"colorless creature": game.CastSpellsColorlessCreature,
	"enchantment":        game.CastSpellsEnchantment,
	"historic":           game.CastSpellsHistoric,
	"legendary":          game.CastSpellsLegendary,
	"noncreature":        game.CastPayoffNoncreature,
	"instant or sorcery": game.CastPayoffInstantOrSorcery,
}

// undeclaredCastEngines are the cards that print such a trigger and leave
// it undeclared, with why.
var undeclaredCastEngines = map[string]string{
	"Type-03 Borg Vessel": "the trigger exists only at seven charge counters, which a card in hand does not have",
	"Storyteller Pixie":   "an Adventure spell is the card's other face, which its type line does not name",
}

// castSubtype is the creature subtype a printed kind names, "" for none:
// a capitalised word is one.
func castSubtype(kind string) string {
	if kind == "" || kind[0] < 'A' || kind[0] > 'Z' {
		return ""
	}
	return kind
}

func TestCastEngineRowsMatchThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	type row struct {
		kind, sub        string
		draws, tokens    int
		manifests        int
		power, toughness int
		keywords         string
	}
	seen := 0
	for _, spec := range effects.All() {
		if strings.Contains(spec.OracleID, "#") {
			continue
		}
		card, ok := fx[spec.OracleID]
		if !ok || len(card.AllFaces()) != 1 {
			continue
		}
		var want []row
		for _, line := range strings.Split(oracletext.StripReminder(card.AllFaces()[0].Text), "\n") {
			line = strings.TrimSpace(line)
			if m := castDrawWords.FindStringSubmatch(line); m != nil {
				n := 1
				if m[2] == "two" {
					n = 2
				}
				want = append(want, row{kind: castKinds[m[1]], sub: castSubtype(m[1]), draws: n})
			} else if m := castAnyDrawWords.FindStringSubmatch(line); m != nil {
				n := 1
				if m[2] == "two" {
					n = 2
				}
				want = append(want, row{kind: castKinds[m[1]], draws: n})
			} else if m := castTokenWords.FindStringSubmatch(line); m != nil {
				p, _ := strconv.Atoi(m[2])
				q, _ := strconv.Atoi(m[3])
				want = append(want, row{kind: castKinds[m[1]], sub: castSubtype(m[1]), tokens: 1, power: p, toughness: q,
					keywords: strings.ReplaceAll(m[4], " and ", ",")})
			} else if m := castManifestWords.FindStringSubmatch(line); m != nil {
				want = append(want, row{kind: castKinds[m[1]], sub: castSubtype(m[1]), manifests: 1})
			}
		}
		var got []row
		for _, tr := range spec.Triggered {
			p := tr.Purpose
			// A row that does something else (a team counter, an impulse,
			// damage) is another clause's.
			if p.Fires != game.FiresYouCast || (p.Draws == 0 && p.CreatureTokens == 0 && p.Manifests == 0) {
				continue
			}
			got = append(got, row{p.CastSpells, p.FiresSubtype, p.Draws, p.CreatureTokens, p.Manifests, p.CreatureTokenPower, p.CreatureTokenToughness, p.CreatureTokenKeywords})
		}
		if why, ok := undeclaredCastEngines[spec.Name]; ok {
			if len(got) != 0 || len(want) == 0 {
				t.Errorf("%s is listed as undeclared (%s), but declares %v and prints %v", spec.Name, why, got, want)
			}
			continue
		}
		seen += len(got)
		if len(got) != len(want) {
			t.Errorf("%s declares %v, its printed triggers give %v", spec.Name, got, want)
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("%s declares %v, its printed trigger gives %v", spec.Name, got[i], want[i])
			}
		}
	}
	if seen == 0 {
		t.Error("no card declares a you_cast draw or token")
	}
}

// TestOpponentSearchRowsMatchThePrintedCard: every "whenever an opponent
// searches their library" trigger that gives its controller something
// declares it. Ob Nixilis, Unshackled's costs the searcher, and gives his
// controller nothing.
func TestOpponentSearchRowsMatchThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	want := map[string]game.Purpose{
		"Archivist of Oghma":      {Fires: game.FiresOpponentSearch, LifeGain: 1, Draws: 1},
		"Wan Shi Tong, Librarian": {Fires: game.FiresOpponentSearch, Draws: 1},
		"Ob Nixilis, Unshackled":  {},
	}
	found := map[string]bool{}
	for _, spec := range effects.All() {
		var got game.Purpose
		for _, tr := range spec.Triggered {
			if tr.Purpose.Fires == game.FiresOpponentSearch {
				got = tr.Purpose
			}
		}
		prints := false
		if card, ok := fx[spec.OracleID]; ok {
			for _, f := range card.AllFaces() {
				for _, line := range strings.Split(f.Text, "\n") {
					prints = prints || searchPayWords.MatchString(line)
				}
			}
		}
		w, known := want[spec.Name]
		if prints != known {
			t.Errorf("%s prints the trigger: %v, listed here: %v", spec.Name, prints, known)
		}
		if got != w {
			t.Errorf("%s declares %+v, want %+v", spec.Name, got, w)
		}
		if known {
			found[spec.Name] = true
		}
	}
	if len(found) != len(want) {
		t.Errorf("found %v of the %d cards", found, len(want))
	}
}

// searchForXSentence is a spell's own search for a card "with mana value
// X or less", in the library or the library and/or the graveyard (#8076:
// Green Sun's Zenith, Finale of Devastation, Chord of Calling).
var searchForXSentence = regexp.MustCompile(`(?:^|\. )Search your library\b[^.]*\bmana value X or less\b`)

// printsSearchForX reports whether a face's own text searches for a card
// of mana value X or less.
func printsSearchForX(text string) bool {
	for _, c := range oracletext.Clauses(text, nil) {
		line := oracletext.StripReminder(c.Text)
		if c.Kind != oracletext.ClauseOther || strings.HasPrefix(line, "•") {
			continue
		}
		// "mana value X or less, where X is ..." is a count, not the
		// spell's X (Eldritch Evolution).
		if searchForXSentence.MatchString(line) && !strings.Contains(line, "X or less, where X is") {
			return true
		}
	}
	return false
}

func TestSearchesForXMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		base, face, split := strings.Cut(spec.OracleID, "#")
		got := spec.Purpose.SearchesForX
		if got {
			declared++
		}
		card, ok := fx[base]
		if !ok {
			if got {
				t.Errorf("%s declares SearchesForX and has no oracle fixture", spec.Name)
			}
			continue
		}
		faces := card.AllFaces()
		i := 0
		if split {
			n, err := strconv.Atoi(face)
			if err != nil {
				continue
			}
			i = n
		}
		if i >= len(faces) {
			continue
		}
		if want := printsSearchForX(faces[i].Text); got != want {
			t.Errorf("%s declares SearchesForX %v, its printed text gives %v", spec.Name, got, want)
		}
	}
	if declared == 0 {
		t.Error("no card declares SearchesForX")
	}
}
