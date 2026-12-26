package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_pump_sweep_test.go is #8281: an opponent's sweep matched
// `pump` whatever it did, so Steel Overseer's +1/+1 counters stopped you
// under a Day of Judgment. Power and toughness save a creature only from
// damage or a toughness cut (CR 704.5f, 704.5g), so a sweep that only
// destroys, exiles, bounces or sacrifices leaves `pump` out, and a
// self-counters row (adapt, #7227) no longer matches through it either.

const (
	oracleSteelOverseerPS    = "986ae327-f433-4c58-93dc-afc544b9bfcb"
	oracleEvolutionWitnessPS = "0e07f1af-5ff6-4da5-8683-aea4cc390975"
	oracleDayOfJudgmentPS    = "d057289d-5e28-43d5-8ff3-4a1bc723477d"
	oraclePyroclasmPS        = "e4bcd4ea-e7cd-4471-8f3b-18bb51d3d70c"
)

func TestAnswersNowPumpReadsWhatASweepDoes(t *testing.T) {
	cases := []struct {
		name, sweep, oracle, cost string
		want                      string
	}{
		{"a destroy sweep", "Day of Judgment", oracleDayOfJudgmentPS, "{2}{W}{W}", "false"},
		{"a damage sweep", "Pyroclasm", oraclePyroclasmPS, "{1}{R}", "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp, _, _, _, _ := surviveBoard(t)
			overseer := battlefieldCard(g, me, game.Card{Name: "Steel Overseer", TypeLine: "Artifact Creature — Construct", ManaCost: "{2}", OracleID: oracleSteelOverseerPS, Power: 1, Toughness: 1})
			witness := battlefieldCard(g, me, game.Card{Name: "Evolution Witness", TypeLine: "Creature — Human Druid", ManaCost: "{2}{G}", OracleID: oracleEvolutionWitnessPS, Power: 2, Toughness: 2})
			lands(g, me, "Forest", "Forest", 2)
			pushSpellAW(g, opp, game.Card{Name: tc.sweep, TypeLine: "Sorcery", ManaCost: tc.cost, OracleID: tc.oracle})
			if got := onlyVerdict(t, g, me, overseer, legal.KindActivate); got != tc.want {
				t.Errorf("Steel Overseer under %s: answers_now %s, want %s", tc.sweep, got, tc.want)
			}
			if got := onlyVerdict(t, g, me, witness, legal.KindActivate); got != tc.want {
				t.Errorf("Evolution Witness's adapt under %s: answers_now %s, want %s", tc.sweep, got, tc.want)
			}
		})
	}
}
