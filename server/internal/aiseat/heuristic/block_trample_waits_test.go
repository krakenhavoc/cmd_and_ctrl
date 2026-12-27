package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_trample_waits_test.go pins Config.BlockNextAttackTrampleWaits
// (#8840) on two boards from bot231's audit, with the bot in seat 0.

func vigilantToken(c *protocol.CardView) { c.IsToken = true; c.Abilities = []string{"vigilance"} }
func plainToken(c *protocol.CardView)    { c.IsToken = true }

// ghaltaBoard is seed 2312402, turn 16, cut down: the bot is on 26 and
// its last opponent swings Ghalta, Stampede Tyrant (12/12 trample) with a
// Massacre Wurm and Meren its Titania and Fanatic already block, so 12 of
// 22 connects. Four Warrior 1/1 tokens are free; home holds `home` more
// opposing creatures.
func ghaltaBoard(t *testing.T, home int, tweak func(*heuristic.Config)) string {
	t.Helper()
	ghalta := creature(cardID(900), 1, "Ghalta, Stampede Tyrant", 12, 12, tapped(), withAbilities("trample", "lifelink", "hexproof", "haste"))
	wurm := creature(cardID(901), 1, "Massacre Wurm", 6, 5, tapped(), withAbilities("lifelink"))
	meren := creature(cardID(902), 1, "Meren of Clan Nel Toth", 4, 3, tapped(), withAbilities("lifelink"))
	meren.IsCommander = true
	for _, a := range []*protocol.CardView{&ghalta, &wurm, &meren} {
		a.AttackingTarget = seatID(0).String()
	}
	titania := creature(cardID(10), 0, "Titania, Protector of Argoth", 5, 3)
	titania.BlockingTarget = wurm.InstanceID
	fanatic := creature(cardID(11), 0, "Fanatic of Rhonas", 1, 4)
	fanatic.BlockingTarget = meren.InstanceID
	cards := []protocol.CardView{ghalta, wurm, meren, titania, fanatic}
	var moves []legal.Move
	for i := 0; i < 4; i++ {
		w := creature(cardID(20+i), 0, "Warrior", 1, 1, vigilantToken)
		cards = append(cards, w)
		moves = append(moves, blockMove(t, 0, w.InstanceID, ghalta.InstanceID))
	}
	for i, n := range []string{"Six", "Umbral Collar Zealot", "Meteor Golem"}[:home] {
		cards = append(cards, creature(cardID(950+i), 1, n, 3, 3))
	}
	moves = append(moves, finishBlocksMove(0))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(26)), newSeat(1, withLife(32)), newSeat(2, withEliminated()), newSeat(3, withEliminated())},
		withBattlefield(cards...), withTurn(16, 1, "declare_blockers"))
	d := decideWith(t, input(0, v, moves...), tweak)
	if d.Index == len(moves)-1 {
		return "Done blocking"
	}
	if d.Index < 0 || d.Index >= len(moves) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return "Block Ghalta with Warrior"
}

func TestSpareTokensDoNotChumpATramplerForTheirToughness(t *testing.T) {
	if got := ghaltaBoard(t, 3, nil); got != "Done blocking" {
		t.Fatalf("chose %q; want the Warriors kept home", got)
	}
	if got := ghaltaBoard(t, 3, func(c *heuristic.Config) { c.BlockNextAttackTrampleWaits = false }); got != "Block Ghalta with Warrior" {
		t.Fatalf("switch off: chose %q; want the old chump", got)
	}
}

// With three opposing creatures and four free Warriors, one of them is
// surplus next turn: it chumps now, as before.
func TestASurplusSpareTokenStillChumpsATrampler(t *testing.T) {
	if got := ghaltaBoard(t, 0, nil); got != "Block Ghalta with Warrior" {
		t.Fatalf("chose %q; want the surplus Warrior to chump", got)
	}
}

// humanGangBoard is seed 2312203, turn 8, cut down: the bot is on 29,
// Ghalta the Unstoppable (8/8 trample) and Old Gnawbone (7/7 flying
// trample) attack, its Beast already blocks a Wolfbriar Elemental, and
// seven Human 3/3 tokens are free. Three of them kill Ghalta.
func TestATramplerChumpThatStartsAKillingGangIsKept(t *testing.T) {
	ghalta := creature(cardID(900), 3, "Ghalta the Unstoppable", 8, 8, tapped(), withAbilities("trample"))
	gnawbone := creature(cardID(901), 3, "Old Gnawbone", 7, 7, tapped(), withAbilities("flying", "trample"))
	wolfbriar := creature(cardID(902), 3, "Wolfbriar Elemental", 4, 4, tapped(), withAbilities("trample"))
	for _, a := range []*protocol.CardView{&ghalta, &gnawbone, &wolfbriar} {
		a.AttackingTarget = seatID(0).String()
	}
	beast := creature(cardID(10), 0, "Beast", 4, 4, plainToken)
	beast.BlockingTarget = wolfbriar.InstanceID
	cards := []protocol.CardView{ghalta, gnawbone, wolfbriar, beast}
	for i, n := range []string{"Arbor Elf", "Wolf", "Goreclaw, Terror of Qal Sisma", "Eternal Witness"} {
		cards = append(cards, creature(cardID(950+i), 3, n, 2, 2))
	}
	var humans []string
	for i := 0; i < 7; i++ {
		h := creature(cardID(20+i), 0, "Human", 3, 3, plainToken)
		cards = append(cards, h)
		humans = append(humans, h.InstanceID)
	}
	for name, tweak := range map[string]func(*heuristic.Config){"on": nil, "off": func(c *heuristic.Config) { c.BlockNextAttackTrampleWaits = false }} {
		// Declare blocks one at a time, as the seat does, until it is done.
		board := append([]protocol.CardView(nil), cards...)
		on := 0
		for step := 0; step < len(humans)+1; step++ {
			var moves []legal.Move
			var free []int
			for i := range board {
				if board[i].Name == "Human" && board[i].BlockingTarget == "" {
					moves = append(moves, blockMove(t, 0, board[i].InstanceID, ghalta.InstanceID))
					free = append(free, i)
				}
			}
			moves = append(moves, finishBlocksMove(0))
			v := newView([]protocol.PlayerView{newSeat(0, withLife(29)), newSeat(1, withEliminated()), newSeat(2, withEliminated()), newSeat(3, withLife(45))},
				withBattlefield(board...), withTurn(8, 3, "declare_blockers"))
			d := decideWith(t, input(0, v, moves...), tweak)
			if d.Index < 0 || d.Index >= len(free) {
				break
			}
			board[free[d.Index]].BlockingTarget = ghalta.InstanceID
			on++
		}
		// Three Human 3/3s deal Ghalta's 8 toughness.
		if on < 3 {
			t.Errorf("switch %s: %d Humans block Ghalta; want the gang of three or more that kills it", name, on)
		}
	}
}
