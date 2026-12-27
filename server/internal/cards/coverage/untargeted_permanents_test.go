package coverage

import (
	"bufio"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// untargeted_permanents_test.go — #8243: a spell or ability that has a
// target and also destroys, damages, exiles or returns permanents it
// doesn't target (Cleansing Beam) declares it, as a Sweep or as
// Purpose.HitsUntargetedPermanents. Smart auto-pass passes a window with a
// save in play when that declaration is missing, so a card whose text
// looks like it either declares the fact or is on
// undeclaredUntargetedPermanentsFile with the reason it does not. A
// permanent with the target's own name is left out: the window compares
// names itself.

// undeclaredUntargetedPermanentsFile pins the cards the patterns find that
// declare nothing, one "<card> | <reason>" a line.
const undeclaredUntargetedPermanentsFile = "testdata/undeclared_untargeted_permanents.txt"

var (
	sentenceEndRE = regexp.MustCompile(`[.\n]+`)
	// takesPermanentRE is what takes a permanent off the battlefield, or
	// could.
	takesPermanentRE = regexp.MustCompile(`\bdestroys?\b|\bdamage\b|\bexiles?\b|\breturns?\b|/-(?:[1-9]|x)`)
	// groupRE is a group of permanents, named as "each" or "all".
	groupRE = regexp.MustCompile(`\b(?:each|all)\b(?: of)?(?: the)?(?: other)?(?: [\w-]+){0,3} (?:creatures?|permanents?|artifacts?|enchantments?|lands?|planeswalkers?|vehicles?|tokens?)\b`)
	// eachOfRE picks out of a group already named, the targets: "each of
	// two target creatures", "each of those creatures".
	eachOfRE = regexp.MustCompile(`\beach of\b`)
	// notHitRE is a group that takes nothing itself: it deals the damage,
	// it is exiled from somewhere else, it holds what it is attached to,
	// or it is only described.
	notHitRE = regexp.MustCompile(`\bsame name\b|\bfor each\b|\beach creature you control[^.]* deals\b|\bequipment attached to\b|\bcreature cards?\b|\bprevent\b`)
)

// hitsUntargetedPermanentsText reports whether one spell, or one line of a
// permanent, looks like a target beside a group of permanents it takes.
func hitsUntargetedPermanentsText(c OracleCard, spell bool) bool {
	for _, f := range c.AllFaces() {
		var lines []string
		for _, line := range strings.Split(f.Text, "\n") {
			lines = append(lines, strings.ReplaceAll(oracletext.StripReminder(line), "’", "'"))
		}
		text := strings.ToLower(strings.Join(lines, "\n"))
		units := []string{text}
		if !spell {
			units = strings.Split(bulletRE.ReplaceAllString(text, " •"), "\n")
		}
		for _, u := range units {
			if !targetRE.MatchString(u) {
				continue
			}
			for _, s := range sentenceEndRE.Split(eachOfRE.ReplaceAllString(u, ""), -1) {
				if takesPermanentRE.MatchString(s) && groupRE.MatchString(s) && !notHitRE.MatchString(s) {
					return true
				}
			}
		}
	}
	return false
}

// declaresUntargetedPermanents reports whether a Spec declares the fact
// where the window reads it: the card, a spell's mode, or an activated or
// triggered row, an emblem's included. flag is set when one of them is
// HitsUntargetedPermanents rather than a Sweep.
func declaresUntargetedPermanents(s effects.Spec) (declared, flag bool) {
	all := []game.Purpose{s.Purpose}
	if s.Modes != nil {
		for _, o := range s.Modes.Options {
			all = append(all, o.Purpose)
		}
	}
	for _, a := range s.Activated {
		all = append(all, a.Purpose)
	}
	rows := slices.Clone(s.Triggered)
	if s.Emblem != nil {
		rows = append(rows, s.Emblem.Triggered...)
	}
	for _, e := range s.MoreEmblems {
		rows = append(rows, e.Triggered...)
	}
	for _, r := range rows {
		all = append(all, r.Purpose)
	}
	for _, p := range all {
		declared = declared || p.HitsUntargetedPermanents || !p.Sweep.IsZero()
		flag = flag || p.HitsUntargetedPermanents
	}
	return declared, flag
}

func loadUndeclaredUntargetedPermanents(t *testing.T) map[string]bool {
	t.Helper()
	f, err := os.Open(undeclaredUntargetedPermanentsFile)
	if err != nil {
		t.Fatalf("open %s: %v", undeclaredUntargetedPermanentsFile, err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, reason, ok := strings.Cut(line, " | ")
		if !ok || strings.TrimSpace(reason) == "" || out[name] {
			t.Fatalf("%s:%d: want one \"<card> | <reason>\" a card, got %q", undeclaredUntargetedPermanentsFile, n, line)
		}
		out[name] = true
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read %s: %v", undeclaredUntargetedPermanentsFile, err)
	}
	return out
}

func TestHitsOnUntargetedPermanentsAreDeclared(t *testing.T) {
	fx := loadOracleFixture(t)
	declared, flagged, spell := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		d, f := declaresUntargetedPermanents(s)
		declared[base] = declared[base] || d
		flagged[base] = flagged[base] || f
		// The fixture has no type line; a Spec that resolves is a spell.
		spell[base] = spell[base] || s.OnResolve != nil || s.Modes != nil
	}
	pinned := loadUndeclaredUntargetedPermanents(t)
	var missing, wrong []string
	n := 0
	for id, d := range declared {
		card, ok := fx[id]
		if !ok {
			if flagged[id] {
				t.Errorf("%s declares HitsUntargetedPermanents and has no oracle fixture to check it against", id)
			}
			continue
		}
		hit := hitsUntargetedPermanentsText(card, spell[id])
		if flagged[id] {
			n++
			if !hit {
				wrong = append(wrong, card.Name)
			}
		}
		switch {
		case d && pinned[card.Name]:
			t.Errorf("%s declares what it hits; delete its line in %s", card.Name, undeclaredUntargetedPermanentsFile)
		case hit && !d && !pinned[card.Name]:
			missing = append(missing, card.Name)
		}
		if hit {
			delete(pinned, card.Name)
		}
	}
	if n == 0 {
		t.Error("no catalog card declares HitsUntargetedPermanents — a guard that reads nothing passes everything")
	}
	t.Logf("%d cards declare HitsUntargetedPermanents", n)
	sort.Strings(missing)
	sort.Strings(wrong)
	if len(missing) > 0 {
		t.Errorf("these cards look like they take permanents they don't target, beside a target, and declare nothing (#8243): "+
			"set Purpose.Sweep or Purpose.HitsUntargetedPermanents on the slot that does it (the card, the mode, the row), or add a line with the reason to %s:\n  %s",
			undeclaredUntargetedPermanentsFile, strings.Join(missing, "\n  "))
	}
	if len(wrong) > 0 {
		t.Errorf("these cards declare HitsUntargetedPermanents and their text doesn't print it:\n  %s", strings.Join(wrong, "\n  "))
	}
	for name := range pinned {
		t.Errorf("%s lists %q, which the patterns no longer find; delete the line", undeclaredUntargetedPermanentsFile, name)
	}
}
