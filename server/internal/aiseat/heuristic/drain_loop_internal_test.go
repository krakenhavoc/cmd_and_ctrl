package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_loop_internal_test.go pins Config.DrainLoopLethal's reads (#8011):
// which seat holds an assembled Sanguine Bond loop, which permanent
// breaks it, which spell completes it, and which sweep sets it off.

func loopEnchantment(id, controller string, row protocol.PurposeView) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: id, Owner: controller, Controller: controller,
		TypeLine: "Enchantment", KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: id, Purpose: &row}}}
}

var (
	bondRow  = protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true}
	bloodRow = protocol.PurposeView{Fires: "opponent_loses_life", GainLifeThatMuch: true}
	// Syr Konrad, the Grim's death row: 1 to each opponent for another
	// creature's death.
	konradRow = protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1}
)

func TestDrainLoopReadsTheAssembledSeat(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	b := seatB.String()
	bond, blood := loopEnchantment("bond", b, bondRow), loopEnchantment("blood", b, bloodRow)
	st := deathBoard(t, p, [3]int{12, 8, 20}, nil, bond, blood)
	if seats, ok := st.drainLoopSeats(p.cfg); !ok || !seats[b] {
		t.Fatalf("Bond and Blood on one seat: loop seats %v, want %s", seats, b)
	}
	if !st.drainLoopPiece(p.cfg, st.bf["bond"]) || !st.drainLoopPiece(p.cfg, st.bf["blood"]) {
		t.Errorf("each lone half breaks the loop")
	}
	// A second Bond: removing one leaves the loop.
	st = deathBoard(t, p, [3]int{12, 8, 20}, nil, bond, loopEnchantment("bond2", b, bondRow), blood)
	if st.drainLoopPiece(p.cfg, st.bf["bond"]) {
		t.Errorf("with two Bonds one Bond is not the piece")
	}
	if !st.drainLoopPiece(p.cfg, st.bf["blood"]) {
		t.Errorf("the lone Blood still is")
	}
	// Halves on two seats are no loop.
	st = deathBoard(t, p, [3]int{12, 8, 20}, nil, bond, loopEnchantment("blood", seatC.String(), bloodRow))
	if _, ok := st.drainLoopSeats(p.cfg); ok {
		t.Errorf("halves on two seats read as a loop")
	}
	if st.drainLoopPiece(p.cfg, st.bf["bond"]) {
		t.Errorf("a half without its partner read as a piece")
	}
}

func TestDrainLoopCompletesOnTheSecondHalf(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	b := seatB.String()
	st := deathBoard(t, p, [3]int{12, 8, 20}, nil, loopEnchantment("bond", b, bondRow))
	blood := loopEnchantment("blood", b, bloodRow)
	if !st.drainLoopCompletes(p.cfg, &blood, b) {
		t.Errorf("Exquisite Blood cast beside its controller's Bond does not read as completing the loop")
	}
	if st.drainLoopCompletes(p.cfg, &blood, seatC.String()) {
		t.Errorf("Blood cast by a seat without a Bond completes nothing")
	}
	bond := loopEnchantment("bond9", b, bondRow)
	if st.drainLoopCompletes(p.cfg, &bond, b) {
		t.Errorf("a second Bond completes nothing")
	}
	off := DefaultConfig()
	off.DrainLoopLethal = false
	if st.drainLoopCompletes(off, &blood, b) {
		t.Errorf("switch off still reads the loop")
	}
}

// The 7610607 T12 window: Day of Judgment into Syr Konrad beside both
// halves. Konrad's damage for the bot's own creature starts the loop.
func TestASweepIntoAnAssembledLoopIsRefused(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	b := seatB.String()
	konrad := deathBody("konrad", seatB, konradRow)
	mine := deathBody("yshtola", seatA)
	bond, blood := loopEnchantment("bond", b, bondRow), loopEnchantment("blood", b, bloodRow)

	st := deathBoard(t, p, [3]int{12, 8, 20}, nil, konrad, mine, bond, blood)
	if !st.sweepStartsDrainLoop(p.cfg, destroyAll, 0, nil) {
		t.Errorf("Day of Judgment into Konrad beside the loop does not read as starting it")
	}
	if _, refused := p.sweepDrainCost(st, destroyAll, 0, nil); !refused {
		t.Errorf("the sweep that starts the loop is not refused")
	}
	// Konrad alone dies: "another creature" sees nothing, nothing fires.
	st = deathBoard(t, p, [3]int{12, 8, 20}, nil, konrad, bond, blood)
	if st.sweepStartsDrainLoop(p.cfg, destroyAll, 0, nil) {
		t.Errorf("a sweep that kills only Konrad reads as starting the loop")
	}
	// Without Exquisite Blood the same sweep is a 1-life price, not a death.
	st = deathBoard(t, p, [3]int{12, 8, 20}, nil, konrad, mine, bond)
	if _, refused := p.sweepDrainCost(st, destroyAll, 0, nil); refused {
		t.Errorf("without the loop the sweep is refused at 12 life for a 1-point drain")
	}
}

func TestRemovalAtALoopHalfClearsTheLethalFloor(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	b := seatB.String()
	bond, blood := loopEnchantment("bond", b, bondRow), loopEnchantment("blood", b, bloodRow)
	st := deathBoard(t, p, [3]int{12, 8, 20}, nil, bond, blood)
	if got := st.threatRemovalValue(cfg, st.bf["blood"], 1); got < cfg.LethalClockFloor {
		t.Errorf("removal at the loop's Blood priced %.2f, want at least %.2f", got, cfg.LethalClockFloor)
	}
	off := cfg
	off.DrainLoopLethal = false
	if got := st.threatRemovalValue(off, st.bf["blood"], 1); got >= cfg.LethalClockFloor {
		t.Errorf("switch off priced the Blood %.2f; the test no longer shows the difference", got)
	}
}

// The 7610501 T6 window: Exquisite Blood on the stack beside its
// controller's Sanguine Bond. A counter at it is priced as the game.
func TestACounterAtTheLoopsSecondHalfClearsTheLethalFloor(t *testing.T) {
	b := seatB.String()
	price := func(cfg Config, bond bool) float64 {
		t.Helper()
		p := NewWithConfig(cfg)
		v := protocol.GameView{Turn: protocol.TurnView{Seq: 6, Number: 6, Step: "precombat_main"}}
		for i, id := range []uuid.UUID{seatA, seatB, seatC} {
			v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: 30})
		}
		if bond {
			v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: []protocol.CardView{loopEnchantment("bond", b, bondRow)}}
		}
		blood := loopEnchantment("blood", b, bloodRow)
		blood.ManaCost = "{4}{B}"
		v.Stack = protocol.ZoneView{Kind: "stack", Cards: []protocol.CardView{blood}}
		v.StackItems = []protocol.StackItemView{{ID: "item", Kind: "spell", SourceCardID: "blood", Controller: b}}
		st := p.newState(aiseat.Input{View: v, Seat: seatA})
		c := st.stack["blood"]
		if c == nil {
			t.Fatalf("Exquisite Blood is not on the stack the state reads")
		}
		got, _, ok := st.counterThreatOf(cfg, c)
		if !ok {
			t.Fatalf("no counter price for the Blood")
		}
		return got
	}
	cfg := DefaultConfig()
	if got := price(cfg, true); got < cfg.LethalClockFloor {
		t.Errorf("a counter at the Blood beside Bond priced %.2f, want at least %.2f", got, cfg.LethalClockFloor)
	}
	if got := price(cfg, false); got >= cfg.LethalClockFloor {
		t.Errorf("a counter at a Blood with no Bond out priced %.2f, the loop's floor", got)
	}
	off := cfg
	off.DrainLoopLethal = false
	if got := price(off, true); got >= cfg.LethalClockFloor {
		t.Errorf("switch off priced the Blood %.2f; the test no longer shows the difference", got)
	}
}
