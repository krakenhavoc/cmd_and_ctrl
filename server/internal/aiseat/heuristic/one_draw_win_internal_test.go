package heuristic

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_draw_win_internal_test.go pins Config.OneDrawFromLoop (#8587, ADR
// 0247 amendment 3): an opponent one piece from a drain loop, priced from
// public information only.

// loopSeat is how the test dresses seat B, which holds a lone half.
type loopSeat struct {
	hand      []protocol.CardView
	handCount int
	library   []protocol.CardView
	libCount  int
	graveyard []protocol.CardView
	commander *protocol.CardView
	exile     []protocol.CardView
}

func oneDrawBoard(t *testing.T, p *Policy, b loopSeat, bf ...protocol.CardView) *state {
	t.Helper()
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	for i, id := range []uuid.UUID{seatA, seatB, seatC} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: 30,
			Hand: protocol.ZoneView{Kind: "hand", Count: 5}, Library: protocol.ZoneView{Kind: "library", Count: 60}})
	}
	s := &v.Seats[1]
	s.Hand = protocol.ZoneView{Kind: "hand", Count: b.handCount, Cards: b.hand}
	s.Library = protocol.ZoneView{Kind: "library", Count: b.libCount, Cards: b.library}
	s.Graveyard = protocol.ZoneView{Kind: "graveyard", Count: len(b.graveyard), Cards: b.graveyard}
	if b.commander != nil {
		s.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{*b.commander}}
	}
	v.Exile = protocol.ZoneView{Kind: "exile", Count: len(b.exile), Cards: b.exile}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: bf}
	return p.newState(aiseat.Input{View: v, Seat: seatA})
}

// hiddenCard is a card of an opponent's hidden zone as a leaking view
// would carry it: named, with its rows, but not known to the bot.
func hiddenCard(c protocol.CardView) protocol.CardView {
	c.KnownByYou = false
	return c
}

func blankHand(n int) []protocol.CardView {
	out := make([]protocol.CardView, n)
	for i := range out {
		out[i] = protocol.CardView{InstanceID: uuid.NewString()}
	}
	return out
}

func commanderOf(seat uuid.UUID, colors ...string) *protocol.CardView {
	return &protocol.CardView{InstanceID: "cmdr", Name: "cmdr", Owner: seat.String(), Controller: seat.String(),
		TypeLine: "Legendary Creature", IsCommander: true, Colors: colors, KnownByYou: true}
}

func TestOneDrawLoopPricesALoneHalfByItsPartnerSeenInHand(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	b := seatB.String()
	bond := loopEnchantment("bond", b, bondRow)
	blood := loopEnchantment("blood", b, bloodRow)

	known := oneDrawBoard(t, p, loopSeat{hand: append(blankHand(4), blood), handCount: 5, libCount: 60}, bond)
	if got := known.threatRemovalValue(cfg, known.bf["bond"], 1); got < cfg.LethalClockFloor {
		t.Errorf("a lone Bond beside a seen Exquisite Blood in hand priced %.2f, want at least %.2f", got, cfg.LethalClockFloor)
	}
	off := cfg
	off.OneDrawFromLoop = false
	if got := known.threatRemovalValue(off, known.bf["bond"], 1); got >= cfg.LethalClockFloor/4 {
		t.Errorf("switch off: the lone Bond priced %.2f, want its board price", got)
	}

	// Nothing seen: about one draw in the library's size.
	unseen := oneDrawBoard(t, p, loopSeat{hand: blankHand(5), handCount: 5, libCount: 60}, bond)
	want := oneDrawLoopDeckShare * 6.0 / 65.0
	if got := unseen.oneDrawLoopChance(b, false); math.Abs(got-want) > 1e-9 {
		t.Errorf("unseen chance %.4f, want %.4f", got, want)
	}
	if got, w := unseen.oneDrawLoopFloor(cfg, unseen.bf["bond"], b, false), want/cfg.OneDrawWinShare*cfg.LethalClockFloor; math.Abs(got-w) > 1e-9 {
		t.Errorf("a lone Bond with nothing seen: floor %.4f, want %.4f, well under the lethal floor", got, w)
	}

	// The same reading for a lone Blood, missing its drain half.
	vito := loopEnchantment("vito", b, bondRow)
	lone := oneDrawBoard(t, p, loopSeat{hand: append(blankHand(4), vito), handCount: 5, libCount: 60}, blood)
	if got := lone.threatRemovalValue(cfg, lone.bf["blood"], 1); got < cfg.LethalClockFloor {
		t.Errorf("a lone Blood beside a seen Vito in hand priced %.2f, want at least %.2f", got, cfg.LethalClockFloor)
	}
}

func TestOneDrawLoopReadsColoursAndLostHalves(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	b := seatB.String()
	bond := loopEnchantment("bond", b, bondRow)
	blood := loopEnchantment("blood", b, bloodRow)
	base := loopSeat{hand: blankHand(5), handCount: 5, libCount: 60}

	white := base
	white.commander = commanderOf(seatB, "W")
	if got := oneDrawBoard(t, p, white, bond).oneDrawLoopChance(b, false); got != 0 {
		t.Errorf("a seat whose commander has no black: chance %.4f, want 0", got)
	}
	black := base
	black.commander = commanderOf(seatB, "W", "B")
	whole := oneDrawBoard(t, p, black, bond).oneDrawLoopChance(b, false)
	if whole <= 0 {
		t.Fatalf("a seat with a black commander: chance 0")
	}
	gy := black
	gy.graveyard = []protocol.CardView{blood}
	if got := oneDrawBoard(t, p, gy, bond).oneDrawLoopChance(b, false); math.Abs(got-whole*oneDrawLoopSeenLoss) > 1e-9 {
		t.Errorf("a Blood in its graveyard: chance %.4f, want %.4f", got, whole*oneDrawLoopSeenLoss)
	}
	ex := black
	ex.exile = []protocol.CardView{blood}
	if got := oneDrawBoard(t, p, ex, bond).oneDrawLoopChance(b, false); math.Abs(got-whole*oneDrawLoopSeenLoss) > 1e-9 {
		t.Errorf("a Blood it owns in exile: chance %.4f, want %.4f", got, whole*oneDrawLoopSeenLoss)
	}
	theirs := loopEnchantment("blood", seatC.String(), bloodRow)
	ex.exile = []protocol.CardView{theirs}
	if got := oneDrawBoard(t, p, ex, bond).oneDrawLoopChance(b, false); got != whole {
		t.Errorf("another seat's Blood in exile: chance %.4f, want %.4f", got, whole)
	}
}

func TestOneDrawLoopLeavesWhatDrainLoopPrices(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	b := seatB.String()
	bond := loopEnchantment("bond", b, bondRow)
	blood := loopEnchantment("blood", b, bloodRow)
	seen := loopSeat{hand: append(blankHand(4), blood), handCount: 5, libCount: 60}

	// Two Bonds: removing one leaves a Bond.
	st := oneDrawBoard(t, p, seen, bond, loopEnchantment("bond2", b, bondRow))
	if got := st.oneDrawLoopFloor(cfg, st.bf["bond"], b, false); got != 0 {
		t.Errorf("one of two Bonds: floor %.2f, want 0", got)
	}
	// Assembled: drainLoopPiece's floor, not this one.
	st = oneDrawBoard(t, p, seen, bond, loopEnchantment("blood9", b, bloodRow))
	if got := st.oneDrawLoopFloor(cfg, st.bf["bond"], b, false); got != 0 {
		t.Errorf("an assembled loop: floor %.2f, want 0", got)
	}
	// The bot's own half is never priced.
	mine := loopEnchantment("mybond", seatA.String(), bondRow)
	st = oneDrawBoard(t, p, seen, mine)
	if got := st.oneDrawLoopFloor(cfg, st.bf["mybond"], seatA.String(), false); got != 0 {
		t.Errorf("the bot's own Bond: floor %.2f, want 0", got)
	}
	// A counter at a first Bond cast beside a seen Blood in hand.
	st = oneDrawBoard(t, p, seen)
	if got := st.oneDrawLoopFloor(cfg, &bond, b, true); got < cfg.LethalClockFloor {
		t.Errorf("a Bond cast with a seen Blood in hand: floor %.2f, want at least %.2f", got, cfg.LethalClockFloor)
	}
	// The baseline reads nothing.
	if got := st.oneDrawLoopFloor(BaselineConfig(), &bond, b, true); got != 0 {
		t.Errorf("baseline: floor %.2f, want 0", got)
	}
}

// The fair-play test (#8587): a view that carries an opponent's hidden
// cards (its unseen hand, its library) gives the same estimate as one that
// doesn't.
func TestOneDrawLoopReadsNoHiddenCard(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	b := seatB.String()
	bond := loopEnchantment("bond", b, bondRow)
	blood := loopEnchantment("blood", b, bloodRow)
	vito := loopEnchantment("vito", b, bondRow)

	clean := oneDrawBoard(t, p, loopSeat{hand: blankHand(5), handCount: 5, libCount: 60}, bond)
	leaky := oneDrawBoard(t, p, loopSeat{
		hand:      append(blankHand(3), hiddenCard(blood), hiddenCard(loopEnchantment("blood2", b, bloodRow))),
		handCount: 5,
		library:   []protocol.CardView{hiddenCard(blood), blood, vito},
		libCount:  60,
	}, bond)
	for _, drain := range []bool{false, true} {
		if c, l := clean.oneDrawLoopChance(b, drain), leaky.oneDrawLoopChance(b, drain); c != l {
			t.Errorf("drain=%v: hidden hand and library cards moved the chance from %.4f to %.4f", drain, c, l)
		}
	}
	if c, l := clean.threatRemovalValue(cfg, clean.bf["bond"], 1), leaky.threatRemovalValue(cfg, leaky.bf["bond"], 1); c != l {
		t.Errorf("hidden cards moved the lone Bond's price from %.2f to %.2f", c, l)
	}
	// An empty library carried as cards, not as a count, reads as unseen.
	emptyLib := oneDrawBoard(t, p, loopSeat{hand: blankHand(5), handCount: 5, library: []protocol.CardView{blood}, libCount: 60}, bond)
	if c, l := clean.oneDrawLoopChance(b, false), emptyLib.oneDrawLoopChance(b, false); c != l {
		t.Errorf("a library card carried in the view moved the chance from %.4f to %.4f", c, l)
	}
}
