package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_lifelink_gain_after_save_test.go pins #10038: a lifelink
// blocker's gain is priced from the life its block's own saved damage
// leaves (lifelinkGainPrice), not as if the hit it stops still got
// through.

// lifelinkChumpBoard is the bot on life with the given creatures
// untapped and the given attackers coming at it from seat 1. Every
// blocker is offered against every attacker it can block.
func lifelinkChumpBoard(t *testing.T, life int, mine, theirs []protocol.CardView) aiseat.Input {
	t.Helper()
	var moves []legal.Move
	for _, b := range mine {
		for _, a := range theirs {
			m := blockMove(t, 0, b.InstanceID, a.InstanceID)
			m.Label = "Block " + a.Name + " with " + b.Name
			moves = append(moves, m)
		}
	}
	moves = append(moves, finishBlocksMove(0))
	cards := append(append([]protocol.CardView{}, mine...), theirs...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	return input(0, v, moves...)
}

// lifelinkCommander is Olivia, Opulent Outlaw as the bot's commander: a
// 3/3 flier with lifelink.
func lifelinkCommander(id int) protocol.CardView {
	c := creature(cardID(id), 0, "Olivia, Opulent Outlaw", 3, 3, commander(), keywords("flying", "lifelink"))
	c.TypeLine = "Legendary Creature — Vampire Assassin"
	c.ManaCost = "{2}{R}{W}{B}"
	return c
}

func spareToken(id int, name string, p, tough int) protocol.CardView {
	c := creature(cardID(id), 0, name, p, tough)
	c.IsToken = true
	c.TypeLine = "Token Creature — " + name
	c.ManaCost = ""
	return c
}

func attacker(id int, name string, p, tough int, opts ...cardOpt) protocol.CardView {
	return creature(cardID(id), 1, name, p, tough, append(opts, attacking(0), tapped())...)
}

// At 5 life against a lone 5/5 either chump keeps the bot alive. The
// commander's 3 lifelink life was priced as the 3 points above death, so
// it outbid the token (+19.31 against +14.73) and the bot gave up its
// commander for a chump a 1/1 Spirit could make.
func TestALifelinkCommanderDoesNotChumpWhereASpareTokenSurvivesTheSame(t *testing.T) {
	in := lifelinkChumpBoard(t, 5,
		[]protocol.CardView{lifelinkCommander(1), spareToken(2, "Spirit", 1, 1)},
		[]protocol.CardView{attacker(50, "Ogre", 5, 5)})
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); got != "Block Ogre with Spirit" {
		t.Fatalf("chose %q (%s); want the Spirit token's chump, the commander kept home", got, d.Reason)
	}
}

// Seed 31610300's game 27b5299c, turn 10, cut down: the bot on 26 with
// four tramplers (19 power) coming. Olivia chumped the 5/4 Shifting
// Ceratops at +19.25 while a Rogue token's chump of it was +11.80.
func TestALifelinkCommanderDoesNotChumpATramplerOverAToken(t *testing.T) {
	vihaan := creature(cardID(3), 0, "Vihaan, Goldwaker", 3, 3)
	vihaan.TypeLine = "Legendary Creature — Human Warrior"
	vihaan.ManaCost = "{2}{R}"
	in := lifelinkChumpBoard(t, 26,
		[]protocol.CardView{lifelinkCommander(1), vihaan, spareToken(2, "Rogue", 2, 2)},
		[]protocol.CardView{
			attacker(50, "Shifting Ceratops", 5, 4, keywords("trample")),
			attacker(51, "Marauding Raptor", 6, 3, keywords("trample")),
			attacker(52, "Tributary Instructor", 4, 4, keywords("trample")),
			attacker(53, "Pantlaza, Sun-Favored", 4, 4, keywords("trample")),
		})
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Olivia") {
		t.Fatalf("chose %q (%s); want a chump by the token or Vihaan, the commander kept home", got, d.Reason)
	}
}
