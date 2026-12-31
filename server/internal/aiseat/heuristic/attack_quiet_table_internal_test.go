package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// quietSeats is a four-seat table: the bot is seat 1; seat 0 is out, as
// Bot0 is from round 11 of seed 104 (#10432).
var quietSeats = []uuid.UUID{
	uuid.MustParse("00000000-0000-0000-0000-0000000000a0"),
	uuid.MustParse("00000000-0000-0000-0000-0000000000a1"),
	uuid.MustParse("00000000-0000-0000-0000-0000000000a2"),
	uuid.MustParse("00000000-0000-0000-0000-0000000000a3"),
}

// quietTable builds one decision's view at round, its log tail the steps
// of that round's turns from seq on, with an attack declared by each seat
// in attackers on its own turn. The cards go on the battlefield.
func quietTable(p *Policy, round int, seq uint64, life int, attackers []int, cards ...protocol.CardView) *state {
	v := protocol.GameView{ID: "game-10432", Turn: protocol.TurnView{Seq: round * 4, Number: round, ActiveSeat: 1}}
	for i, id := range quietSeats {
		pv := protocol.PlayerView{ID: id.String(), Seat: i, Life: 20}
		if i == 0 {
			pv.Life, pv.Eliminated = 0, true
		}
		if i == 1 {
			pv.Life = life
		}
		v.Seats = append(v.Seats, pv)
	}
	// The tail starts at seq, an entry an earlier decision may have read.
	v.Log = append(v.Log, protocol.LogEvent{Seq: seq, Kind: protocol.LogDraw, Turn: round*4 + 1, Seat: 1})
	seq++
	for seat := 1; seat <= 3; seat++ {
		v.Log = append(v.Log, protocol.LogEvent{Seq: seq, Kind: protocol.LogStep, Turn: round*4 + seat, Round: round, Step: "declare_attackers", Seat: seat})
		seq++
		for _, a := range attackers {
			if a == seat {
				v.Log = append(v.Log, protocol.LogEvent{Seq: seq, Kind: protocol.LogAttack, Turn: round*4 + seat, Seat: seat})
				seq++
			}
		}
	}
	for _, c := range cards {
		seat := quietSeats[2].String()
		if c.Controller == "a" {
			seat = quietSeats[1].String()
		}
		c.Controller, c.Owner = seat, seat
		v.Battlefield.Cards = append(v.Battlefield.Cards, c)
	}
	st := p.newState(aiseat.Input{Seat: quietSeats[1], View: v})
	p.noteQuiet(st)
	return st
}

// lastRead is the Seq of the newest entry p's memo has read (100 before
// the first): the next tail starts there, overlapping the last one.
func lastRead(p *Policy) uint64 {
	if m := p.quietSeen["game-10432/"+quietSeats[1].String()]; m != nil {
		return m.lastSeq
	}
	return 100
}

// #10432: the crack-back charge is eased only once every living
// opponent has gone AttackQuietRounds rounds without an attack, and
// halves for each round past that; an opponent's attack ends it, the
// bot's own doesn't.
func TestQuietTableEasesAfterQuietRounds(t *testing.T) {
	p := New()
	if !p.cfg.AttackQuietTable || p.cfg.AttackQuietRounds != 3 {
		t.Fatalf("AttackQuietTable=%v rounds=%d, want on at 3", p.cfg.AttackQuietTable, p.cfg.AttackQuietRounds)
	}
	step := func(round int, attackers ...int) float64 {
		return p.quietCrackFactor(quietTable(p, round, lastRead(p), 19, attackers))
	}
	// Seat 3 attacks in round 11; nobody does after it.
	want := map[int]float64{11: 1, 12: 1, 13: 1, 14: 0.5, 15: 0.25, 16: 0.125}
	for r := 11; r <= 16; r++ {
		var f float64
		if r == 11 {
			f = step(r, 3)
		} else {
			f = step(r, 1) // the bot's own attack doesn't end the quiet
		}
		if f != want[r] {
			t.Errorf("round %d: factor %v, want %v", r, f, want[r])
		}
	}
	// Seat 2 attacks in round 17: full charge again for three rounds.
	if f := step(17, 2); f != 1 {
		t.Errorf("round 17, seat 2 attacked: factor %v, want 1", f)
	}
	if f := step(20); f != 0.5 {
		t.Errorf("round 20: factor %v, want 0.5", f)
	}
}

// The watch only counts rounds it saw. A tail that no longer holds the
// last entry read starts it again, so an attack that fell out of the log
// isn't read as quiet.
func TestQuietTableRestartsOnALogGap(t *testing.T) {
	p := New()
	quietTable(p, 10, 100, 19, nil)
	if f := p.quietCrackFactor(quietTable(p, 13, lastRead(p), 19, nil)); f != 0.5 {
		t.Fatalf("round 13, watched since 10: factor %v, want 0.5", f)
	}
	// Seq 1000: entries 150–999 were never read.
	if f := p.quietCrackFactor(quietTable(p, 20, 1000, 19, nil)); f != 1 {
		t.Errorf("round 20 after a gap: factor %v, want 1", f)
	}
}

// Not heads up, where race.go breaks the wall, and not at or under
// DangerLife.
func TestQuietTableNeedsTwoOpponentsAndSafeLife(t *testing.T) {
	p := New()
	quietTable(p, 10, 100, 19, nil)
	if f := p.quietCrackFactor(quietTable(p, 15, lastRead(p), p.cfg.Weights.DangerLife, nil)); f != 1 {
		t.Errorf("at DangerLife: factor %v, want 1", f)
	}
	st := quietTable(p, 16, lastRead(p), 19, nil)
	if f := p.quietCrackFactor(st); f >= 1 {
		t.Fatalf("round 16 at 19 life: factor %v, want eased", f)
	}
	for _, o := range st.opps {
		if o.ID == quietSeats[3].String() {
			o.Eliminated = true
		}
	}
	if f := p.quietCrackFactor(st); f != 1 {
		t.Errorf("heads up: factor %v, want 1", f)
	}
	b := BaselineConfig()
	if b.AttackQuietTable {
		t.Errorf("BaselineConfig has AttackQuietTable on")
	}
}

// keepValue's crack-back charge on a flier is the one eased: seed 104's
// Drake, kept home by the opponents' Drake, is charged less once the
// table has been quiet.
func TestQuietTableEasesKeepValue(t *testing.T) {
	cards := []protocol.CardView{
		survivorCard("drake", "a", "Creature — Drake", 3, 3, "flying"),
		survivorCard("bear", "a", "Creature — Bear", 2, 2),
		survivorCard("their-drake", "b", "Creature — Drake", 3, 3, "flying"),
		survivorCard("their-drake2", "b", "Creature — Drake", 3, 3, "flying"),
		survivorCard("their-wurm", "b", "Creature — Wurm", 7, 7),
	}
	p := New()
	st := quietTable(p, 10, 100, 19, nil, cards...)
	atk := &st.view.Battlefield.Cards[0]
	full := p.keepValue(st, homeBlockers(st), atk)
	if full <= 0 {
		t.Fatalf("round 10: keep-home charge %v, want > 0", full)
	}
	st = quietTable(p, 15, lastRead(p), 19, nil, cards...)
	atk = &st.view.Battlefield.Cards[0]
	eased := p.keepValue(st, homeBlockers(st), atk)
	if eased >= full {
		t.Errorf("round 15, quiet since 10: charge %v, want under %v", eased, full)
	}
}
