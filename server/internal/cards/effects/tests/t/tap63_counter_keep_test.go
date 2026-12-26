package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tap63_counter_keep_test.go — #8484's second half (tap63). tap61 ranked
// a row that removes a counter after an equal row that costs only a tap,
// in the coloured and the generic order. #6690's Keep steps then moved
// the payment back: they count a mana creature as a Keep source and a
// land's counter row as free, so Birds of Paradise beside Vivid Grove
// paid a {W} with the Grove's charge counter, and a held-card swap took
// Vivid Grove's counter where Reflecting Pool pays. A counter no later
// turn gets back is spent only where nothing that costs just a tap pays.
// Ordering only (#1212).

var (
	tap63Birds  = tap61Source{"Birds of Paradise", "Creature — Bird", tap61BirdsOracle, nil}
	tap63Forest = tap61Source{"Forest", "Basic Land — Forest", "", nil}
)

func TestTap63AutoTapSparesChargeCountersBesideKeepSources(t *testing.T) {
	cases := []struct {
		name  string
		board []tap61Source
		cost  string
		want  []string
	}{
		{"Birds of Paradise before Vivid Grove's counter", []tap61Source{tap63Birds, tap61Grove}, "{W}", []string{"Birds of Paradise"}},
		{"Birds of Paradise before Vivid Grove's counter, Grove first", []tap61Source{tap61Grove, tap63Birds}, "{U}", []string{"Birds of Paradise"}},
		{"Birds of Paradise before Tendo Ice Bridge's counter", []tap61Source{tap61Tendo, tap63Birds}, "{B}", []string{"Birds of Paradise"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tap63CastOn(t, tc.board, tc.cost, tc.want)
		})
	}
}

// The guards: a plain land still pays before Birds (#6690's Keep), and
// where no tap-only row pays a colour the counter row still pays it.
func TestTap63CounterRowStillPaysWhereNothingElseDoes(t *testing.T) {
	tap63CastOn(t, []tap61Source{tap63Birds, tap63Forest}, "{G}", []string{"Forest"})
	tap63CastOn(t, []tap61Source{tap61Grove, tap63Forest}, "{G}{W}", []string{"Forest", "Vivid Grove"})
}

func tap63CastOn(t *testing.T, board []tap61Source, cost string, want []string) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, tap61None)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.OpponentOf(g)
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID})
	ids := make([]uuid.UUID, len(board))
	for i, s := range board {
		ids[i] = uuid.New()
		c := game.Card{InstanceID: ids[i], Name: s.name, TypeLine: s.typeLine, OracleID: s.oracle, Owner: me.ID, Controller: me.ID}
		if s.typeLine == "Creature — Bird" {
			c.Power, c.Toughness = 0, 1
		}
		if s.counters != nil {
			c.Counters = map[string]int{}
			for k, v := range s.counters {
				c.Counters[k] = v
			}
		}
		g.Battlefield.PushTop(c)
	}
	g.BumpLayerVersionForTest()
	spell := effectstest.PushHandCardWithManaCost(me, "Probe Instant", "Instant", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of %s: %v", cost, err)
	}
	tapped := map[string]bool{}
	for _, c := range g.Battlefield.Cards {
		for i, id := range ids {
			if c.InstanceID == id && c.Tapped {
				tapped[board[i].name] = true
			}
		}
	}
	ok := len(tapped) == len(want)
	for _, w := range want {
		ok = ok && tapped[w]
	}
	if !ok {
		t.Errorf("%s: tapped %v, want %v", cost, tapped, want)
	}
}
