package effects

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printed_ability_rows.go — the declared printed-ability groupings of
// the catalog's creature cards (S82 GAP12, #6479; owner answer Q38).
//
// The Whiteboarder notes "one of its abilities" of any creature spell,
// so every catalogued creature face needs its rows grouped into its
// printed abilities (game.PrintedAbilitiesOf). Most are derived from the
// text. The rest are declared here, one line per catalog key, rather
// than in thousands of card files: printed_ability_rows.txt is written
// by the generator (scripts/printed-ability-rows.sh), which proposes
// each grouping from the card's Oracle text and its rows, and is then
// hand-fixed where it could not place something.
//
// A line is "<catalog key>\t<grouping>\t<name>": the grouping in
// game.FormatPrintedAbilityRows' spelling ("t0 | a1.s0 | fBlockRules"),
// one entry per non-keyword paragraph; the name is for a reader only.
// Lines starting with "#" and blank lines are ignored. A card that
// declares Spec.PrintedAbilityRows itself must not also have a line.
//
// The file is read once, at package initialisation (before any card's
// init registers it), and a malformed line panics: a declaration that
// silently stops applying is a card whose abilities can no longer be
// noted.

//go:embed printed_ability_rows.txt
var printedAbilityRowsFile string

// declaredPrintedAbilityRows is the parsed file, by catalog key.
var declaredPrintedAbilityRows = parsePrintedAbilityRowsFile(printedAbilityRowsFile)

// parsePrintedAbilityRowsFile reads the declaration file. It panics on a
// malformed line or a key declared twice.
func parsePrintedAbilityRowsFile(file string) map[string][]game.PrintedAbilityRows {
	out := map[string][]game.PrintedAbilityRows{}
	for n, line := range strings.Split(file, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 2 || fields[0] == "" {
			panic(fmt.Sprintf("printed_ability_rows.txt:%d: want <key>\\t<grouping>\\t<name>, got %q", n+1, line))
		}
		rows, ok := game.ParsePrintedAbilityRows(fields[1])
		if !ok {
			panic(fmt.Sprintf("printed_ability_rows.txt:%d: %q is not a grouping", n+1, fields[1]))
		}
		if _, dup := out[fields[0]]; dup {
			panic(fmt.Sprintf("printed_ability_rows.txt:%d: %s is declared twice", n+1, fields[0]))
		}
		out[fields[0]] = rows
	}
	return out
}

// printedAbilityRowsOf is a card's declared grouping: its Spec's own,
// else its line in printed_ability_rows.txt. It panics when both
// declare one.
func printedAbilityRowsOf(spec Spec) []game.PrintedAbilityRows {
	filed, ok := declaredPrintedAbilityRows[spec.OracleID]
	if len(spec.PrintedAbilityRows) > 0 && ok {
		panic(fmt.Sprintf("effects.Register: %q declares PrintedAbilityRows and has a line in printed_ability_rows.txt — keep one", spec.Name))
	}
	if ok {
		return filed
	}
	return spec.PrintedAbilityRows
}

// DeclaredPrintedAbilityKeys is every catalog key with a line in
// printed_ability_rows.txt, for the catalog-wide test.
func DeclaredPrintedAbilityKeys() []string {
	out := make([]string, 0, len(declaredPrintedAbilityRows))
	for k := range declaredPrintedAbilityRows {
		out = append(out, k)
	}
	return out
}
