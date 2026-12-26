package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// team_opponent_draw_test.go: "whenever an opponent draws a card" reads
// CR 102.3's opponent, so at a Two-Headed Giant table a teammate's draw
// doesn't trigger it (ADR 0248 §6). Before, the rows read "another
// player", and a teammate's draw step drained the controller's own team.

func TestOpponentDrawRowsIgnoreATeammatesDraw(t *testing.T) {
	for _, c := range []struct {
		name, typeLine, oracle string
		loss                   int
	}{
		{"Sheoldred, the Apocalypse", "Legendary Creature — Phyrexian Praetor", effectstest.B03SheoldredOracle, 2},
		{"Scrawling Crawler", "Artifact Creature — Phyrexian Construct", scrawlingCrawlerOracle, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newTwoHeadedGiantCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			var mate, opp *game.Player
			for _, p := range g.Seats {
				switch {
				case g.AreTeammates(me.ID, p.ID):
					mate = p
				case opp == nil && g.IsOpponent(me.ID, p.ID):
					opp = p
				}
			}
			effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, c.oracle, false)
			ours, theirs := me.Life, opp.Life

			g.WithWriteLock(func() { _ = g.DrawNForEffect(mate.ID, 1) })
			effectstest.PassPriorityAroundTable(t, g)
			if me.Life != ours || mate.Life != ours {
				t.Errorf("the teammate's draw moved our team's life %d → %d", ours, me.Life)
			}

			g.WithWriteLock(func() { _ = g.DrawNForEffect(opp.ID, 1) })
			effectstest.PassPriorityAroundTable(t, g)
			if opp.Life != theirs-c.loss {
				t.Errorf("an opponent's draw: their team %d → %d, want -%d", theirs, opp.Life, c.loss)
			}
		})
	}
}
