package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_gang_declared_test.go — #8501 (Config.AttackGangPastDeclared):
// cut down from bot187's seed 1874, round 7, seat 0. A Thopter (flying)
// and Stridehangar Automaton (1/4) are declared at a seat whose untapped
// creatures are Grumgully (3/3) and Incubation Druid (1/3), neither able
// to block the flier. Sai, Master Thopterist (1/4, the commander) was
// priced "outnumbers their blockers", and the two took it together.

func TestCommanderStaysHomeFromAGangPastFliers(t *testing.T) {
	bf := []protocol.CardView{
		creature(cardID(1), 0, "Thopter", 2, 2, keywords("flying"), attacking(1), tapped()),
		creature(cardID(2), 0, "Stridehangar Automaton", 1, 4, attacking(1), tapped()),
		creature(cardID(3), 0, "Sai, Master Thopterist", 1, 4, commander()),
		creature(cardID(11), 1, "Grumgully, the Generous", 3, 3, commander()),
		creature(cardID(12), 1, "Incubation Druid", 1, 3),
		creature(cardID(21), 2, "Teysa Karlov", 2, 4, commander()),
		creature(cardID(31), 3, "Veyran, Voice of Duality", 2, 2, commander(), tapped()),
		creature(cardID(32), 3, "Third Path Iconoclast", 2, 1),
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(32)),
		newSeat(1, withLife(36)),
		newSeat(2, withLife(28)),
		newSeat(3, withLife(36)),
	}, withBattlefield(bf...), withTurn(7, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0), attackMove(t, 0, cardID(3), 1)}
	old := withConfig(func(c *heuristic.Config) { c.AttackGangPastDeclared = false })
	if i, why := decideOn(t, old, v, moves...); i != 1 {
		t.Fatalf("back-out chose %q (%s); want it to reproduce Sai at the seat", moves[i].Label, why)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("chose %q (%s); want Sai home: the two blockers kill it", moves[i].Label, why)
	}
}
