package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_own_amps_test.go pins Config.BlockOwnDamageBonus
// (block_own_amps.go, #7141) on a board cut down from blocks1's t06w12
// (seed 141604, round 9, seat 3, mkc-blame-game): the bot's Gisela,
// Blade of Goldnight (tapped, out of the block) doubles the damage its
// blockers deal and halves what the attackers deal it. A 10/10 Hydra
// Broodmaster and a 4/4 Goreclaw come at the bot. Its 6/6 Imperial
// Hellkite deals the Broodmaster 12 and takes 5: a free kill of the
// bigger attacker.

func giselaBoard() blockTable {
	gisela := creature(cardID(10), 0, "Gisela, Blade of Goldnight", 5, 5)
	gisela.Abilities = []string{"flying", "first strike"}
	gisela.Tapped = true
	gisela.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2, HalvesTaken: true}}
	brood := creature(cardID(900), 1, "Hydra Broodmaster", 10, 10)
	gore := creature(cardID(901), 1, "Goreclaw, Terror of Qal Sisma", 4, 4)
	gore.IsCommander = true
	hellkite := creature(cardID(1), 0, "Imperial Hellkite", 6, 6)
	hellkite.Abilities = []string{"flying"}
	beast := creature(cardID(2), 0, "Beast", 3, 3)
	beast.IsToken = true
	b := blockTable{
		life:      30,
		attackers: []protocol.CardView{brood, gore},
		blockers:  []protocol.CardView{hellkite, beast},
		opp:       []seatOpt{withHandCount(2)},
	}
	b.others = append(b.others, gisela, land(cardID(800), 1), land(cardID(801), 1))
	return b
}

func TestGiselaLetsTheHellkiteKillTheBroodmaster(t *testing.T) {
	b := giselaBoard()
	if got := b.decide(t, nil); got != "Block Hydra Broodmaster with Imperial Hellkite" {
		t.Fatalf("Gisela on the bot's side: chose %q; want the Hellkite on the Broodmaster", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockOwnDamageBonus = false }); got == "Block Hydra Broodmaster with Imperial Hellkite" {
		t.Fatalf("switch off: chose %q; want the old pick, blind to Gisela", got)
	}
}

// Without Gisela the 6/6 does not take on the 10/10: the read changes
// only with a bonus on the bot's side.
func TestNoBonusNoHellkiteOnTheBroodmaster(t *testing.T) {
	b := giselaBoard()
	b.others = b.others[1:]
	if got := b.decide(t, nil); got == "Block Hydra Broodmaster with Imperial Hellkite" {
		t.Fatalf("no Gisela: chose %q; the Hellkite dies to the Broodmaster for nothing", got)
	}
}

// An opponent's Gisela is not the bot's: it neither doubles the bot's
// blockers nor halves the attackers.
func TestAnOpponentsGiselaIsNotRead(t *testing.T) {
	b := giselaBoard()
	b.others[0].Controller = b.attackers[0].Controller
	if got := b.decide(t, nil); got == "Block Hydra Broodmaster with Imperial Hellkite" {
		t.Fatalf("the opponent's Gisela: chose %q; want no read of it", got)
	}
}
