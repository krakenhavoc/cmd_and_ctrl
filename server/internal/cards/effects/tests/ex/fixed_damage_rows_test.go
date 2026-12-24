package testsex

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// fixed_damage_rows_test.go — #7099: a row that deals a printed amount of
// damage to a target it picks declares it (DamageToTarget). Undeclared, the
// bot prices the pick as removing the whole permanent: Krovikan Plague's 1
// damage at a 3/3.

// fixedDamageRow finds "deals 2 damage to any target", "1 damage to target
// creature": a printed number dealt to a target clause. Damage divided as
// you choose, or the next N damage a shield moves, is not a fixed amount to
// a pick.
var fixedDamageRow = regexp.MustCompile(`(?i)(the next )?\b(\d+) damage to (?:any\b|(?:up to (?:one|two|three) )?(?:another |other )?target\b)`)

// fixedDamageExempt are the activated rows that name a printed amount and
// declare none: most because the amount is not certain, and those marked
// "open" because their other clauses need declaring with it. A stale entry
// fails.
var fixedDamageExempt = map[string]string{
	"Chandra Ablaze":            "only if a red card was discarded",
	"Land's Edge":               "only if a land card was discarded",
	"Lyzolda, the Blood Witch":  "only if the sacrificed creature was red",
	"Niko Aris":                 "2 for each card drawn this turn",
	"Sorcerer's Wand":           "2 instead of 1 if the creature is a Wizard",
	"Stormscale Anarch":         "4 instead of 2 if the discarded card was multicolored",
	"Goblin Test Pilot":         "the target is chosen at random",
	"Chandra, Bold Pyromancer":  "open: the 10 damage also sweeps that player's creatures and planeswalkers",
	"Denethor, Stone Seer":      "open: the damage is the second clause, beside a player who becomes the monarch",
	"Do Walk Probe":             "open: each row does something else as well",
	"Ellie, Vengeful Hunter":    "open: the row also makes its source indestructible",
	"Everything Pizza":          "open: the damage is one of three clauses",
	"Garruk Relentless":         "open: the creature deals its power back to him",
	"Nicol Bolas, Planeswalker": "open: the pick also discards and sacrifices seven",
	"Path to the World Tree":    "open: the damage is the second clause, beside a life loss",
	"Survey Mechan":             "open: the second clause draws three cards and gains 3 life",
	"Way of the Warlord":        "open: 2 damage to each of two clauses",
}

// undeclaredFixedDamageTriggers is how many triggered rows, and modes of any
// row, still name a printed amount dealt to a target without declaring it.
// A few are conditional or multiply it, and cannot declare one. It may only
// fall: a new row declares its damage, and declaring an old one lowers
// this number.
const undeclaredFixedDamageTriggers = 151

// fixedDamage is the printed amount text deals to a target; 0 when none.
func fixedDamage(text string) int {
	for _, m := range fixedDamageRow.FindAllStringSubmatch(text, -1) {
		if m[1] == "" {
			n, _ := strconv.Atoi(m[2])
			return n
		}
	}
	return 0
}

func declaresDamage(p game.Purpose, n int) bool {
	if p.Targets == nil {
		return false
	}
	for _, e := range p.Targets.List() {
		if e.Damage == n {
			return true
		}
	}
	return false
}

func TestActivatedFixedDamageRowsDeclareIt(t *testing.T) {
	used := map[string]bool{}
	found := 0
	check := func(s effects.Spec, a effects.ActivatedAbility) {
		n := fixedDamage(a.Label)
		if n == 0 || a.Targets == nil {
			return
		}
		found++
		switch declared := declaresDamage(a.Purpose, n); {
		case !declared && fixedDamageExempt[s.Name] == "":
			t.Errorf("%s: %q deals %d damage to a target and does not declare it: effects.ForTargets(effects.DamageToTarget(slot, %d))", s.Name, a.Label, n, n)
		case !declared:
			used[s.Name] = true
		}
	}
	for _, s := range effects.All() {
		for _, a := range s.Activated {
			check(s, a)
		}
		for _, g := range s.Grants {
			for _, a := range g.Activated {
				check(s, a)
			}
		}
	}
	if found < 300 {
		t.Errorf("the pattern found %d activated rows; it no longer reads the catalog's labels", found)
	}
	for name := range fixedDamageExempt {
		if !used[name] {
			t.Errorf("%s is exempt but has no undeclared row", name)
		}
	}
}

func TestUndeclaredFixedDamageTriggersOnlyFall(t *testing.T) {
	var undeclared []string
	modes := func(card string, m *game.ModeSpec) {
		if m == nil {
			return
		}
		for _, o := range m.Options {
			if n := fixedDamage(o.Label); n > 0 && o.Targets != nil && !declaresDamage(o.Purpose, n) {
				undeclared = append(undeclared, card+": "+o.Label)
			}
		}
	}
	triggers := func(card string, ts []game.TriggeredAbility) {
		for _, tr := range ts {
			modes(card, tr.Modes)
			if n := fixedDamage(tr.Key); n > 0 && tr.Targets != nil && !declaresDamage(tr.Purpose, n) {
				undeclared = append(undeclared, tr.Key)
			}
		}
	}
	for _, s := range effects.All() {
		triggers(s.Name, s.Triggered)
		for _, a := range s.Activated {
			modes(s.Name, a.Modes)
		}
		for _, g := range s.Grants {
			triggers(s.Name, g.Triggered)
			for _, a := range g.Activated {
				modes(s.Name, a.Modes)
			}
		}
	}
	if len(undeclared) != undeclaredFixedDamageTriggers {
		sort.Strings(undeclared)
		t.Errorf("%d triggered rows and modes deal printed damage to a target and declare none, want %d; declare a new one, or lower the number after declaring an old one:\n%s",
			len(undeclared), undeclaredFixedDamageTriggers, strings.Join(undeclared, "\n"))
	}
}
