package heuristic

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_draw_lethal_internal_test.go pins Config.OneDrawFromLethal (#8587,
// ADR 0247 §3): an opponent's next swing at the bot, lethal now or one
// card short, priced from public information only.

// odlSeat is how a test dresses seat B, whose creatures swing at the bot.
type odlSeat struct {
	hand      []protocol.CardView
	handCount int
	library   []protocol.CardView
	libCount  int
	commander *protocol.CardView
}

func odlBoard(t *testing.T, p *Policy, life int, b odlSeat, bf ...protocol.CardView) *state {
	t.Helper()
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	for i, id := range []uuid.UUID{seatA, seatB, seatC} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: 40,
			Hand: protocol.ZoneView{Kind: "hand", Count: 5}, Library: protocol.ZoneView{Kind: "library", Count: 60}})
	}
	v.Seats[0].Life = life
	s := &v.Seats[1]
	s.Hand = protocol.ZoneView{Kind: "hand", Count: b.handCount, Cards: b.hand}
	s.Library = protocol.ZoneView{Kind: "library", Count: b.libCount, Cards: b.library}
	if b.commander != nil {
		s.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{*b.commander}}
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: bf}
	return p.newState(aiseat.Input{View: v, Seat: seatA})
}

func odlCreature(id string, seat uuid.UUID, power, toughness int) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: id, Owner: seat.String(), Controller: seat.String(),
		TypeLine: "Creature — Beast", Power: power, Toughness: toughness, KnownByYou: true}
}

func odlUnseen(n int) []protocol.CardView {
	out := make([]protocol.CardView, n)
	for i := range out {
		out[i] = protocol.CardView{InstanceID: uuid.NewString()}
	}
	return out
}

func odlCommander(seat uuid.UUID, colours ...string) *protocol.CardView {
	return &protocol.CardView{InstanceID: "odl-cmdr", Name: "cmdr", Owner: seat.String(), Controller: seat.String(),
		TypeLine: "Legendary Creature", IsCommander: true, Colors: colours, KnownByYou: true}
}

// odlBolt is a burn spell in seat B's hand: 3 damage to any target.
func odlBolt(id string, known bool) protocol.CardView {
	tg := []protocol.TargetPurposeView{{Damage: 3}}
	return protocol.CardView{InstanceID: id, Name: "Lightning Bolt", Owner: seatB.String(), Controller: seatB.String(),
		TypeLine: "Instant", ManaCost: "{R}", KnownByYou: known, Purpose: &protocol.PurposeView{Targets: &tg}}
}

func TestOneDrawLethalPricesASwingOneCardShort(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	// The bot at 10 has no blockers; seat B swings 4 + 3 = 7, 3 short.
	beast := odlCreature("beast", seatB, 4, 4)
	bear := odlCreature("bear", seatB, 3, 3)
	red := odlSeat{hand: odlUnseen(5), handCount: 5, libCount: 60, commander: odlCommander(seatB, "R")}
	st := odlBoard(t, p, 10, red, beast, bear)
	want := 1 - math.Pow(1-oneDrawReachRG, 6)
	if got, _ := st.oneDrawLethalChance(seatB.String(), 3, 2); math.Abs(got-want) > 1e-9 {
		t.Errorf("red seat, hand 5: chance %.4f, want %.4f", got, want)
	}
	floor := want / cfg.OneDrawLethalShare * cfg.LethalClockFloor
	if got := st.oneDrawLethalFloor(cfg, st.bf["beast"]); math.Abs(got-floor) > 1e-9 {
		t.Errorf("the 4/4: floor %.4f, want %.4f", got, floor)
	}
	if got := st.threatRemovalValue(cfg, st.bf["beast"], 1); got < floor {
		t.Errorf("the 4/4's removal priced %.2f, under its floor %.2f", got, floor)
	}
	// Without the 3/3 the swing is 4, 6 short: one card no longer
	// finishes the bot, so the 3/3 is priced too.
	if got := st.oneDrawLethalFloor(cfg, st.bf["bear"]); math.Abs(got-floor) > 1e-9 {
		t.Errorf("the 3/3: floor %.4f, want %.4f", got, floor)
	}

	white := red
	white.commander = odlCommander(seatB, "W")
	wst := odlBoard(t, p, 10, white, beast, bear)
	if got, w := wst.oneDrawLethalFloor(cfg, wst.bf["beast"]), (1-math.Pow(1-oneDrawReachOther, 6))/cfg.OneDrawLethalShare*cfg.LethalClockFloor; math.Abs(got-w) > 1e-9 {
		t.Errorf("a white seat: floor %.4f, want %.4f", got, w)
	}

	// Four short: no unseen card is taken to cover it.
	far := odlBoard(t, p, 11, red, beast, bear)
	if got := far.oneDrawLethalFloor(cfg, far.bf["beast"]); got != 0 {
		t.Errorf("4 short: floor %.2f, want 0", got)
	}
	// With the bot's 5/5 home, the 4/4 is blocked: the swing is 3.
	wall := odlBoard(t, p, 10, red, beast, bear, odlCreature("wall", seatA, 5, 5))
	if got := wall.oneDrawLethalFloor(cfg, wall.bf["beast"]); got != 0 {
		t.Errorf("a blocker home: floor %.2f, want 0", got)
	}
	// Switch off, and the baseline, read nothing.
	off := cfg
	off.OneDrawFromLethal = false
	if got := st.oneDrawLethalFloor(off, st.bf["beast"]); got != 0 {
		t.Errorf("switch off: floor %.2f, want 0", got)
	}
	if got := st.oneDrawLethalFloor(BaselineConfig(), st.bf["beast"]); got != 0 {
		t.Errorf("baseline: floor %.2f, want 0", got)
	}
	// The bot's own creature is never priced.
	mine := odlBoard(t, p, 10, red, beast, bear, odlCreature("mine", seatA, 1, 1))
	if got := mine.oneDrawLethalFloor(cfg, mine.bf["mine"]); got != 0 {
		t.Errorf("the bot's own creature: floor %.2f, want 0", got)
	}
}

func TestOneDrawLethalPricesASwingLethalNow(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	beast := odlCreature("beast", seatB, 4, 4)
	bear := odlCreature("bear", seatB, 3, 3)
	seat := odlSeat{hand: odlUnseen(5), handCount: 5, libCount: 60}
	// At 7 the swing is lethal; without the 4/4 it is 3, 4 short.
	st := odlBoard(t, p, 7, seat, beast, bear)
	if got := st.oneDrawLethalFloor(cfg, st.bf["beast"]); got != cfg.LethalClockFloor {
		t.Errorf("lethal now: floor %.2f, want %.2f", got, cfg.LethalClockFloor)
	}
	// At 3 the 4/4 alone kills the bot: removing the 3/3 saves nothing.
	dead := odlBoard(t, p, 3, seat, beast, bear)
	if got := dead.oneDrawLethalFloor(cfg, dead.bf["bear"]); got != 0 {
		t.Errorf("lethal without it: floor %.2f, want 0", got)
	}
}

func TestOneDrawLethalReadsASeenCardInHand(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	beast := odlCreature("beast", seatB, 4, 4)
	bear := odlCreature("bear", seatB, 3, 3)
	// A seen Bolt covers 3 short at the known share, under a white
	// commander that would otherwise read the low base rate.
	seen := odlSeat{hand: append(odlUnseen(4), odlBolt("bolt", true)), handCount: 5, libCount: 60, commander: odlCommander(seatB, "W")}
	st := odlBoard(t, p, 10, seen, beast, bear)
	if got := st.oneDrawLethalFloor(cfg, st.bf["beast"]); got != cfg.LethalClockFloor {
		t.Errorf("a seen Bolt, 3 short: floor %.2f, want %.2f", got, cfg.LethalClockFloor)
	}
	// A seen pump spell: +5 on one attacker covers 5 short.
	tg := []protocol.TargetPurposeView{{Pump: &protocol.PumpView{Power: 5, Toughness: 5}, UntilEndOfTurn: "benefit"}}
	pump := protocol.CardView{InstanceID: "pump", Name: "Might of Old Krosa", Owner: seatB.String(), Controller: seatB.String(),
		TypeLine: "Instant", KnownByYou: true, Purpose: &protocol.PurposeView{Targets: &tg}}
	big := odlSeat{hand: append(odlUnseen(4), pump), handCount: 5, libCount: 60}
	st = odlBoard(t, p, 12, big, beast, bear)
	if got := st.oneDrawLethalFloor(cfg, st.bf["beast"]); got != cfg.LethalClockFloor {
		t.Errorf("a seen +5 pump, 5 short: floor %.2f, want %.2f", got, cfg.LethalClockFloor)
	}
	// Without the 3/3 the swing is 4, 8 short: past the pump's 5.
	if got := st.oneDrawLethalFloor(cfg, st.bf["bear"]); got != cfg.LethalClockFloor {
		t.Errorf("a seen +5 pump, the 3/3: floor %.2f, want %.2f", got, cfg.LethalClockFloor)
	}
}

// The fair-play test (#8587): a view that carries an opponent's hidden
// cards (its unseen hand, its library) gives the same estimate as one that
// doesn't.
func TestOneDrawLethalReadsNoHiddenCard(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	beast := odlCreature("beast", seatB, 4, 4)
	bear := odlCreature("bear", seatB, 3, 3)
	white := odlCommander(seatB, "W")
	for _, life := range []int{9, 10, 12} {
		clean := odlBoard(t, p, life, odlSeat{hand: odlUnseen(5), handCount: 5, libCount: 60, commander: white}, beast, bear)
		leaky := odlBoard(t, p, life, odlSeat{
			hand:      append(odlUnseen(3), odlBolt("h1", false), odlBolt("h2", false)),
			handCount: 5,
			library:   []protocol.CardView{odlBolt("l1", false), odlBolt("l2", true)},
			libCount:  60,
			commander: white,
		}, beast, bear)
		for gap := 1; gap <= 6; gap++ {
			c, _ := clean.oneDrawLethalChance(seatB.String(), gap, 2)
			l, _ := leaky.oneDrawLethalChance(seatB.String(), gap, 2)
			if c != l {
				t.Errorf("life %d gap %d: hidden hand and library cards moved the chance from %.4f to %.4f", life, gap, c, l)
			}
		}
		for _, id := range []string{"beast", "bear"} {
			if c, l := clean.threatRemovalValue(cfg, clean.bf[id], 1), leaky.threatRemovalValue(cfg, leaky.bf[id], 1); c != l {
				t.Errorf("life %d: hidden cards moved the %s's price from %.2f to %.2f", life, id, c, l)
			}
		}
	}
}
