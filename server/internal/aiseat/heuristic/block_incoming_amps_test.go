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

func giselaAmp() *protocol.DamageBonusView {
	return &protocol.DamageBonusView{Times: 2, HalvesTaken: true, AnySource: true}
}

func noIncomingAmps(c *heuristic.Config) { c.BlockIncomingAmps = false }

// The miss: a third seat's Gisela doubles seat 1's swing, and the bot
// took no blocks into it.
func TestAThirdSeatsGiselaDoublesTheSwing(t *testing.T) {
	b := incomingTable(2, giselaAmp())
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

// Bloodletter of Aclazotz under the attacker (data69's seed 9969104):
// on 36 the swing of 18 takes 36 life, so the Giant chumps. It doubles
// the life alone, so a blocker is still dealt the printed damage: a 4/5
// free-blocks a 4/4. A Bloodletter in another seat, whose turn it isn't,
// is not read.
func TestBloodletterDoublesTheLifeASwingTakes(t *testing.T) {
	blood := func() *protocol.DamageBonusView {
		return &protocol.DamageBonusView{Times: 2, OpponentsLifeOnOwnTurn: true}
	}
	if got := incomingTable(1, blood()).decide(t, nil); got != chumpTheWurm {
		t.Errorf("seat 1's Bloodletter under an 18-power swing at 36 life: chose %q, want %q", got, chumpTheWurm)
	}
	if got := incomingTable(1, blood()).decide(t, noIncomingAmps); got != "No blocks" {
		t.Errorf("switch off: chose %q, want the old no-block", got)
	}
	if got := incomingTable(2, blood()).decide(t, nil); got != "No blocks" {
		t.Errorf("seat 2's Bloodletter in seat 1's turn: chose %q, want no block", got)
	}
	src := creature(cardID(10), 1, "Bloodletter of Aclazotz", 2, 4)
	src.Tapped = true
	src.Purpose = &protocol.PurposeView{DamageBonus: blood()}
	b := blockTable{
		life:      36,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Hill Ogre", 4, 4)},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Giant Spider", 4, 5)},
		others:    []protocol.CardView{src},
		opp:       []seatOpt{withHandCount(2)},
	}
	if got := b.decide(t, nil); got != "Block Hill Ogre with Giant Spider" {
		t.Errorf("Bloodletter and a free block: chose %q, want the Spider's free kill", got)
	}
}
