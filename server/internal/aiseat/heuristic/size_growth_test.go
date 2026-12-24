package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// size_growth_test.go pins #7730 (Config.BlockPricesSizeGrowth) and
// #7726 (Config.BlockChargesWither).

// satyaDoubleBlock is judged-7f2eb85e-772-s3 cut down: Satya (3/5,
// menace) attacks the bot at 37; Whisperwood (4/4) with either Old
// Stickfingers (1/1, one creature card in the graveyard) or a vanilla
// 2/2 kills it, and Satya's 3 damage kills the smaller partner.
func satyaDoubleBlock(t *testing.T, stick protocol.CardView) aiseat.Input {
	t.Helper()
	satya := creature(cardID(900), 1, "Satya, Aetherflux Genius", 3, 5, keywords("menace"))
	satya.Tapped = true
	satya.AttackingTarget = seatID(0).String()
	whisper := creature(cardID(1), 0, "Whisperwood Elemental", 4, 4)
	bear := creature(cardID(3), 0, "Grizzly Bears", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(37),
		withGraveyard(creature(cardID(50), 0, "Nightmare Shepherd", 4, 4))), newSeat(1)},
		withBattlefield(satya, whisper, stick, bear), withTurn(9, 1, "declare_blockers"))
	return input(0, v,
		groupBlockMove(t, 0, satya.InstanceID, stick.InstanceID, whisper.InstanceID),
		groupBlockMove(t, 0, satya.InstanceID, stick.InstanceID, bear.InstanceID),
		groupBlockMove(t, 0, satya.InstanceID, whisper.InstanceID, bear.InstanceID),
		finishBlocksMove(0))
}

func TestBlockSpendsAFixedBodyBeforeOneThatGrows(t *testing.T) {
	stick := creature(cardID(2), 0, "Old Stickfingers", 1, 1)
	stick.Purpose = &protocol.PurposeView{SizeCounts: "graveyard_creature"}
	in := satyaDoubleBlock(t, stick)
	want := "Block " + cardID(900) + " with " + cardID(1) + " and " + cardID(3)
	if got := chose(t, in, decideWith(t, in, nil)); got != want {
		t.Fatalf("chose %q, want Whisperwood and the vanilla 2/2", got)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockPricesSizeGrowth = false })
	if got := chose(t, in, off); !strings.Contains(got, cardID(2)) {
		t.Fatalf("switch off: chose %q, want the old pick that spends Stickfingers", got)
	}
}

// The guard: a 1/1 whose size is fixed is still the cheaper partner.
func TestBlockStillSpendsAFixedOneOne(t *testing.T) {
	in := satyaDoubleBlock(t, creature(cardID(2), 0, "Savannah Lions", 1, 1))
	want := "Block " + cardID(900) + " with " + cardID(2) + " and " + cardID(1)
	if got := chose(t, in, decideWith(t, in, nil)); got != want {
		t.Fatalf("chose %q, want the fixed 1/1 and Whisperwood", got)
	}
}

// witherBlock: a 5/5 attacks the bot's 8/6 commander alone.
func witherBlock(t *testing.T, life int, kw ...string) aiseat.Input {
	t.Helper()
	atk := creature(cardID(900), 1, "Village Pillagers", 5, 5, keywords(kw...))
	atk.Tapped = true
	atk.AttackingTarget = seatID(0).String()
	valgavoth := creature(cardID(1), 0, "Valgavoth, Harrower of Souls", 8, 6, commander())
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1)},
		withBattlefield(atk, valgavoth), withTurn(9, 1, "declare_blockers"))
	return input(0, v, blockMove(t, 0, valgavoth.InstanceID, atk.InstanceID), finishBlocksMove(0))
}

func blocked(t *testing.T, in aiseat.Input, tweak func(*heuristic.Config)) bool {
	t.Helper()
	return strings.HasPrefix(chose(t, in, decideWith(t, in, tweak)), "Block")
}

// At 30 the 8/6 does not take five -1/-1 counters to kill a 5/5 wither
// attacker; with the switch off the survivor costs nothing and it does.
// (An infect 5/5 is still blocked: unblocked it deals five poison.)
func TestWitherCountersOnASurvivorAreCharged(t *testing.T) {
	in := witherBlock(t, 30, "wither")
	if blocked(t, in, nil) {
		t.Fatal("blocked; the 8/6 is a 3/1 for good")
	}
	if !blocked(t, in, func(c *heuristic.Config) { c.BlockChargesWither = false }) {
		t.Fatal("switch off: no block; want the old free kill")
	}
	if !blocked(t, witherBlock(t, 30, "infect"), nil) {
		t.Fatal("no block on an infect 5/5: five poison is worth more than the counters")
	}
}

// The guards: the same block on an attacker without wither is still a
// free kill, and at 5 life the wither attacker is still blocked.
func TestWitherChargeKeepsFreeKillsAndBlocksToSurvive(t *testing.T) {
	if !blocked(t, witherBlock(t, 30), nil) {
		t.Fatal("no block on a 5/5 without wither")
	}
	if !blocked(t, witherBlock(t, 5, "wither"), nil) {
		t.Fatal("no block at 5 life on a lethal wither attacker")
	}
}
