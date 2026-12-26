package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kardur_goad_test.go pins #8291: Kardur, Doomscourge's enter trigger
// ("until your next turn, creatures your opponents control attack each
// combat if able and attack a player other than you if able") is
// CR 701.15b's two goad requirements on every opposing creature, so the
// card declares Purpose.GoadsOpponents and #7154's massGoadValue prices
// its cast by the attacks it turns away, not as a bare 4/3.

func kardur() protocol.CardView {
	c := creature(cardID(1), 0, "Kardur, Doomscourge", 4, 3)
	c.ManaCost = "{2}{B}{R}"
	c.TypeLine = "Legendary Creature — Demon Berserker"
	c.Purpose = &protocol.PurposeView{GoadsOpponents: true}
	return c
}

// kardurView is the bot's precombat main on two Mountains and two
// Swamps, holding Kardur and a vanilla 5/4 for four, against the given
// opposing creatures. seats is how many players are left.
func kardurView(seats, life int, theirs ...protocol.CardView) protocol.GameView {
	brute := creature(cardID(2), 0, "Ogre Taskmaster", 5, 4)
	brute.ManaCost = "{3}{R}"
	ps := []protocol.PlayerView{newSeat(0, withHand(kardur(), brute), withLife(life))}
	for i := 1; i < seats; i++ {
		ps = append(ps, newSeat(i))
	}
	lands := append(mountains(2, 40), swamps(2, 42)...)
	return newView(ps, withBattlefield(append(lands, theirs...)...), withTurn(9, 0, "precombat_main"))
}

func kardurMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(0),
		castMove(t, 0, cardID(2), "Cast Ogre Taskmaster"),
		castMove(t, 0, cardID(1), "Cast Kardur, Doomscourge"),
	}
}

// Three opponents with creatures that would swing at the bot: Kardur
// turns every one of them at another seat and leaves the non-vigilant
// ones tapped on the bot's turn, so it beats the bigger vanilla body.
// With PriceMassGoad off it is a 4/3 again and loses to the 5/4.
func TestKardurCastPricedAsAMassGoad(t *testing.T) {
	v := kardurView(4, 40,
		creature(cardID(60), 1, "Morska, Undersea Sleuth", 4, 5),
		creature(cardID(61), 2, "Overseer of the Damned", 5, 5, keywords("flying")),
		creature(cardID(62), 3, "Kaust, Eyes of the Glade", 2, 2),
		creature(cardID(63), 3, "Ogre", 3, 3))
	moves := kardurMoves(t)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "mass goad") {
		t.Errorf("chose %q (%s), want Kardur, Doomscourge", moves[i].Label, why)
	}
	if i, why := decideOn(t, noMassGoad(), v, moves...); i != 1 {
		t.Errorf("PriceMassGoad off chose %q (%s), want the 5/4 over a 4/3", moves[i].Label, why)
	}
}

// Nothing to turn away: Kardur is a 4/3 and the 5/4 wins.
func TestKardurIntoAnEmptyBoardIsABody(t *testing.T) {
	v := kardurView(4, 40)
	moves := kardurMoves(t)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %q (%s) with no opposing creature, want the 5/4", moves[i].Label, why)
	}
}

// One opponent left at 8 life for the bot: Kardur makes 9 power attack
// the bot, so the cast is declined as Disrupt Decorum's is.
func TestKardurDeclinedWhenTheyWouldAllComeAtTheBot(t *testing.T) {
	v := kardurView(2, 8,
		creature(cardID(60), 1, "Ogre", 4, 4), creature(cardID(61), 1, "Troll", 5, 5))
	moves := kardurMoves(t)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 2 {
		t.Errorf("cast Kardur (%s) with 9 power able to reach the bot at 8", why)
	}
}
