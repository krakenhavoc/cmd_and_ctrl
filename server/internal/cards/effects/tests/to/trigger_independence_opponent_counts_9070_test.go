package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_opponent_counts_9070_test.go — #9070, group 2: "for
// each opponent you have" reads how many opponents there are, which only a
// player leaving the game changes.

func TestTheOpponentCountRowsDeclareAFootprint(t *testing.T) {
	for _, n := range []string{"Arterial Alchemy", "Killer Service", "Chittering Witch"} {
		t9070Kinds(t, n, game.FootprintCondOpponents, game.FootprintCreateToken)
	}
}

// Summon: Yojimbo's chapter IV is left asking: the finished Saga is
// sacrificed once the chapter leaves the stack (CR 714.4), partway through
// the batch, and no footprint says so.
func TestYojimbosLastChapterDeclaresNothing(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Summon: Yojimbo"))
	if len(rows) == 0 {
		t.Fatal("no rows")
	}
	for _, r := range rows {
		for _, s := range r.Footprint {
			if s.Kind == game.FootprintCondition && s.Cond == game.FootprintCondOpponents {
				t.Errorf("a chapter declares %+v", r.Footprint)
			}
		}
	}
}

func TestACountOfOpponentsDoesNotAsk(t *testing.T) {
	var rows []string
	for _, n := range []string{"Arterial Alchemy", "Killer Service", "Chittering Witch"} {
		rows = append(rows, t9070OnCast(t, n, t9070Kinds(t, n, game.FootprintCondOpponents, game.FootprintCreateToken)))
	}
	for i, r := range rows {
		b := k8089Board{probes: []string{r, k8089Drain}}
		k8089Same(t, func(mode string) (bool, string) { return k8089Play(t, b, mode) })

		// At 1 life that opponent leaves the game first or is counted first.
		b.setup = func(_ *testing.T, _ *game.Game, _, opp *game.Player, _ uuid.UUID) { opp.Life = 1 }
		if asked, _ := k8089Play(t, b, ""); !asked {
			t.Errorf("row %d beside a drain an opponent dies to did not ask", i)
		}
		_, x := k8089Play(t, b, "offered")
		_, y := k8089Play(t, b, "reversed")
		if x == y {
			t.Errorf("row %d: both orders give one game, so this case shows no choice:\n%s", i, x)
		}
	}
	// Food and Blood for each opponent, and a counter, all at once.
	k8089Same(t, func(mode string) (bool, string) {
		return k8089Play(t, k8089Board{probes: []string{rows[0], rows[1], k8089Counter}}, mode)
	})
}
