package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_evasive_swing_test.go pins Config.BlockEvasiveSwing (#6791) on a
// board cut down from judged-e623cdb3-1421-s2: two big fliers attack the bot
// at 34, and of its many bodies only a 4/4 flier can block them.

type evasiveBoard struct {
	life      int
	oppLife   int
	evasion   string
	thirdSeat bool
	oppHome   int
}

func (b evasiveBoard) decide(t *testing.T, tweak func(*heuristic.Config)) string {
	t.Helper()
	eulogist := creature(cardID(1), 0, "Moonstone Eulogist", 4, 4, keywords("flying"))
	cards := []protocol.CardView{eulogist, creature(cardID(2), 0, "Squirrel Mob", 10, 10)}
	for i := 0; i < 8; i++ {
		cards = append(cards, asToken(creature(cardID(10+i), 0, "Squirrel", 1, 1)))
	}
	var moves []legal.Move
	var names []string
	for i, a := range []protocol.CardView{
		creature(cardID(900), 1, "Patron of the Vein", 13, 13, keywords(b.evasion)),
		creature(cardID(901), 1, "Drana, Liberator of Malakir", 10, 11, keywords(b.evasion, "first strike")),
	} {
		a.Tapped = true
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
		moves = append(moves, blockMove(t, 0, eulogist.InstanceID, a.InstanceID))
		names = append(names, "Block "+[]string{"Patron", "Drana"}[i])
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	cards = append(cards, creature(cardID(910), 1, "Malcolm, Keen-Eyed Navigator", 2, 2, keywords("flying")))
	for i := 0; i < b.oppHome; i++ {
		cards = append(cards, creature(cardID(920+i), 1, "Pirate", 4, 3))
	}
	third := newSeat(2, withEliminated())
	if b.thirdSeat {
		third = newSeat(2)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(b.life)), newSeat(1, withLife(b.oppLife)), third, newSeat(3, withEliminated())},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	d := decideWith(t, input(0, v, moves...), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// Unblocked, 34 goes to 11, and the next swing's fliers are 25 power with
// one flier to stop 13 of it. Kept home, the Eulogist saves nothing.
func TestACardChumpsAFlierTheGroundCannotHold(t *testing.T) {
	b := evasiveBoard{life: 34, oppLife: 30, evasion: "flying", oppHome: 5}
	if got := b.decide(t, nil); got != "Block Patron" {
		t.Fatalf("chose %q; want Patron chumped", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockEvasiveSwing = false }); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want the old No blocks", got)
	}
}

func TestACardStaysHomeFromAChumpWhen(t *testing.T) {
	for name, b := range map[string]evasiveBoard{
		"the ground can hold the next swing":     {life: 34, oppLife: 30, evasion: "vigilance", oppHome: 5},
		"the next swing leaves life":             {life: 46, oppLife: 30, evasion: "flying", oppHome: 5},
		"the next swing may go at another seat":  {life: 34, oppLife: 30, evasion: "flying", oppHome: 5, thirdSeat: true},
		"the bot's next attack kills with it in": {life: 34, oppLife: 12, evasion: "flying"},
	} {
		if got := b.decide(t, nil); got != "No blocks" {
			t.Errorf("%s: chose %q; want No blocks", name, got)
		}
	}
}
