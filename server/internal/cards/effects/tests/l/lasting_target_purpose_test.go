package testsl

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lasting_target_purpose_test.go — #8250: a clause that puts counters on
// its pick to stay declares what they give, so the bot can price them.

func TestLastingPumpGuard(t *testing.T) {
	lasting := func(dir game.TargetEffect, pm game.Pump) game.Purpose {
		return effects.ForTargets(game.TargetPurpose{Lasting: dir, Pump: &pm})
	}
	for _, c := range []struct {
		name string
		p    game.Purpose
		want string // "" = accepted
	}{
		{"counters", effects.ForTargets(effects.LastingBenefit(0, 1, 1, "reach", "deathtouch")), ""},
		{"a direction alone", effects.ForTargets(effects.LastingBenefit(0, 0, 0)), ""},
		// #8557: a lasting harm's Pump is its -1/-1 counters.
		{"-1/-1 counters", effects.ForTargets(effects.LastingShrink(0, 2)), ""},
		{"a harm that grows", lasting(game.TargetHarm, game.Pump{Power: 1, Toughness: 1}), "a lasting harm's Pump"},
		{"a harm of power only", lasting(game.TargetHarm, game.Pump{Power: -1}), "a lasting harm's Pump"},
		{"a harm that can't block", lasting(game.TargetHarm, game.Pump{Power: -1, Toughness: -1, CantBlock: true}), "a lasting harm's Pump"},
		{"a benefit that shrinks", lasting(game.TargetBenefit, game.Pump{Power: -1, Toughness: -1}), "a lasting Pump"},
		{"can't be blocked", lasting(game.TargetBenefit, game.Pump{CantBeBlocked: true}), "a lasting Pump"},
		{"a pump that gives nothing", lasting(game.TargetBenefit, game.Pump{}), "gives nothing"},
		{"a capitalised keyword", effects.ForTargets(effects.LastingBenefit(0, 0, 0, "Reach")), "not lowercase"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var msg string
			func() {
				defer func() {
					if r := recover(); r != nil {
						msg, _ = r.(string)
					}
				}()
				effects.CheckSpecPurposes(effects.Spec{Name: "Test Card", Targets: effects.TargetCreature("target creature"), Purpose: c.p})
			}()
			if (c.want == "") != (msg == "") || !strings.Contains(msg, c.want) {
				t.Errorf("got %q, want a refusal containing %q", msg, c.want)
			}
		})
	}
}

var (
	putsCounters = regexp.MustCompile(`(?i)\bput ([^.]*?) on [^.]*\btarget\b`)
	oneCounter   = regexp.MustCompile(`(?i)\b(an?|one|two|three|four|five) (\+1/\+1|[a-z]+(?: strike)?) counters?\b`)
	counterWords = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5}
)

// TestLastingPumpsMatchTheirWords holds every spell whose target entry
// declares a lasting pump to its oracle fixture: as much power and
// toughness as it puts +1/+1 counters, and exactly the keywords of its
// keyword counters.
func TestLastingPumpsMatchTheirWords(t *testing.T) {
	found := 0
	for _, spec := range effects.All() {
		for _, e := range spec.Purpose.Targets.List() {
			if e.Lasting != game.TargetBenefit || e.UntilEndOfTurn != "" || e.Pump == nil {
				continue
			}
			found++
			m := putsCounters.FindStringSubmatch(effectstest.SpellText(t, spec.OracleID))
			if m == nil {
				t.Errorf("%s declares a lasting pump, and its text puts no counters on a target", spec.Name)
				continue
			}
			n, keywords := 0, []string(nil)
			for _, c := range oneCounter.FindAllStringSubmatch(m[1], -1) {
				if c[2] == "+1/+1" {
					n += counterWords[strings.ToLower(c[1])]
				} else {
					keywords = append(keywords, strings.ToLower(c[2]))
				}
			}
			if e.Pump.Power != n || e.Pump.Toughness != n || !slices.Equal(e.Pump.Keywords, keywords) {
				t.Errorf("%s declares %+v, want +%d/+%d and %v from %q", spec.Name, *e.Pump, n, n, keywords, m[0])
			}
		}
	}
	if found == 0 {
		t.Error("no card declares a lasting pump; Gift of the Viper should")
	}
}

// TestGiftOfTheViperDeclaresItsCounters: the card that started it.
func TestGiftOfTheViperDeclaresItsCounters(t *testing.T) {
	s, ok := effects.Lookup("7b1a59db-0ffc-490b-a881-c8192f3747db")
	if !ok {
		t.Fatal("Gift of the Viper is not registered")
	}
	got := s.Purpose.Targets.List()
	if len(got) != 1 || got[0].Slot != 0 || got[0].Lasting != game.TargetBenefit || got[0].UntilEndOfTurn != "" || got[0].Pump == nil ||
		got[0].Pump.Power != 1 || got[0].Pump.Toughness != 1 || !slices.Equal(got[0].Pump.Keywords, []string{"reach", "deathtouch"}) {
		t.Errorf("Gift of the Viper's target entry = %+v, want lasting +1/+1, reach and deathtouch", got)
	}
	if !s.Targets.Beneficial {
		t.Error("Gift of the Viper's target clause is not Beneficial")
	}
}
