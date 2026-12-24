package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_incoming_amps_test.go pins Config.BlockIncomingAmps
// (block_incoming_amps.go, #7750) on a board cut down from data61's seed
// 7930207, round 9: seat 1 swings 18 at the bot on 36 life, and an
// amplifier on the table doubles it to 36. The bot's Hill Giant chumps the
// Wurm to live; without the doubling the swing doesn't kill and the
// Giant stays home.

const chumpTheWurm = "Block Craw Wurm with Hill Giant"

// incomingTable is the swing with amp on the battlefield under seat
// ctrl, or nothing with amp nil.
func incomingTable(ctrl int, amp *protocol.DamageBonusView) blockTable {
	wurm := creature(cardID(900), 1, "Craw Wurm", 10, 10)
	angel := creature(cardID(901), 1, "Serra Angel", 8, 8)
	angel.Abilities = []string{"flying"}
	soldier := creature(cardID(1), 0, "Hill Giant", 3, 3)
	b := blockTable{
		life:      36,
		attackers: []protocol.CardView{wurm, angel},
		blockers:  []protocol.CardView{soldier},
		opp:       []seatOpt{withHandCount(2)},
	}
	if amp != nil {
		src := creature(cardID(10), ctrl, "Amplifier", 5, 5)
		src.Tapped = true
		src.Purpose = &protocol.PurposeView{DamageBonus: amp}
		b.others = append(b.others, src)
	}
	return b
}

func gisela() *protocol.DamageBonusView {
	return &protocol.DamageBonusView{Times: 2, HalvesTaken: true, AnySource: true}
}

func noIncomingAmps(c *heuristic.Config) { c.BlockIncomingAmps = false }

// The miss: a third seat's Gisela doubles seat 1's swing, and the bot
// took no blocks into it.
func TestAThirdSeatsGiselaDoublesTheSwing(t *testing.T) {
	b := incomingTable(2, gisela())
	if got := b.decide(t, nil); got != chumpTheWurm {
		t.Errorf("seat 2's Gisela under an 18-power swing at 36 life: chose %q, want %q", got, chumpTheWurm)
	}
	if got := b.decide(t, noIncomingAmps); got != "No blocks" {
		t.Errorf("switch off: chose %q, want the old no-block that was the miss", got)
	}
	if heuristic.BaselineConfig().BlockIncomingAmps {
		t.Error("BaselineConfig must read blocks as before")
	}
}

// The attacker's own amplifier (Angrath's Marauders) counts too.
func TestTheAttackersOwnAmplifierDoublesTheSwing(t *testing.T) {
	b := incomingTable(1, &protocol.DamageBonusView{Times: 2})
	if got := b.decide(t, nil); got != chumpTheWurm {
		t.Errorf("seat 1's own doubler: chose %q, want %q", got, chumpTheWurm)
	}
}

// A third seat's amplifier of its own sources (Angrath's Marauders under
// seat 2) does nothing to seat 1's attackers, and the bot's own Gisela
// does nothing to damage at the bot: no block either way.
func TestAmplifiersThatMissTheSwingAreNotRead(t *testing.T) {
	for name, b := range map[string]blockTable{
		"no amplifier":           incomingTable(0, nil),
		"a third seat's doubler": incomingTable(2, &protocol.DamageBonusView{Times: 2}),
		"the bot's own Gisela":   incomingTable(0, &protocol.DamageBonusView{Times: 2, AnySource: true}),
	} {
		if got := b.decide(t, nil); got != "No blocks" {
			t.Errorf("%s: chose %q, want no block against 18 at 36 life", name, got)
		}
	}
}
