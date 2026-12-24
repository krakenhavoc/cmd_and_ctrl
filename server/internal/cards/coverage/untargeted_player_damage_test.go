package coverage

import (
	"bufio"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// untargeted_player_damage_test.go — #7313: a spell or ability that
// has a target and also damages a player it doesn't target (Smash to Smithereens) declares
// Purpose.DamagesUntargetedPlayer. Smart auto-pass passes a window with
// an answer in hand when that declaration is missing, so a card whose
// text looks like it either declares the fact or is on
// undeclaredPlayerDamageFile with the reason it does not.
//
// The patterns are wide on purpose and read a whole spell, or one line of
// a permanent, as one text. They can only find words, so the file holds
// the false hits. A declaring card must also be a hit, so the fact is
// never set on a card that does not print it.

// undeclaredPlayerDamageFile pins the cards the patterns find that
// declare nothing, one "<card> | <reason>" a line.
const undeclaredPlayerDamageFile = "testdata/undeclared_player_damage.txt"

var (
	// playerDescriptionRE is a player named only to describe something
	// else: "creature an opponent controls", "deals combat damage to a
	// player".
	playerDescriptionRE = regexp.MustCompile(`\b(?:an opponent|(?:your|its|their) opponents|that player|defending player|each player|each opponent|(?:any )?(?:number of )?target (?:player|opponent)s?|the player|another player) (?:both )?(?:each )?(?:owns? (?:and|or) )?(?:controls?|owns?)\b` +
		`|(?:deals?|dealt) (?:combat |noncombat )?damage to (?:a|an|one or more|one of your|any) (?:other )?(?:player|opponent)s?`)
	// targetedPlayerRE is a player as a target, with or without another
	// kind beside it ("target player or planeswalker").
	targetedPlayerRE = regexp.MustCompile(`\btarget (?:player|opponent)s?\b|\bor (?:target )?(?:player|opponent)\b`)
	untargetedRE     = regexp.MustCompile(`\bdamage\b[^.\n]*\bto\b[^.\n]*\b(?:controllers?|owners?|players?|opponents?|them|him or her)\b`)
	targetRE         = regexp.MustCompile(`\btargets?\b`)
	// everyPlayerRE is damage to players no target of the item names, which
	// also counts beside a target player.
	everyPlayerRE = regexp.MustCompile(`\bdamage\b[^.\n]*\bto\b[^.\n]*\b(?:each (?:other )?(?:player|opponent)|other opponents)\b|\bany player may have\b`)
	bulletRE      = regexp.MustCompile(`\n•`)
)

// damagesUntargetedPlayerText reports whether the card's text looks like
// a target beside damage to a player not targeted.
// A spell is read whole; a permanent one line (with its bullets) at a
// time.
func damagesUntargetedPlayerText(c OracleCard, spell bool) bool {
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
			rest := targetedPlayerRE.ReplaceAllString(playerDescriptionRE.ReplaceAllString(u, ""), "")
			otherTarget := targetRE.MatchString(targetedPlayerRE.ReplaceAllString(u, ""))
			if (otherTarget && untargetedRE.MatchString(rest)) || (targetRE.MatchString(u) && everyPlayerRE.MatchString(rest)) {
				return true
			}
		}
	}
	return false
}

// declaresUntargetedPlayerDamage reports whether a Spec declares the fact
// where smart auto-pass reads it: the card, a spell's mode, or an
// activated or triggered row, an emblem's included.
func declaresUntargetedPlayerDamage(s effects.Spec) bool {
	if s.Purpose.DamagesUntargetedPlayer {
		return true
	}
	if s.Modes != nil {
		for _, o := range s.Modes.Options {
			if o.Purpose.DamagesUntargetedPlayer {
				return true
			}
		}
	}
	for _, a := range s.Activated {
		if a.Purpose.DamagesUntargetedPlayer {
			return true
		}
	}
	rows := [][]game.TriggeredAbility{s.Triggered}
	if s.Emblem != nil {
		rows = append(rows, s.Emblem.Triggered)
	}
	for _, e := range s.MoreEmblems {
		rows = append(rows, e.Triggered)
	}
	for _, ts := range rows {
		for _, t := range ts {
			if t.Purpose.DamagesUntargetedPlayer {
				return true
			}
		}
	}
	return false
}

func loadUndeclaredPlayerDamage(t *testing.T) map[string]bool {
	t.Helper()
	f, err := os.Open(undeclaredPlayerDamageFile)
	if err != nil {
		t.Fatalf("open %s: %v", undeclaredPlayerDamageFile, err)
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
		if !ok || strings.TrimSpace(reason) == "" {
			t.Fatalf("%s:%d: want \"<card> | <reason>\", got %q", undeclaredPlayerDamageFile, n, line)
		}
		if out[name] {
			t.Fatalf("%s:%d: %q is listed twice", undeclaredPlayerDamageFile, n, name)
		}
		out[name] = true
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read %s: %v", undeclaredPlayerDamageFile, err)
	}
	return out
}

func TestDamageToAnUntargetedPlayerIsDeclared(t *testing.T) {
	fx := loadOracleFixture(t)
	declared, spell := map[string]bool{}, map[string]bool{}
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		declared[base] = declared[base] || declaresUntargetedPlayerDamage(s)
		// The fixture has no type line; a Spec that resolves is a spell.
		spell[base] = spell[base] || s.OnResolve != nil || s.Modes != nil
	}
	pinned := loadUndeclaredPlayerDamage(t)
	var missing, wrong []string
	n := 0
	for id, d := range declared {
		card, ok := fx[id]
		if !ok {
			if d {
				t.Errorf("%s declares DamagesUntargetedPlayer and has no oracle fixture to check it against", id)
			}
			continue
		}
		hit := damagesUntargetedPlayerText(card, spell[id])
		if d {
			n++
		}
		switch {
		case d && !hit:
			wrong = append(wrong, card.Name)
		case d && pinned[card.Name]:
			t.Errorf("%s declares the fact; delete its line in %s", card.Name, undeclaredPlayerDamageFile)
		case hit && !d && !pinned[card.Name]:
			missing = append(missing, card.Name)
		}
		if hit {
			delete(pinned, card.Name)
		}
	}
	if n == 0 {
		t.Fatal("no catalog card declares DamagesUntargetedPlayer — a guard that reads nothing passes everything")
	}
	t.Logf("%d cards declare DamagesUntargetedPlayer", n)
	sort.Strings(missing)
	sort.Strings(wrong)
	if len(missing) > 0 {
		t.Errorf("these cards look like they damage a player they don't target, beside another target, and declare nothing (#7313): "+
			"set Purpose.DamagesUntargetedPlayer on the slot that does it (the card, the mode, the row), or add a line with the reason to %s:\n  %s",
			undeclaredPlayerDamageFile, strings.Join(missing, "\n  "))
	}
	if len(wrong) > 0 {
		t.Errorf("these cards declare DamagesUntargetedPlayer and their text doesn't print it:\n  %s", strings.Join(wrong, "\n  "))
	}
	for name := range pinned {
		t.Errorf("%s lists %q, which the patterns no longer find; delete the line", undeclaredPlayerDamageFile, name)
	}
}
