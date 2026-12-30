package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// burn_pair_kill_test.go is #10217 (burn_pair_kill.go).

func burnSpell(id, name, cost string, dmg int) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: dmg}}}
	return c
}

// burnPairTable: judged147's 14710803 seq 178 in small. The bot's own
// main phase with `lands` untapped Mountains, Wild Slash (2) and
// Incinerate (3) in hand beside a 4-mana Hellrider, across from an
// opposing Hydra of toughness `tough`.
func burnPairTable(t *testing.T, lands, tough int) aiseat.Input {
	t.Helper()
	hydra := creature(cardID(1), 1, "Kalonian Hydra", tough, tough)
	hydra.ManaCost = "{3}{G}{G}"
	hydra.Abilities = []string{"trample"}
	hellrider := creature(cardID(22), 0, "Hellrider", 3, 3)
	hellrider.ManaCost = "{2}{R}{R}"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withLife(16), withHand(burnSpell(cardID(20), "Wild Slash", "{R}", 2), burnSpell(cardID(21), "Incinerate", "{1}{R}", 3), hellrider)),
			newSeat(1, withLife(21), withHandCount(4)),
		},
		withBattlefield(append([]protocol.CardView{hydra}, mountains(lands, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Wild Slash the Hydra", cardTarget(hydra.InstanceID)),
		castMove(t, 0, cardID(21), "Incinerate the Hydra", cardTarget(hydra.InstanceID)),
		castMove(t, 0, cardID(22), "Cast Hellrider"))
}

func TestTwoBurnSpellsKillWhatNeitherKillsAlone(t *testing.T) {
	isBurn := func(s string) bool { return s == "Wild Slash the Hydra" || s == "Incinerate the Hydra" }
	in := burnPairTable(t, 4, 4)
	if got := chose(t, in, decide(t, heuristic.New(), in)); !isBurn(got) {
		t.Errorf("a 4/4 Hydra, 2 + 3 damage on four Mountains: chose %q, want a burn spell at the Hydra", got)
	}
	if got := chose(t, in, decide(t, holdMarked(), in)); isBurn(got) {
		t.Errorf("with ReleaseMarkedKills off a burn spell was cast too (%q); the test no longer shows the difference", got)
	}
	// Incinerate goes first: the larger damage.
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Incinerate the Hydra" {
		t.Errorf("chose %q, want Incinerate (3) before Wild Slash (2)", got)
	}
	// 5 damage does not kill a 6/6: nothing changes.
	in = burnPairTable(t, 4, 6)
	if got := chose(t, in, decide(t, heuristic.New(), in)); isBurn(got) {
		t.Errorf("a 6/6 Hydra: chose %q, want no burn spell", got)
	}
	// Two Mountains pay one burn spell and not both ({R} and {1}{R}).
	in = burnPairTable(t, 2, 4)
	if got := chose(t, in, decide(t, heuristic.New(), in)); isBurn(got) {
		t.Errorf("two Mountains: chose %q, want no burn spell (the pair isn't payable)", got)
	}
}

// Once the first spell's damage is marked, the second is a kill by
// itself and goes now (#6771).
func TestTheSecondBurnSpellFinishesTheKill(t *testing.T) {
	in := burnPairTable(t, 3, 4)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Kalonian Hydra" {
			c.DamageMarked = 3
		}
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Wild Slash the Hydra" {
		t.Errorf("3 damage marked on the 4/4: chose %q, want Wild Slash to finish it", got)
	}
}
