package heuristic_test

import (
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// main_phase_casts_test.go is #7616's five switches (main_phase_casts.go).

var mainPhaseSwitches = []string{"BodyBeforeFlash", "HoldOnLastingMana", "RemovalPastCounter", "FreeCastFirst", "DelveIsLeftover"}

// without is today's heuristic with one switch off.
func without(t *testing.T, name string) *heuristic.Policy {
	t.Helper()
	c := heuristic.DefaultConfig()
	reflect.ValueOf(&c).Elem().FieldByName(name).SetBool(false)
	return heuristic.NewWithConfig(c)
}

func wantChoice(t *testing.T, pol *heuristic.Policy, in aiseat.Input, want, why string) {
	t.Helper()
	d := decide(t, pol, in)
	if got := chose(t, in, d); got != want {
		t.Errorf("chose %q (%q), want %q: %s", got, d.Reason, want, why)
	}
}

// addCast puts card in seat 0's hand with a move that casts it.
func addCast(t *testing.T, in *aiseat.Input, card protocol.CardView) {
	t.Helper()
	h := &in.View.Seats[0].Hand
	h.Cards = append(h.Cards, card)
	h.Count++
	in.Moves = append(in.Moves, castMove(t, 0, card.InstanceID, "Cast "+card.Name))
}

func floatRed(in *aiseat.Input, n int) {
	in.View.Seats[0].ManaPool = []protocol.ManaPoolRun{{Color: "R", Count: n}}
}

// --- BodyBeforeFlash

// bodyTable is flashTable with a second creature, sorcery speed, that the
// three Mountains can't also pay for.
func bodyTable(t *testing.T, power, tough int) aiseat.Input {
	t.Helper()
	in := flashTable(t, commando(cardID(20)), 0, "precombat_main")
	addCast(t, &in, creature(cardID(21), 0, "Bear", power, tough))
	return in
}

func TestCreatureIsCastBeforeAFlashCreatureIsHeld(t *testing.T) {
	in := bodyTable(t, 3, 1)
	flash, body := rankValue(t, heuristic.New(), in, "Cast Cathar Commando"), rankValue(t, heuristic.New(), in, "Cast Bear")
	if body > flash || body < flash-0.25 {
		t.Fatalf("Bear %+.2f, Commando %+.2f: the Bear must be worth about as much for the test to show anything", body, flash)
	}
	wantChoice(t, without(t, "BodyBeforeFlash"), in, "Pass priority", "the switch is off")
	wantChoice(t, heuristic.New(), in, "Cast Bear", "it blocks through the opponents' turns")
}

// A creature worth clearly less doesn't take the held creature's mana.
func TestFlashCreatureIsHeldOverAWeakerBody(t *testing.T) {
	wantChoice(t, heuristic.New(), bodyTable(t, 2, 2), "Pass priority", "the flash creature is worth more")
}

// The creature is still weighed against a counterspell that guards the
// bot's life.
func TestBodyBeforeFlashKeepsACounterspellHeld(t *testing.T) {
	in := lifeGuardTable(t, 1, 3)
	seat := &in.View.Seats[0]
	seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
	flash := commando(cardID(20))
	flash.ManaCost = "{2}{R}{R}"
	flash.Power, flash.Toughness = 4, 4
	addCast(t, &in, flash)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want Counterspell's mana held", got, d.Reason)
	}
	seat.Life = 30
	wantChoice(t, heuristic.New(), in, "Cast Ogre", "with nothing to guard, the creature is cast")
}

// --- HoldOnLastingMana

// The pool pays for the flash creature now and is empty in the end step.
func TestFlashCreatureIsNotHeldOnFloatingMana(t *testing.T) {
	in := flashTable(t, commando(cardID(20)), 0, "precombat_main")
	floatRed(&in, 2)
	wantChoice(t, heuristic.New(), in, "Pass priority", "the lands pay for it later")
	for i := range in.View.Battlefield.Cards {
		in.View.Battlefield.Cards[i].Tapped = true
	}
	wantChoice(t, without(t, "HoldOnLastingMana"), in, "Pass priority", "the switch is off")
	wantChoice(t, heuristic.New(), in, "Cast Cathar Commando", "the pool empties before the hold is cast")
}

func TestDrawInstantIsNotHeldOnFloatingMana(t *testing.T) {
	in := eotTable(t, 2, 0, "postcombat_main", landPlayed(1))
	floatRed(&in, 2)
	wantChoice(t, without(t, "HoldOnLastingMana"), in, "Pass priority", "the switch is off")
	wantChoice(t, heuristic.New(), in, "Cast Fact or Fiction", "two lands don't pay for it later")
	lands := eotTable(t, 4, 0, "postcombat_main", landPlayed(1))
	wantChoice(t, heuristic.New(), lands, "Pass priority", "four lands do")
}

// Counterspell's mana can't be held up out of the pool: with one land the
// 4/4 is cast. With the lands to pay for it, it is held as before.
func TestCounterspellIsHeldUpOnLandsOnly(t *testing.T) {
	in := lifeGuardTable(t, 1, 3)
	in.View.Seats[0].LandDropsPerTurn, in.View.Seats[0].LandsPlayedThisTurn = 1, 1
	n := 0
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Controller == seatID(0).String() {
			c.Tapped = n > 0
			n++
		}
	}
	floatRed(&in, 3)
	wantChoice(t, without(t, "HoldOnLastingMana"), in, "Pass priority", "the switch is off")
	wantChoice(t, heuristic.New(), in, "Cast Ogre", "one land can't pay for Counterspell")
}

// A hold that would empty the pool plays the land first, in either main
// phase; without mana in the pool the first main phase holds as before.
func TestLandIsPlayedBeforeAHoldEmptiesThePool(t *testing.T) {
	in := flashTable(t, commando(cardID(20)), 0, "precombat_main")
	in.View.Seats[0].LandsPlayedThisTurn = 0
	mtn := land(cardID(30), 0)
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, mtn)
	in.View.Seats[0].Hand.Count++
	in.Moves = append(in.Moves, landMove(t, 0, mtn.InstanceID))
	play := in.Moves[len(in.Moves)-1].Label
	base := chose(t, in, decide(t, without(t, "HoldOnLastingMana"), in))
	wantChoice(t, heuristic.New(), in, base, "nothing floats")
	floatRed(&in, 1)
	wantChoice(t, heuristic.New(), in, play, "the land's mana goes with the pool's")
}

// --- RemovalPastCounter

// stormtamer is an opponent's Siren Stormtamer.
func stormtamer(seat int) protocol.CardView {
	c := creature(cardID(40), seat, "Siren Stormtamer", 1, 1)
	cost := "{U}"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Label:         "{U}, Sacrifice this creature: Counter target spell or ability that targets you or a creature you control.",
		SacrificeSelf: true, ManaCost: cost, ChargedManaCost: &cost, TargetMode: "stack_item",
	}}
	return c
}

func onBattlefield(cards ...protocol.CardView) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, cards...)
		v.Battlefield.Count = len(v.Battlefield.Cards)
	}
}

func TestHeldRemovalIsCastWhileItsCounterCannotBePaid(t *testing.T) {
	in, label := holdTable(t, 0, "precombat_main", onBattlefield(stormtamer(1), land(cardID(41), 1, tapped())))
	wantChoice(t, without(t, "RemovalPastCounter"), in, "Pass priority", "the switch is off")
	wantChoice(t, heuristic.New(), in, label, "Stormtamer counters it once its controller untaps")
}

func TestRemovalIsStillHeldWithNoIdleCounter(t *testing.T) {
	for name, cards := range map[string][]protocol.CardView{
		"no counter":             {land(cardID(41), 1, tapped())},
		"its mana is open":       {stormtamer(1), land(cardID(41), 1)},
		"another seat's counter": {stormtamer(2), land(cardID(41), 1, tapped())},
	} {
		in, _ := holdTable(t, 0, "precombat_main", onBattlefield(cards...))
		wantChoice(t, heuristic.New(), in, "Pass priority", name)
	}
}

// --- FreeCastFirst

// memniteTable is the bot's first main phase with a free 1/1 in hand,
// which prices above zero and under PassThreshold.
func memniteTable(t *testing.T, cost string) aiseat.Input {
	t.Helper()
	m := creature(cardID(20), 0, "Memnite", 1, 1)
	m.TypeLine, m.ManaCost = "Artifact Creature — Construct", cost
	v := newView([]protocol.PlayerView{newSeat(0, landPlayed(1)), newSeat(1, withHandCount(4))},
		withBattlefield(manaLands(3, 0, 100)...), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0))
	addCast(t, &in, m)
	return in
}

func TestFreeCreatureIsCastInTheFirstMainPhase(t *testing.T) {
	in := memniteTable(t, "{0}")
	if v := rankValue(t, heuristic.New(), in, "Cast Memnite"); v <= 0 || v > 0.25 {
		t.Fatalf("Memnite prices %+.2f: the test shows nothing", v)
	}
	wantChoice(t, without(t, "FreeCastFirst"), in, "Pass priority", "the switch is off")
	wantChoice(t, heuristic.New(), in, "Cast Memnite", "it spends no mana")
}

func TestFreeCastFirstLeavesOtherCastsAlone(t *testing.T) {
	// The same body for mana, or for an X of nothing, waits.
	wantChoice(t, heuristic.New(), memniteTable(t, "{1}"), "Pass priority", "it costs mana")
	wantChoice(t, heuristic.New(), memniteTable(t, "{X}"), "Pass priority", "X is worth more later")
	// A free spell worth nothing is no better for being free.
	in := memniteTable(t, "{0}")
	c := &in.View.Seats[0].Hand.Cards[0]
	c.Power, c.Toughness = 0, 1
	wantChoice(t, heuristic.New(), in, "Pass priority", "a 0/1 does nothing")
	// A cast worth more keeps its place: it may be the free spell's payoff.
	in = memniteTable(t, "{0}")
	addCast(t, &in, creature(cardID(21), 0, "Ogre", 4, 4))
	wantChoice(t, heuristic.New(), in, "Cast Ogre", "the better cast goes first")
}

// The hold the free cast went before is made in the next window.
func TestFreeCastKeepsTheHold(t *testing.T) {
	in := memniteTable(t, "{0}")
	addCast(t, &in, commando(cardID(21)))
	wantChoice(t, heuristic.New(), in, "Cast Memnite", "it spends none of the held mana")
	in.View.Seats[0].Hand.Cards = in.View.Seats[0].Hand.Cards[1:]
	in.View.Seats[0].Hand.Count--
	in.Moves = append(in.Moves[:1:1], in.Moves[2:]...)
	wantChoice(t, heuristic.New(), in, "Pass priority", "the flash creature is still held")
}

// --- DelveIsLeftover

// dearDelve is digTable with a castable creature in the graveyard, whose
// exile takes most of the price.
func dearDelve(t *testing.T, active int) aiseat.Input {
	t.Helper()
	in := digTable(t, active, "end", true)
	in.View.Seats[0].Graveyard.Cards[0] = creature(cardID(50), 0, "Bear", 1, 1, castable())
	return in
}

func TestDelveIsNoReasonToKeepLeftoverMana(t *testing.T) {
	last := dearDelve(t, 3)
	if v := rankValue(t, heuristic.New(), last, last.Moves[1].Label); v <= 0 || v >= 1.5 {
		t.Fatalf("Dig Through Time prices %+.2f, want it above zero and under the instant bar", v)
	}
	wantChoice(t, without(t, "DelveIsLeftover"), last, "Pass priority", "the switch is off")
	wantChoice(t, heuristic.New(), last, last.Moves[1].Label, "its mana untaps next")
	wantChoice(t, heuristic.New(), dearDelve(t, 1), "Pass priority", "another opponent's turn is to come")
}

// A cast that also costs life keeps the normal bar.
func TestDelveWithAnotherCostKeepsItsBar(t *testing.T) {
	in := dearDelve(t, 3)
	m := &in.Moves[1]
	m.Cost = &legal.MoveCost{Life: 1}
	wantChoice(t, heuristic.New(), in, "Pass priority", "it costs life too")
}

func TestMainPhaseSwitchesAreOnOnlyInDefaultConfig(t *testing.T) {
	def, base := reflect.ValueOf(heuristic.DefaultConfig()), reflect.ValueOf(heuristic.BaselineConfig())
	for _, s := range mainPhaseSwitches {
		if !def.FieldByName(s).Bool() || base.FieldByName(s).Bool() {
			t.Errorf("%s is on in DefaultConfig and off in BaselineConfig (#7616)", s)
		}
	}
}
