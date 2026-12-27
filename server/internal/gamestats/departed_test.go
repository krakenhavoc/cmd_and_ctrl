package gamestats

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// departed_test.go is #9021: a seat that is out before the end keeps its
// commanders, deck hash, cast cards and commander damage.

// departure is a three-seat game in four frames: everyone is in, Bo
// leaves (undone, then again), and Ana wins when Cy leaves. Bo cast his
// commander and a bolt, and dealt Cy 7 commander damage.
type departure struct {
	frames []protocol.GameView
	log    []protocol.LogEvent
	idx    fakeIndex
	boDeck string
}

func newDeparture() departure {
	d := departure{idx: fakeIndex{}}
	mine := func(owner, id, name string, opts ...func(*protocol.CardView)) protocol.CardView {
		c := card(id, name, owner, opts...)
		sf := uuid.NewSHA1(uuid.Nil, []byte(name))
		c.ScryfallID = sf.String()
		d.idx[sf] = cards.Card{ID: sf, OracleID: uuid.NewSHA1(sf, []byte("oracle"))}
		return c
	}
	krenko := mine(bo, "bo-cmdr", "Krenko, Mob Boss", commander)
	bolt := mine(bo, "bo-bolt", "Lightning Bolt")
	m1, m2, m3 := mine(bo, "bo-1", "Mountain"), mine(bo, "bo-2", "Mountain"), mine(bo, "bo-3", "Mountain")
	all := map[string]protocol.CardView{}
	for _, c := range []protocol.CardView{krenko, bolt, m1, m2, m3} {
		all[c.InstanceID] = c
	}
	d.boDeck = seatDeckHash(bo, all, d.idx)
	at := func(seq uint64, boOut, cyOut bool) protocol.GameView {
		v := protocol.GameView{
			ID: "g", State: "active", Turn: protocol.TurnView{Seq: 3, ActiveSeat: 0, Step: "precombat_main"},
			Log: []protocol.LogEvent{{Seq: seq}},
			Seats: []protocol.PlayerView{
				{ID: ana, Seat: 0, Life: 40, CommanderDamage: map[string]int{},
					Command: zone(mine(ana, "ana-cmdr", "Atraxa, Praetors' Voice", commander))},
				{ID: bo, Seat: 1, Life: 40, Eliminated: boOut, CommanderDamage: map[string]int{}},
				{ID: cy, Seat: 2, Life: 40, Eliminated: cyOut, CommanderDamage: map[string]int{"bo-cmdr": 7},
					Command: zone(mine(cy, "cy-cmdr", "Tymna the Weaver", commander))},
			},
		}
		if cyOut {
			v.State = "ended"
		}
		if !boOut {
			v.Battlefield = zone(m1, krenko)
			v.Stack = zone(m2)
			v.Seats[1].Graveyard = zone(bolt)
			v.Seats[1].Library = zone(m3)
		}
		return v
	}
	d.frames = []protocol.GameView{at(9, false, false), at(10, true, false), at(9, false, false), at(10, true, false), at(12, true, true)}
	d.log = []protocol.LogEvent{
		{Seq: 1, Kind: protocol.LogStep, Turn: 1, Step: "upkeep", Seat: protocol.NoSeat},
		{Seq: 2, Kind: protocol.LogCast, Turn: 2, Seat: 1, CardID: "bo-cmdr"},
		{Seq: 3, Kind: protocol.LogCast, Turn: 3, Seat: 1, CardID: "bo-bolt"},
		{Seq: 10, Kind: protocol.LogEliminated, Turn: 3, Seat: 1, Amount: 1, Cause: "concede"},
		{Seq: 12, Kind: protocol.LogEliminated, Turn: 3, Seat: 2, Amount: 1, Cause: "concede"},
	}
	return d
}

func (d departure) input(frames Frames) Input {
	return Input{View: d.frames[len(d.frames)-1], Log: d.log, Outcome: "win", WinnerSeat: seatPtr(0), Frames: frames, Cards: d.idx}
}

func (d departure) whole() Frames {
	return func(yield func(*protocol.GameView) bool) bool {
		for i := range d.frames {
			if !yield(&d.frames[i]) {
				return false
			}
		}
		return true
	}
}

func (d departure) replay(t *testing.T) Frames {
	t.Helper()
	var b bytes.Buffer
	for _, f := range d.frames {
		if err := json.NewEncoder(&b).Encode(protocol.SnapshotPayload{Game: f}); err != nil {
			t.Fatal(err)
		}
	}
	return ReplayFrames(&b, "g")
}

func TestASeatOutEarlyKeepsItsCards(t *testing.T) {
	d := newDeparture()
	g := Compute(d.input(d.replay(t)))
	if !g.FramesComplete {
		t.Fatal("the replay did not read whole")
	}
	b := g.Seats[1]
	if !reflect.DeepEqual(b.Commanders, []string{"Krenko, Mob Boss"}) {
		t.Errorf("commanders = %v", b.Commanders)
	}
	if b.DeckHash == "" || b.DeckHash != d.boDeck {
		t.Errorf("deck hash = %q, want the whole deck's, %q", b.DeckHash, d.boDeck)
	}
	if len(b.Cards) != 2 || b.Cards[0].Name != "Krenko, Mob Boss" || b.Cards[1].Name != "Lightning Bolt" {
		t.Errorf("cast cards = %+v", b.Cards)
	}
	if b.CommanderFirstCastTurn == nil || *b.CommanderFirstCastTurn != 2 {
		t.Errorf("first commander cast = %v, want turn 2", b.CommanderFirstCastTurn)
	}
	if b.CommanderDamageDealt != 7 || b.Targets[1].TargetSeat != 2 || b.Targets[1].CommanderDamage != 7 {
		t.Errorf("commander damage dealt = %d, targets %+v; want 7 to seat 2", b.CommanderDamageDealt, b.Targets)
	}

	// Decoding every frame whole gives the same record, so the lean
	// decode leaves nothing out of a departure.
	if full := Compute(d.input(d.whole())); !reflect.DeepEqual(full, g) {
		t.Errorf("the lean and the whole decode disagree:\n lean %+v\n full %+v", g.Seats, full.Seats)
	}
}

// A deck read only in part has no hash: it would name another deck.
func TestAPartlySeenDeckHasNoHash(t *testing.T) {
	d := newDeparture()
	for i := range d.frames {
		if lib := &d.frames[i].Seats[1].Library; lib.Count > 0 {
			lib.Count++ // one card the frame does not list
		}
	}
	b := Compute(d.input(d.replay(t))).Seats[1]
	if b.DeckHash != "" {
		t.Errorf("deck hash = %q from a partial library, want none", b.DeckHash)
	}
	if len(b.Commanders) != 1 || len(b.Cards) != 2 {
		t.Errorf("commanders %v, cards %+v: the names it did see are still good", b.Commanders, b.Cards)
	}
}

// With no replay the final board still names the commanders.
func TestASeatOutEarlyWithNoReplay(t *testing.T) {
	d := newDeparture()
	in := d.input(nil)
	in.View.Seats[1].FinalBoard = &protocol.FinalBoardView{Commanders: []string{"Krenko, Mob Boss"}}
	b := Compute(in).Seats[1]
	if !reflect.DeepEqual(b.Commanders, []string{"Krenko, Mob Boss"}) || b.DeckHash != "" {
		t.Errorf("commanders %v, deck hash %q; want the final board's commander and no hash", b.Commanders, b.DeckHash)
	}
}

// The seats still holding their cards at the end are read there, whatever
// the frames say.
func TestASeatInTheFinalViewKeepsItsHash(t *testing.T) {
	d := newDeparture()
	with, without := Compute(d.input(d.replay(t))), Compute(d.input(nil))
	for _, i := range []int{0, 2} {
		if with.Seats[i].DeckHash == "" || with.Seats[i].DeckHash != without.Seats[i].DeckHash {
			t.Errorf("seat %d: hash %q with frames, %q without", i, with.Seats[i].DeckHash, without.Seats[i].DeckHash)
		}
	}
}

func TestRecomputedKeepsWhatOnlyTheLiveLogHad(t *testing.T) {
	d := newDeparture()
	rec := Compute(d.input(d.replay(t)))
	rec.Source, rec.LogComplete = SourceReplay, true

	old := Compute(d.input(nil)) // version 2: Bo's names are missing
	old.Source, old.LogComplete, old.Version = SourceLive, true, 2
	old.WinKind, old.ComboRule, old.Seats[2].OutKind = KindCombo, ComboLoop, KindCombo
	old.Seats[0].DeckHash = "kept"

	rec.Seats[0].DeckHash = ""
	got := Recomputed(old, rec)
	if got.WinKind != KindCombo || got.ComboRule != ComboLoop || got.Seats[2].OutKind != KindCombo {
		t.Errorf("the loop breaker's combo was lost: %q %q %q", got.WinKind, got.ComboRule, got.Seats[2].OutKind)
	}
	if got.Seats[0].DeckHash != "kept" || got.Seats[1].DeckHash != d.boDeck {
		t.Errorf("deck hashes %q, %q", got.Seats[0].DeckHash, got.Seats[1].DeckHash)
	}

	// A replay whose log has a hole does not lower the live counts.
	rec.LogComplete, rec.Seats[1].SpellsCast, rec.Seats[0].LifeGained = false, 0, 0
	old.Seats[0].LifeGained = 300
	got = Recomputed(old, rec)
	if got.Version != Version || !got.LogComplete || got.Seats[1].SpellsCast != 2 || got.Seats[0].LifeGained != 300 {
		t.Errorf("counts were taken from a log with a hole: %+v", got)
	}
	if b := got.Seats[1]; len(b.Commanders) != 1 || len(b.Cards) != 2 || b.DeckHash != d.boDeck || b.CommanderDamageDealt != 7 {
		t.Errorf("the seat out early was not repaired: %+v", b)
	}
}
