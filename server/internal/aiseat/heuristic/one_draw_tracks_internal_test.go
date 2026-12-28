package heuristic

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_draw_tracks_internal_test.go pins Config.OneDrawFromTrackLethal
// (#8923): an opposing commander or infect swing one pump from killing the
// bot by commander damage or poison, priced from public information only.

func odtBoard(t *testing.T, p *Policy, cmdrDamage map[string]int, poison int, b odlSeat, bf ...protocol.CardView) *state {
	t.Helper()
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	for i, id := range []uuid.UUID{seatA, seatB, seatC} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: 40,
			Hand: protocol.ZoneView{Kind: "hand", Count: 5}, Library: protocol.ZoneView{Kind: "library", Count: 60}})
	}
	v.Seats[0].CommanderDamage = cmdrDamage
	v.Seats[0].Poison = poison
	s := &v.Seats[1]
	s.Hand = protocol.ZoneView{Kind: "hand", Count: b.handCount, Cards: b.hand}
	s.Library = protocol.ZoneView{Kind: "library", Count: b.libCount, Cards: b.library}
	if b.commander != nil {
		s.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{*b.commander}}
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: bf}
	return p.newState(aiseat.Input{View: v, Seat: seatA})
}

// odtCommander is seat B's commander on the battlefield, green unless
// colours say otherwise.
func odtCommander(id string, power int, colours ...string) protocol.CardView {
	c := odlCreature(id, seatB, power, power)
	c.TypeLine = "Legendary Creature — Elf"
	c.IsCommander = true
	if len(colours) == 0 {
		colours = []string{"G"}
	}
	c.Colors = colours
	return c
}

func odtInfect(id string, power int) protocol.CardView {
	c := odlCreature(id, seatB, power, power)
	c.Abilities = []string{"Infect"}
	return c
}

// odtGrowth is Giant Growth in seat B's hand: +3/+3 to one creature.
func odtGrowth(id string, known bool) protocol.CardView {
	tg := []protocol.TargetPurposeView{{Pump: &protocol.PumpView{Power: 3, Toughness: 3}}}
	return protocol.CardView{InstanceID: id, Name: "Giant Growth", Owner: seatB.String(), Controller: seatB.String(),
		TypeLine: "Instant", ManaCost: "{G}", KnownByYou: known, Purpose: &protocol.PurposeView{Targets: &tg}}
}

func TestOneDrawTrackPricesACommanderOnePumpShort(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	seat := odlSeat{hand: odlUnseen(5), handCount: 5, libCount: 60}
	elf := odtCommander("elf", 3)
	// 17 commander damage and a 3-power hit: 1 short of 21.
	st := odtBoard(t, p, map[string]int{"elf": 17}, 0, seat, elf)
	want := (1 - math.Pow(1-oneDrawPumpG, 6)) / cfg.OneDrawLethalShare * cfg.LethalClockFloor
	if got := st.oneDrawTrackFloor(cfg, st.bf["elf"]); math.Abs(got-want) > 1e-9 {
		t.Errorf("1 short, unseen hand: floor %.4f, want %.4f", got, want)
	}
	if got := st.threatRemovalValue(cfg, st.bf["elf"], 1); got < want {
		t.Errorf("removal priced %.2f, under its floor %.2f", got, want)
	}
	// Life track alone (look6's switch) does not see it: the bot is at 40.
	if got := st.oneDrawLethalFloor(cfg, st.bf["elf"]); got != 0 {
		t.Errorf("the life track priced the commander %.2f; the test no longer isolates the commander track", got)
	}
	// A white commander draws pumps at the lower rate.
	white := odtBoard(t, p, map[string]int{"wht": 17}, 0, seat, odtCommander("wht", 3, "W"))
	if got, w := white.oneDrawTrackFloor(cfg, white.bf["wht"]), (1-math.Pow(1-oneDrawPumpOther, 6))/cfg.OneDrawLethalShare*cfg.LethalClockFloor; math.Abs(got-w) > 1e-9 {
		t.Errorf("a white commander: floor %.4f, want %.4f", got, w)
	}
	// A seen Giant Growth covers it: counterKnownShare.
	seen := odlSeat{hand: append([]protocol.CardView{odtGrowth("gg", true)}, odlUnseen(4)...), handCount: 5, libCount: 60}
	ss := odtBoard(t, p, map[string]int{"elf": 17}, 0, seen, elf)
	if got, w := ss.oneDrawTrackFloor(cfg, ss.bf["elf"]), min(1, counterKnownShare/cfg.OneDrawLethalShare)*cfg.LethalClockFloor; math.Abs(got-w) > 1e-9 {
		t.Errorf("a seen Giant Growth: floor %.4f, want %.4f", got, w)
	}
	// Met now through the bot's blockers: the full floor.
	now := odtBoard(t, p, map[string]int{"elf": 18}, 0, seat, elf)
	if got := now.oneDrawTrackFloor(cfg, now.bf["elf"]); got != cfg.LethalClockFloor {
		t.Errorf("met now: floor %.2f, want %.2f", got, cfg.LethalClockFloor)
	}
	// Four short: no unseen pump covers it.
	far := odtBoard(t, p, map[string]int{"elf": 14}, 0, seat, elf)
	if got := far.oneDrawTrackFloor(cfg, far.bf["elf"]); got != 0 {
		t.Errorf("4 short: floor %.2f, want 0", got)
	}
	// The bot's 4/4 at home blocks the hit: nothing gets through.
	wall := odtBoard(t, p, map[string]int{"elf": 17}, 0, seat, elf, odlCreature("wall", seatA, 4, 4))
	if got := wall.oneDrawTrackFloor(cfg, wall.bf["elf"]); got != 0 {
		t.Errorf("a blocker home: floor %.2f, want 0", got)
	}
	// Switch off, and the baseline, read nothing.
	off := cfg
	off.OneDrawFromTrackLethal = false
	if got := st.oneDrawTrackFloor(off, st.bf["elf"]); got != 0 {
		t.Errorf("switch off: floor %.2f, want 0", got)
	}
	if got := st.oneDrawTrackFloor(BaselineConfig(), st.bf["elf"]); got != 0 {
		t.Errorf("baseline: floor %.2f, want 0", got)
	}
	// A non-commander creature is not on the commander track.
	plain := odlCreature("plain", seatB, 3, 3)
	pl := odtBoard(t, p, map[string]int{"plain": 17}, 0, seat, plain)
	if got := pl.oneDrawTrackFloor(cfg, pl.bf["plain"]); got != 0 {
		t.Errorf("a non-commander: floor %.2f, want 0", got)
	}
}

func TestOneDrawTrackPricesPoison(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	seat := odlSeat{hand: odlUnseen(5), handCount: 5, libCount: 60, commander: odlCommander(seatB, "G")}
	rat := odtInfect("rat", 2)
	bear := odlCreature("bear", seatB, 2, 2)
	// 8 poison and a 2-power infect creature: lethal now.
	st := odtBoard(t, p, nil, 8, seat, rat, bear)
	if got := st.oneDrawTrackFloor(cfg, st.bf["rat"]); got != cfg.LethalClockFloor {
		t.Errorf("poison met now: floor %.2f, want %.2f", got, cfg.LethalClockFloor)
	}
	// The plain bear adds no poison.
	if got := st.oneDrawTrackFloor(cfg, st.bf["bear"]); got != 0 {
		t.Errorf("a creature with no infect: floor %.2f, want 0", got)
	}
	// 6 poison: 2 short, one pump.
	short := odtBoard(t, p, nil, 6, seat, rat)
	want := (1 - math.Pow(1-oneDrawPumpG, 6)) / cfg.OneDrawLethalShare * cfg.LethalClockFloor
	if got := short.oneDrawTrackFloor(cfg, short.bf["rat"]); math.Abs(got-want) > 1e-9 {
		t.Errorf("poison 2 short: floor %.4f, want %.4f", got, want)
	}
	// 3 poison: 5 short.
	far := odtBoard(t, p, nil, 3, seat, rat)
	if got := far.oneDrawTrackFloor(cfg, far.bf["rat"]); got != 0 {
		t.Errorf("poison 5 short: floor %.2f, want 0", got)
	}
	// Two infect creatures that each put it there alone: removing one
	// saves nothing.
	two := odtBoard(t, p, nil, 8, seat, rat, odtInfect("rat2", 2))
	if got := two.oneDrawTrackFloor(cfg, two.bf["rat"]); got != 0 {
		t.Errorf("lethal without it too: floor %.2f, want 0", got)
	}
}

// TestOneDrawTrackReadsNoHiddenCard: pumps in seat B's unseen hand, with
// their purposes carried, and in its library, leave every price unchanged.
func TestOneDrawTrackReadsNoHiddenCard(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	elf := odtCommander("elf", 3)
	rat := odtInfect("rat", 2)
	clean := odlSeat{hand: odlUnseen(5), handCount: 5, libCount: 60}
	leaky := odlSeat{
		hand:      append([]protocol.CardView{odtGrowth("gg1", false), odtGrowth("gg2", false)}, odlUnseen(3)...),
		handCount: 5, libCount: 60,
		library: []protocol.CardView{odtGrowth("gg3", false), odtGrowth("gg4", true)},
	}
	for _, dmg := range []int{14, 15, 16, 17, 18} {
		for _, poison := range []int{4, 5, 6, 7, 8} {
			a := odtBoard(t, p, map[string]int{"elf": dmg}, poison, clean, elf, rat)
			b := odtBoard(t, p, map[string]int{"elf": dmg}, poison, leaky, elf, rat)
			for _, id := range []string{"elf", "rat"} {
				if x, y := a.oneDrawTrackFloor(cfg, a.bf[id]), b.oneDrawTrackFloor(cfg, b.bf[id]); x != y {
					t.Errorf("%s at %d commander damage, %d poison: hidden pumps moved the floor %.4f → %.4f", id, dmg, poison, x, y)
				}
			}
			if x, _ := a.oneDrawPumpChance(seatB.String(), 2); x != func() float64 { y, _ := b.oneDrawPumpChance(seatB.String(), 2); return y }() {
				t.Errorf("hidden pumps moved the chance")
			}
		}
	}
}
