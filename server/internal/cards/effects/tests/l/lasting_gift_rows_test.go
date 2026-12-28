package testsl

import (
	"regexp"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// givesCounters is an effect that starts by putting +1/+1 or keyword
// counters on any creature, whoever controls it.
var givesCounters = regexp.MustCompile(`: (?:Put|Move) [^.]*?(?:\+1/\+1|flying|lifelink|trample|reach|deathtouch|vigilance|shield) counters? [^.]*?\btarget (?:[a-z]+ )?creature\b(?: with [^.]*)?(?:[.,]| or Vehicle)`)

// TestCounterRowsOffTheBattlefieldAreBeneficial is #9522: an activated
// ability that works from the graveyard or the hand (renew, scavenge,
// reinforce) and gives counters to any creature declares its clause
// Beneficial. The bot reads an undeclared pick of an opponent's creature
// as removal, and its own reading of the words covers only a permanent's
// abilities, so it grew the opponent's creature.
func TestCounterRowsOffTheBattlefieldAreBeneficial(t *testing.T) {
	scoped := 0
	for spec := range effects.Each() {
		for _, a := range spec.Activated {
			if len(a.Zones) == 0 || slices.Contains(a.Zones, game.ZoneBattlefield) || a.Targets == nil || !givesCounters.MatchString(a.Label) {
				continue
			}
			scoped++
			if !a.Targets.Beneficial {
				t.Errorf("%s: %q does not declare its target clause effects.Beneficial", spec.Name, a.Label)
			}
		}
	}
	if scoped < 30 {
		t.Errorf("only %d rows matched; has the labels' wording changed?", scoped)
	}
}

// spellGivesCounters is a sentence of a spell that puts +1/+1, shield or
// keyword counters on any creature it targets, whoever controls it.
var spellGivesCounters = regexp.MustCompile(`(?i)\b(?:put|distribute) [^.]*(?:\+1/\+1|shield|flying|lifelink) counters? (?:on|among|and) [^.]*\btarget creatures?\b(?: or Vehicle)?(?:[.,]| and\b)`)

// helpsEitherSide are the spells whose counter comes with something worth
// doing to an opponent's creature, so their clause says nothing.
var helpsEitherSide = map[string]string{
	"Slip Out the Back":    "phases the creature out",
	"Spectacular Showdown": "goads it",
	"Bioshift":             "takes the counters from another creature of its controller",
}

// TestCounterSpellsAreBeneficial is #9675: the same on an instant or a
// sorcery. The bot cast Travel Preparations at two opposing creatures,
// priced as removing both.
func TestCounterSpellsAreBeneficial(t *testing.T) {
	scoped := 0
	for spec := range effects.Each() {
		var specs []*game.TargetSpec
		if spec.Targets != nil {
			specs = append(specs, spec.Targets)
		}
		if spec.Modes != nil {
			for _, o := range spec.Modes.Options {
				if o.Targets != nil {
					specs = append(specs, o.Targets)
				}
			}
		}
		if len(specs) == 0 || helpsEitherSide[spec.Name] != "" {
			continue
		}
		// A reminder text's "Sacrifice this token: Put a +1/+1 counter on
		// target creature" and reinforce are abilities, not the spell's.
		text := abilityText.ReplaceAllString(effectstest.SpellText(t, spec.OracleID), "")
		if !spellGivesCounters.MatchString(text) {
			continue
		}
		scoped++
		if !slices.ContainsFunc(specs, func(s *game.TargetSpec) bool {
			return slices.ContainsFunc(s.Clauses(), func(c game.TargetClause) bool { return c.Beneficial })
		}) {
			t.Errorf("%s puts counters on any creature, and no target clause of it is effects.Beneficial", spec.Name)
		}
	}
	if scoped < 60 {
		t.Errorf("only %d spells matched; has the fixtures' wording changed?", scoped)
	}
}

// abilityText is an activated or triggered ability's effect in a card's text.
var abilityText = regexp.MustCompile(`(?m)(?:: |\bWhen(?:ever)? [^.\n]*, )[^\n]*`)
