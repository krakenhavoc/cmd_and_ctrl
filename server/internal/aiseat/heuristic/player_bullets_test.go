package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// player_bullets_test.go pins Config.PlayerBulletHelpsPick (#7451): a
// modal bullet that gives its player pick life is not damage at that
// player.

func inscriptionOfAbundance(id string) protocol.CardView {
	c := spell(id, 0, "Inscription of Abundance", "{1}{G}")
	c.Modes = &protocol.ModeSpecView{Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Put two +1/+1 counters on target creature."},
		{Label: "Target player gains X life, where X is the greatest power among creatures they control.",
			LegalTargets: &protocol.LegalTargetsView{Min: 1, Max: 1, Beneficial: true}},
		{Label: "Target creature you control fights target creature you don't control."},
	}}
	return c
}

// #7451, data49: blc-squirreled-away, lcc-explorers-of-the-deep,
// mkc-deep-clue-sea, dsc-jump-scare, seed 7490328 B, turn 3. The bot
// (dsc-jump-scare) has no creature; an opponent has Plaguecrafter and
// Morska, Undersea Sleuth.
func TestPlayerBulletGainIsNotDamageAtAnOpponent(t *testing.T) {
	plague := creature(cardID(1), 1, "Plaguecrafter", 3, 2)
	morska := creature(cardID(2), 1, "Morska, Undersea Sleuth", 2, 3)
	id, bs := cardID(20), cardID(21)
	brainstorm := spell(bs, 0, "Brainstorm", "{U}")
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(inscriptionOfAbundance(id), brainstorm)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{plague, morska}, manaLands(3, 0, 100)...)...),
		withTurn(3, 0, "precombat_main"),
	)
	const atThem, atMe, counters = "Life at the opponent", "Life at me", "Counters on Plaguecrafter"
	const draw = "Brainstorm"
	moves := []legal.Move{
		passMove(0),
		castMove(t, 0, bs, draw),
		bulletCast(t, id, counters, []int{0}, bulletPick("card", plague.InstanceID, 0)),
		bulletCast(t, id, atThem, []int{1}, bulletPick("player", seatID(1).String(), 0)),
		bulletCast(t, id, atMe, []int{1}, bulletPick("player", seatID(0).String(), 0)),
	}
	on := heuristic.New()
	cfg := heuristic.DefaultConfig()
	cfg.PlayerBulletHelpsPick = false
	// #7718's hold would keep the Inscription at a player too.
	cfg.HoldModalInstants = false
	off := heuristic.NewWithConfig(cfg)
	in := input(0, v, moves...)
	for _, l := range []string{atThem, atMe, counters, draw} {
		t.Logf("%-28s on %+.2f off %+.2f", l, rankValue(t, on, in, l), rankValue(t, off, in, l))
	}
	if a, b := rankValue(t, on, in, atThem), rankValue(t, off, in, atThem); !(a < b) || a >= 0 {
		t.Errorf("%q priced %.2f with the switch, %.2f without; want it lower and below passing", atThem, a, b)
	}
	if got := chose(t, in, decide(t, on, in)); got != "Pass priority" && got != draw {
		t.Errorf("chose %q; want Brainstorm or a pass", got)
	}
	if got := chose(t, in, decide(t, off, in)); got != atThem {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
}

// A gain at the bot is worth the life: Inscription at the bot's own
// 5/5 gains 5.
func TestPlayerBulletGainAtTheBotIsTheLife(t *testing.T) {
	mine := creature(cardID(1), 0, "Grizzly Giant", 5, 5)
	theirs := creature(cardID(2), 1, "Plaguecrafter", 3, 2)
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(inscriptionOfAbundance(id))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{mine, theirs}, manaLands(3, 0, 100)...)...),
		withTurn(3, 0, "precombat_main"),
	)
	const atThem, atMe = "Life at the opponent", "Life at me"
	in := input(0, v, passMove(0),
		bulletCast(t, id, atThem, []int{1}, bulletPick("player", seatID(1).String(), 0)),
		bulletCast(t, id, atMe, []int{1}, bulletPick("player", seatID(0).String(), 0)))
	p := heuristic.New()
	if a, b := rankValue(t, p, in, atMe), rankValue(t, p, in, atThem); !(a > b) {
		t.Errorf("%q priced %.2f, %q %.2f; the bot's own gain should lead", atMe, a, atThem, b)
	}
}
