package testss82v

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sieges_option_rows_test.go — #7952, ADR 0245: an "as this enters, choose
// <A> or <B>" prompt carries the abilities each word turns on, read off
// the gates the cards already have.

// namedPrompt casts the card and returns the table waiting on its prompt,
// the prompt as each seat sees it, and the permanent.
func namedPrompt(t *testing.T, name, typeLine, oracle string) (*game.Game, []protocol.PendingChoiceView, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	id := effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var out []protocol.PendingChoiceView
	for _, s := range g.Seats {
		v := protocol.FilterViewFor(protocol.ViewOfGame(g), s.ID.String())
		for _, c := range v.PendingChoices {
			if c.Kind == string(game.PendingChoiceOptionPick) {
				out = append(out, c)
			}
		}
	}
	if len(out) == 0 {
		t.Fatalf("%s: no seat sees its prompt", name)
	}
	return g, out, id
}

// rowLabels is each option's row labels, "kind: label".
func rowLabels(o protocol.PickOptionView) []string {
	var out []string
	for _, r := range o.AbilityRows {
		out = append(out, r.Kind+": "+r.Label)
	}
	return out
}

// Each option's rows are the ones the permanent gains once that word is
// chosen, for a trigger on either side (Palace Siege), a trigger beside a
// static (Frostcliff) and a creature (Phenomenon Investigators). Every
// seat that sees the prompt sees the same rows.
func TestANamedOptionCarriesTheAbilitiesItTurnsOn(t *testing.T) {
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"Palace Siege", "Enchantment", palaceSiegeOracle},
		{"Frostcliff Siege", "Enchantment", frostcliffSiegeOracle},
		{"Barrensteppe Siege", "Enchantment", barrensteppeSiegeOracle},
		{"Phenomenon Investigators", "Creature — Human Detective", "cc9088c4-6f6b-4a1a-90f1-794eb1e938c6"},
	} {
		_, seen, _ := namedPrompt(t, c.name, c.typeLine, c.oracle)
		for _, other := range seen[1:] {
			if !reflect.DeepEqual(seen[0].PickOptions, other.PickOptions) {
				t.Errorf("%s: two seats see different options: %+v / %+v", c.name, seen[0].PickOptions, other.PickOptions)
			}
		}
		for i, opt := range seen[0].PickOptions {
			g, _, id := namedPrompt(t, c.name, c.typeLine, c.oracle)
			before := battlefieldRowLabels(g, id)
			effectstest.AnswerAnchorWord(t, g, g.Seats[g.Turn.ActiveSeat].ID, opt.Label)
			var want []string
			for _, l := range battlefieldRowLabels(g, id) {
				if !strings.Contains(strings.Join(before, "\n"), l) {
					want = append(want, l)
				}
			}
			if got := rowLabels(seen[0].PickOptions[i]); len(want) == 0 || !reflect.DeepEqual(got, want) {
				t.Errorf("%s, %s: option rows %q, the permanent gains %q", c.name, opt.Label, got, want)
			}
		}
	}
}

func battlefieldRowLabels(g *game.Game, id uuid.UUID) []string {
	var out []string
	for _, c := range protocol.ViewOfGame(g).Battlefield.Cards {
		if c.InstanceID == id.String() {
			for _, r := range c.AbilityRows {
				out = append(out, r.Kind+": "+r.Label)
			}
		}
	}
	return out
}

// An option pick that is not an as-enters word carries no rows, and
// neither does one whose permanent has left the battlefield.
func TestOnlyAnAsEntersWordCarriesRows(t *testing.T) {
	g, _, id := namedPrompt(t, "Palace Siege", "Enchantment", palaceSiegeOracle)
	c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
	if g.AsEntersOptionRows(c) == nil {
		t.Fatal("control: the Siege's prompt has no rows")
	}
	g.WithWriteLock(func() {
		other := *c
		other.PickThen = ""
		if rows := g.AsEntersOptionRows(&other); rows != nil {
			t.Errorf("another option pick carries rows: %+v", rows)
		}
		other = *c
		other.Source = uuid.New()
		if rows := g.AsEntersOptionRows(&other); rows != nil {
			t.Errorf("a prompt whose permanent (not %s) is gone carries rows: %+v", id, rows)
		}
	})
}

// The purposes the bot prices the two cards by (#7952).
func TestNamedOptionPurposesReachThePrompt(t *testing.T) {
	_, seen, _ := namedPrompt(t, "Palace Siege", "Enchantment", palaceSiegeOracle)
	khans, dragons := seen[0].PickOptions[0].AbilityRows[0].Purpose, seen[0].PickOptions[1].AbilityRows[0].Purpose
	if khans == nil || khans.Fires != "your_upkeep" || khans.Targets == nil || len(*khans.Targets) != 1 || !(*khans.Targets)[0].ToHand {
		t.Errorf("Khans declares %+v", khans)
	}
	if dragons == nil || dragons.Fires != "your_upkeep" || dragons.LoseLifeEachOpponent != 2 || dragons.LifeGain != 2 {
		t.Errorf("Dragons declares %+v", dragons)
	}
	_, seen, _ = namedPrompt(t, "Phenomenon Investigators", "Creature — Human Detective", "cc9088c4-6f6b-4a1a-90f1-794eb1e938c6")
	believe, doubt := seen[0].PickOptions[0].AbilityRows[0].Purpose, seen[0].PickOptions[1].AbilityRows[0].Purpose
	if believe == nil || believe.Fires != "your_nontoken_creature_dies" || believe.CreatureTokens != 1 || believe.DeathPayoff {
		t.Errorf("Believe declares %+v", believe)
	}
	if doubt == nil || doubt.Fires != "your_end_step" || doubt.OwnReturnDraws != 1 || doubt.Draws != 0 {
		t.Errorf("Doubt declares %+v", doubt)
	}
	if doubt != nil && doubt.Priced() {
		t.Errorf("Priced counts the conditional draw: %+v", doubt)
	}
}
