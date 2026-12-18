package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_home_race_test.go pins #6652 (Config.KeepHomeRaceShare): an
// aggressor's attacker pays a share of the crack-back's life cost.

// aggroBoard is a weenie board: me on `life` with four 2/2s, and seats
// 1 and 2 with `theirs` tapped 3/3s each that untap for their turns.
// Together the opponents have more attackers than the bot has blockers,
// but neither has as many creatures or as much power as the bot.
func aggroBoard(t *testing.T, life, theirs int) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Soldier", 2, 2),
		creature(cardID(2), 0, "Soldier", 2, 2),
		creature(cardID(3), 0, "Soldier", 2, 2),
		creature(cardID(4), 0, "Soldier", 2, 2),
	}
	for i := range theirs {
		cards = append(cards, creature(cardID(900+i), 1, "Ogre", 3, 3, tapped()),
			creature(cardID(950+i), 2, "Ogre", 3, 3, tapped()))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(13, 0, "declare_attackers"))
	return v, []legal.Move{passMove(0), attackMove(t, 0, cardID(1), 1)}
}

func TestAggressorAttacksPastTheCrackBack(t *testing.T) {
	life := 0
	for l := 4; l <= 40; l++ {
		v, moves := aggroBoard(t, l, 2)
		in := input(0, v, moves...)
		full := decideWith(t, in, func(c *heuristic.Config) { c.KeepHomeRaceShare = 0 })
		half := decideWith(t, in, nil)
		if strings.Contains(chose(t, in, half), "Attack") && !strings.Contains(chose(t, in, full), "Attack") {
			life = l
			break
		}
	}
	if life == 0 {
		t.Fatal("no life total where the aggressor's share sends the Soldier and the full price keeps it home")
	}
	t.Logf("first life total where only the share attacks: %d", life)
	// Against an opponent with as many creatures as it has, the bot is
	// not the aggressor: the full price holds.
	v, moves := aggroBoard(t, life, 4)
	in := input(0, v, moves...)
	full := decideWith(t, in, func(c *heuristic.Config) { c.KeepHomeRaceShare = 0 })
	half := decideWith(t, in, nil)
	if chose(t, in, full) != chose(t, in, half) {
		t.Fatalf("against four Ogres a seat the share changed the pick: %q (%s) vs %q (%s)", chose(t, in, half), half.Reason, chose(t, in, full), full.Reason)
	}
}
