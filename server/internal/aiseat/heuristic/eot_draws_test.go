package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// eot_draws_test.go is #6593's Config.HoldDrawsForEndStep (eot_draws.go).

func noEOTDraws() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldDrawsForEndStep = false
	return heuristic.NewWithConfig(c)
}

// redFactOrFiction is Fact or Fiction paid with the test's Mountains.
func redFactOrFiction(id string) protocol.CardView {
	c := factOrFiction(id)
	c.ManaCost = "{3}{R}"
	return c
}

func landPlayed(n int) seatOpt {
	return func(p *protocol.PlayerView) { p.LandDropsPerTurn, p.LandsPlayedThisTurn = 1, n }
}

// eotTable is seat 0 with Fact or Fiction in hand and `lands` untapped
// Mountains, in seat `active`'s `step`, against three opponents with
// cards in hand.
func eotTable(t *testing.T, lands, active int, step string, opts ...seatOpt) aiseat.Input {
	t.Helper()
	fof := redFactOrFiction(cardID(20))
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, append([]seatOpt{withHand(fof)}, opts...)...),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(lands, 0, 100)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, fof.InstanceID, "Cast Fact or Fiction"))
}

// Four lands, the land drop made, and Fact or Fiction the only thing to
// cast: it taps the bot out, so it waits for the end step before its
// turn, where the cards arrive just as soon.
func TestDrawInstantThatTapsOutWaitsForTheEndStep(t *testing.T) {
	in := eotTable(t, 4, 0, "precombat_main", landPlayed(1))
	if got := chose(t, in, decide(t, noEOTDraws(), in)); got != "Cast Fact or Fiction" {
		t.Fatalf("without the hold the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
		t.Errorf("chose %q (%q), want a pass that holds Fact or Fiction", got, d.Reason)
	}
	// The second main phase holds it too.
	in.View.Turn.Step = "postcombat_main"
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("postcombat main: chose %q, want the hold", got)
	}
}

// With two mana left after it, the cards it finds can be cast this turn.
func TestDrawInstantWithManaLeftIsCastNow(t *testing.T) {
	in := eotTable(t, 6, 0, "precombat_main", landPlayed(1))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fact or Fiction" {
		t.Errorf("chose %q, want Fact or Fiction with mana left for what it finds", got)
	}
}

// With the land drop open and no land in hand, a card drawn now may be
// this turn's land.
func TestDrawInstantIsCastNowWhenItMayFindTheLandDrop(t *testing.T) {
	in := eotTable(t, 4, 0, "precombat_main", landPlayed(0))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fact or Fiction" {
		t.Errorf("chose %q, want Fact or Fiction, which may find the land drop", got)
	}
}

// A land in hand makes the drop anyway, so the draw still waits.
func TestDrawInstantWaitsWhenALandInHandMakesTheDrop(t *testing.T) {
	in := eotTable(t, 4, 0, "precombat_main", landPlayed(0))
	mtn := land(cardID(30), 0)
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, mtn)
	in.View.Seats[0].Hand.Count++
	in.Moves = append(in.Moves, landMove(t, 0, mtn.InstanceID))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Cast Fact or Fiction" {
		t.Errorf("chose %q, want the land drop or a hold", got)
	}
}

// pullX is Pull from Tomorrow cast for x, red.
func pullX(t *testing.T, id string, x int) legal.Move {
	return legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Cast Pull from Tomorrow", Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x})}
}

// pullTable is seat 0 with Pull from Tomorrow ({X}{R}{R}) and seven
// lands, in seat `active`'s `step`.
func pullTable(t *testing.T, active int, step string) aiseat.Input {
	t.Helper()
	pull := pullFromTomorrow(cardID(20))
	pull.ManaCost = "{X}{R}{R}"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(pull)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(7, 0, 100)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), pullX(t, pull.InstanceID, 5))
}

// In an opponent's main phase, Pull from Tomorrow for five clears the
// instant bar, but casting it there gives up the open mana for the rest
// of the turn cycle: it waits for the end step before the bot's turn.
func TestDrawInstantWaitsThroughAnOpponentsTurn(t *testing.T) {
	in := pullTable(t, 1, "precombat_main")
	if got := chose(t, in, decide(t, noEOTDraws(), in)); got != "Cast Pull from Tomorrow" {
		t.Fatalf("without the hold the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
		t.Errorf("chose %q (%q), want the draw held for the end step", got, d.Reason)
	}
}

// The end step before the bot's turn (seat 3's, seat 0 next) casts it.
func TestDrawInstantIsCastInTheEndStepBeforeMyTurn(t *testing.T) {
	in := pullTable(t, 3, "end")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Pull from Tomorrow" {
		t.Errorf("chose %q, want Pull from Tomorrow in the end step before the bot's turn", got)
	}
	in = eotTable(t, 4, 3, "end")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fact or Fiction" {
		t.Errorf("chose %q, want Fact or Fiction in the end step before the bot's turn", got)
	}
}

// An opponent's spell on the stack is no reason to draw: the draw
// answers nothing, and the mana may still go to something that does.
func TestDrawInstantIsHeldWithAnOpponentsSpellOnTheStack(t *testing.T) {
	in := pullTable(t, 1, "precombat_main")
	bear := creature(cardID(40), 1, "Bear", 2, 2)
	in.View.Stack = protocol.ZoneView{Kind: "stack", Count: 1, Cards: []protocol.CardView{bear}}
	in.View.StackItems = []protocol.StackItemView{{ID: "item-bear", Kind: "spell", Controller: seatID(1).String(), SourceCardID: bear.InstanceID}}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want the draw held with an opponent's spell on the stack", got)
	}
}

// Pull from Tomorrow for X=0 draws nothing and discards a card: the spell
// floor no longer lifts it above passing, so the end step before the
// bot's turn does not cast it with two lands.
func TestPullFromTomorrowForNothingIsNotCast(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	p := pullFromTomorrow(cardID(1))
	if v := drawRank(t, cfg, p, 0, 3); v >= 0 {
		t.Errorf("X=0 priced %.2f, want below passing", v)
	}
	in := pullTable(t, 3, "end")
	in.View.Battlefield.Cards = manaLands(2, 0, 100)
	in.Moves[1] = pullX(t, cardID(20), 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want no Pull from Tomorrow for X=0", got)
	}
}

func TestBaselineDoesNotHoldDrawsForTheEndStep(t *testing.T) {
	if heuristic.BaselineConfig().HoldDrawsForEndStep {
		t.Error("BaselineConfig holds draws for the end step; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().HoldDrawsForEndStep {
		t.Error("DefaultConfig does not hold draws for the end step (#6593)")
	}
}

// digTable is seat 0 with Dig Through Time (an instant that takes two
// chosen cards of seven: a declared Tutors 2) and eight Mountains, in
// seat `active`'s `step`. delve, when set, casts it delving three
// graveyard cards for {3}{R}{R}.
func digTable(t *testing.T, active int, step string, delve bool) aiseat.Input {
	t.Helper()
	dig := sorcery(cardID(20), 0, "Dig Through Time", "{6}{R}{R}", &protocol.PurposeView{Tutors: 2, Answers: &[]string{"value"}})
	dig.TypeLine = "Instant"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(dig)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(8, 0, 100)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	m := castMove(t, 0, dig.InstanceID, "Cast Dig Through Time")
	if delve {
		m.Label = "Cast Dig Through Time delving 3"
		m.Params = mustJSON(t, map[string]any{"instance_id": dig.InstanceID, "from_zone": "hand",
			"delve_ids": []string{cardID(50), cardID(51), cardID(52)}})
		m.Cost = &legal.MoveCost{Mana: "{3}{R}{R}"}
		// Delve's three graveyard cards are lands, which nothing else uses.
		for i := range 3 {
			gy := land(cardID(50+i), 0)
			v.Seats[0].Graveyard.Cards = append(v.Seats[0].Graveyard.Cards, gy)
			v.Seats[0].Graveyard.Count++
		}
	}
	return input(0, v, passMove(0), m)
}

// #6593 round 13: card selection (a declared Tutors, delve paid or not)
// waits through an opponent's turn for the end step before the bot's,
// as a draw does.
func TestSelectionInstantWaitsForTheEndStepBeforeMyTurn(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.HoldSelectionForEndStep = false
	for _, delve := range []bool{false, true} {
		in := digTable(t, 1, "precombat_main", delve)
		want := in.Moves[1].Label
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != want {
			t.Fatalf("delve %v: without the hold the heuristic chose %q (%s): the test shows nothing", delve, got, decide(t, heuristic.NewWithConfig(off), in).Reason)
		}
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
			t.Errorf("delve %v: chose %q (%q), want Dig Through Time held for the end step", delve, got, d.Reason)
		}
		in = digTable(t, 3, "end", delve)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
			t.Errorf("delve %v: chose %q in the end step before my turn, want %q", delve, got, want)
		}
	}
}

// In the bot's own main phase, the only cast and tapping it out, the
// selection spell waits too.
func TestSelectionInstantThatTapsOutWaitsInMyMainPhase(t *testing.T) {
	in := digTable(t, 0, "precombat_main", false)
	in.View.Seats[0].LandDropsPerTurn, in.View.Seats[0].LandsPlayedThisTurn = 1, 1
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
		t.Errorf("chose %q (%q), want Dig Through Time held for the end step", got, d.Reason)
	}
}

func TestSelectionSwitchesAreOnOnlyInDefaultConfig(t *testing.T) {
	if d := heuristic.DefaultConfig(); !d.HoldSelectionForEndStep || !d.PricePileHalf {
		t.Error("DefaultConfig does not hold selection for the end step or price the pile at half; want both on")
	}
	if b := heuristic.BaselineConfig(); b.HoldSelectionForEndStep || b.PricePileHalf {
		t.Error("BaselineConfig holds selection or prices the pile at half; want both off")
	}
}

// pullLadderTable is seat 0 in its own main phase with `lands` Mountains,
// the land drop made, Pull from Tomorrow ({X}{R}{R}) offered at the
// largest X the lands pay, as the enumerator offers it, and `others` in
// hand, each offered as a cast.
func pullLadderTable(t *testing.T, lands int, others ...protocol.CardView) aiseat.Input {
	t.Helper()
	pull := pullFromTomorrow(cardID(20))
	pull.ManaCost = "{X}{R}{R}"
	hand := append([]protocol.CardView{pull}, others...)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(hand...), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(lands, 0, 100)...),
		withTurn(9, 0, "postcombat_main"),
	)
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0))
	for _, c := range others {
		in.Moves = append(in.Moves, castMove(t, 0, c.InstanceID, "Cast "+c.Name))
	}
	m := pullX(t, pull.InstanceID, lands-2)
	m.Label = fmt.Sprintf("Cast Pull from Tomorrow for X=%d", lands-2)
	in.Moves = append(in.Moves, m)
	return in
}

// #6770 (Config.EndStepDrawLadder): on twenty lands, Pull from Tomorrow
// for 18 alone was the turn plan's best line, so the main phase held it
// and cast nothing. A 5/5 for five and Pull from Tomorrow for 13 are
// worth more together: the 5/5 is cast and the draw is still held, at
// the X the rest of the lands pay.
func TestHeldXDrawLeavesRoomForDevelopment(t *testing.T) {
	beast := creature(cardID(21), 0, "Sporemound", 5, 5)
	beast.ManaCost = "{3}{R}{R}"
	in := pullLadderTable(t, 20, beast)
	off := heuristic.DefaultConfig()
	off.EndStepDrawLadder = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
		t.Fatalf("without the ladder the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	// HoldUpMana weighs the same smaller X values under EndStepDrawRoom
	// (holdCards), so it may be the hold that casts the 5/5 first.
	if got := chose(t, in, d); got != "Cast Sporemound" || !strings.Contains(d.Reason, "develop before the end-step draw") && !strings.Contains(d.Reason, "Sporemound first") {
		t.Errorf("chose %q (%q), want the 5/5 cast with the draw held", got, d.Reason)
	}
	// With the 5/5 cast, the draw is the only cast left: it is held.
	in = pullLadderTable(t, 15)
	if d := decide(t, heuristic.New(), in); !strings.HasPrefix(d.Reason, "hold for the end step before my turn") && !strings.HasPrefix(d.Reason, "hold up:") {
		t.Errorf("after the 5/5: chose %q (%q), want the draw held", chose(t, in, d), d.Reason)
	}
}

// A body worth less than the cards its mana would have drawn is not
// cast: on eight lands a 2/2 for five leaves Pull from Tomorrow for 1.
func TestHeldXDrawKeepsItsManaFromASmallBody(t *testing.T) {
	bear := creature(cardID(21), 0, "Bear", 2, 2)
	bear.ManaCost = "{3}{R}{R}"
	in := pullLadderTable(t, 8, bear)
	if d := decide(t, heuristic.New(), in); !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
		t.Errorf("chose %q (%q), want the draw held", chose(t, in, d), d.Reason)
	}
}
