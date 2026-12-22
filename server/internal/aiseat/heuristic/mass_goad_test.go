package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mass_goad_test.go pins #7154's Config.PriceMassGoad (mass_goad.go):
// Disrupt Decorum is priced by the attacks it turns away.

func noMassGoad() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceMassGoad = false
	return heuristic.NewWithConfig(cfg)
}

const decorumLabel = "Cast Disrupt Decorum"

func decorum() protocol.CardView {
	c := spell(cardID(1), 0, "Disrupt Decorum", "{2}{R}{R}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{GoadsOpponents: true}
	return c
}

// decorumView is the bot's precombat main on four Mountains, holding
// Disrupt Decorum and a vanilla 3/3 for four, against the given
// opposing creatures. seats is how many players are left.
func decorumView(seats, life int, theirs ...protocol.CardView) protocol.GameView {
	ogre := creature(cardID(2), 0, "Ogre Brute", 3, 3)
	ogre.ManaCost = "{3}{R}"
	ps := []protocol.PlayerView{newSeat(0, withHand(decorum(), ogre), withLife(life))}
	for i := 1; i < seats; i++ {
		ps = append(ps, newSeat(i))
	}
	v := newView(ps, withBattlefield(append(mountains(4, 40), theirs...)...), withTurn(9, 0, "precombat_main"))
	return v
}

func decorumMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(0),
		castMove(t, 0, cardID(2), "Cast Ogre Brute"),
		castMove(t, 0, cardID(1), decorumLabel),
	}
}

// The mkc-blame-game windows in small (seeds 50202 T4–6, 51801 T6–11):
// three opponents, each with a creature or two that would attack the
// bot. The goad turns every one of them at another seat and leaves the
// non-vigilant ones tapped for the bot's turn, so Decorum beats the
// vanilla creature; with the switch off it keeps the flat price and
// loses, as it did in all 62 windows.
func TestMassGoadCastOverACreature(t *testing.T) {
	v := decorumView(4, 40,
		creature(cardID(60), 1, "Morska, Undersea Sleuth", 4, 5),
		creature(cardID(61), 2, "Overseer of the Damned", 5, 5, keywords("flying")),
		creature(cardID(62), 3, "Kaust, Eyes of the Glade", 2, 2),
		creature(cardID(63), 3, "Ogre", 3, 3))
	moves := decorumMoves(t)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "mass goad") {
		t.Errorf("chose %q (%s), want Disrupt Decorum", moves[i].Label, why)
	}
	if i, why := decideOn(t, noMassGoad(), v, moves...); i == 2 {
		t.Errorf("PriceMassGoad off cast Disrupt Decorum (%s), want the flat price as before", why)
	}
}

// Nothing to goad: no more than the flat price, so the creature wins.
func TestMassGoadIntoAnEmptyBoard(t *testing.T) {
	v := decorumView(4, 40)
	moves := decorumMoves(t)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 2 {
		t.Errorf("cast Disrupt Decorum (%s) into no opposing creature", why)
	}
}

// A creature with defender can't attack, and one the bot goaded already
// is turned away already: neither adds anything.
func TestMassGoadSkipsDefendersAndItsOwnGoads(t *testing.T) {
	wall := creature(cardID(60), 1, "Wall of Stone", 0, 8, keywords("defender"))
	goaded := creature(cardID(61), 2, "Troll", 6, 6)
	goaded.Goaders = []string{seatID(0).String()}
	goaded.GoadedBy = seatID(0).String()
	v := decorumView(4, 40, wall, goaded)
	moves := decorumMoves(t)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 2 {
		t.Errorf("cast Disrupt Decorum (%s) at a wall and a creature it goaded already", why)
	}
}

// One opponent left: the goaded creatures must attack the bot. Their 9
// power reaches the bot's 8 life, so the cast is below passing.
func TestMassGoadDeclinesWhenTheyWouldAllComeAtTheBot(t *testing.T) {
	v := decorumView(2, 8,
		creature(cardID(60), 1, "Ogre", 4, 4), creature(cardID(61), 1, "Troll", 5, 5))
	moves := decorumMoves(t)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 2 {
		t.Errorf("cast Disrupt Decorum (%s) with 9 power able to reach the bot at 8", why)
	}
}
