package coverage

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// player_target_purpose_test.go is #8571's guard: a spell whose text says
// in one plain sentence what it does to a target player declares it on
// the clause (game.TargetPurpose). A bot reads nothing else of it: Mind
// Rot and Gitaxian Probe both name a player, and an undeclared Mind Rot
// looked no different from a Probe that had not been declared yet.
//
// Only a sentence an entry can say whole is asked about: a printed number
// of cards discarded or drawn, of life gained or lost, one permanent
// sacrificed, or damage to any target or a player. A counted amount ("for
// each Swamp you control"), an announced X that is not damage or a draw,
// a mill and a look at a hand have no field, so they are not matched.

const playerSentenceNumber = `(a|an|one|two|three|four|five|six|seven|eight|\d+)`

var (
	targetDiscardsRe   = regexp.MustCompile(`^target (?:player|opponent) discards ` + playerSentenceNumber + ` cards?(?: at random| and loses \d+ life| and you gain \d+ life)?$`)
	targetDrawsRe      = regexp.MustCompile(`^target (?:player|opponent) draws ` + playerSentenceNumber + ` cards?(?: and loses \d+ life)?$`)
	targetLosesRe      = regexp.MustCompile(`^target (?:player|opponent) (?:(?:draws|discards) \w+ cards? and )?loses (\d+) life(?: and you gain \d+ life)?$`)
	targetGainsRe      = regexp.MustCompile(`^target (?:player|opponent) gains (\d+) life$`)
	targetSacrificesRe = regexp.MustCompile(`^target (?:player|opponent) sacrifices an? ((?:nontoken )?[a-z]+(?: or [a-z]+)?) of their choice$`)
	targetTurnRe       = regexp.MustCompile(`^target player takes an extra turn after this one$`)
	targetDamageRe     = regexp.MustCompile(`^.+ deals (\d+|x) damage to (?:any target|target player|target opponent|target (?:player|opponent) or planeswalker)$`)
)

func sentenceNumber(s string) int {
	for i, w := range []string{"one", "two", "three", "four", "five", "six", "seven", "eight"} {
		if s == w {
			return i + 1
		}
	}
	if s == "a" || s == "an" {
		return 1
	}
	n, _ := strconv.Atoi(s)
	return n
}

var reminderRe = regexp.MustCompile(`\([^)]*\)`)

// missingPlayerPurpose is what `text` says a target player is given that
// no entry of `p` declares, one line each.
func missingPlayerPurpose(text string, p game.Purpose) []string {
	var out []string
	want := func(sentence string, ok func(game.TargetPurpose) bool) {
		for _, e := range p.Targets.List() {
			if ok(e) {
				return
			}
		}
		out = append(out, fmt.Sprintf("%q", sentence))
	}
	text = strings.ToLower(reminderRe.ReplaceAllString(text, ""))
	for _, s := range strings.FieldsFunc(text, func(r rune) bool { return r == '.' || r == '\n' }) {
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "if ") || strings.HasPrefix(s, "when ") || strings.HasPrefix(s, "whenever ") {
			continue // conditional, or another ability's
		}
		if m := targetDiscardsRe.FindStringSubmatch(s); m != nil {
			want(s, func(e game.TargetPurpose) bool { return e.Discards == sentenceNumber(m[1]) })
		}
		if m := targetDrawsRe.FindStringSubmatch(s); m != nil {
			// Archmage's Charm declares the draw as its caster's.
			if p.Draws != sentenceNumber(m[1]) {
				want(s, func(e game.TargetPurpose) bool { return e.Draws == sentenceNumber(m[1]) })
			}
		}
		if m := targetLosesRe.FindStringSubmatch(s); m != nil {
			want(s, func(e game.TargetPurpose) bool { return e.LifeLoss == sentenceNumber(m[1]) })
		}
		if m := targetGainsRe.FindStringSubmatch(s); m != nil {
			want(s, func(e game.TargetPurpose) bool { return e.LifeGain == sentenceNumber(m[1]) })
		}
		if m := targetSacrificesRe.FindStringSubmatch(s); m != nil {
			want(s, func(e game.TargetPurpose) bool { return e.Sacrifices == m[1] })
		}
		if targetTurnRe.MatchString(s) && p.ExtraTurns != 1 { // Karn's Temporal Sundering: the caster's
			want(s, func(e game.TargetPurpose) bool { return e.ExtraTurns == 1 })
		}
		if m := targetDamageRe.FindStringSubmatch(s); m != nil {
			want(s, func(e game.TargetPurpose) bool {
				if m[1] == "x" {
					return e.DamageIsX
				}
				return e.Damage == sentenceNumber(m[1])
			})
		}
	}
	return out
}

func TestSpellsDeclareWhatTheyDoToATargetPlayer(t *testing.T) {
	fx := loadOracleFixture(t)
	seen := 0
	check := func(name, where, text string, ts *game.TargetSpec, p game.Purpose) {
		if ts == nil {
			return
		}
		player := false
		for _, c := range ts.Clauses() {
			player = player || c.Players
		}
		if !player {
			return
		}
		seen++
		for _, m := range missingPlayerPurpose(text, p) {
			t.Errorf("%s (%s): %s is not declared on its target clause (Purpose.Targets, #8571)", name, where, m)
		}
	}
	for _, s := range effects.All() {
		if s.Modes != nil {
			for i, o := range s.Modes.Options {
				check(s.Name, fmt.Sprintf("mode %d", i), o.Label, o.Targets, o.Purpose)
			}
			continue
		}
		text, ok := faceText(fx, s.OracleID)
		if !ok {
			continue
		}
		check(s.Name, "card", text, s.Targets, s.Purpose)
	}
	if seen < 900 {
		t.Errorf("only %d spells that target a player were read; the walk is broken", seen)
	}
}
