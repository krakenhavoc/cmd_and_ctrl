package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_fuel_hold_test.go is #9299's Config.HoldCastFuel (cast_fuel_hold.go).
// aiseat/cast_fuel_game_test.go plays the same positions on in the engine.

func noFuelHold() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldCastFuel = false
	return heuristic.NewWithConfig(c)
}

func bombardment(id string) protocol.CardView {
	c := spell(id, 0, "Arcane Bombardment", "{4}{R}{R}")
	c.TypeLine = "Enchantment"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
		CastPayoff: &protocol.CastPayoffView{Spells: "instant_or_sorcery", FirstEachTurn: true, GraveyardCopy: true}}}}
	return c
}

// fuelTable is a table of `seats` with the bot in seat 0: Arcane
// Bombardment, a sorcery that makes nine Goblins in its graveyard, `lands` lands, and hand, each
// card on offer. attack has seat 1's three Ogres attacking it.
func fuelTable(t *testing.T, seats, lands, active int, step string, attack bool, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	three := spell(cardID(900), 0, "Nine Goblins", "{7}{R}{R}")
	three.TypeLine = "Sorcery"
	three.Purpose = &protocol.PurposeView{Tokens: 9, CreatureTokens: 9}
	ps := []protocol.PlayerView{newSeat(0, withHand(hand...), func(p *protocol.PlayerView) {
		p.Graveyard = protocol.ZoneView{Kind: "graveyard", Owner: p.ID, Count: 1, Cards: []protocol.CardView{three}}
	})}
	for i := 1; i < seats; i++ {
		ps = append(ps, newSeat(i, withHandCount(3)))
	}
	cards := append(manaLandsAnyColour(lands), bombardment(cardID(800)))
	for i := range 3 {
		var opts []cardOpt
		if attack {
			opts = append(opts, attacking(0))
		}
		cards = append(cards, creature(cardID(700+i), 1, "Ogre", 4, 4, opts...))
	}
	moves := []legal.Move{passMove(0)}
	for _, c := range hand {
		if c.ManaCost != "" {
			moves = append(moves, castMove(t, 0, c.InstanceID, "Cast "+c.Name))
		}
	}
	return input(0, newView(ps, withBattlefield(cards...), withTurn(9, active, step)), moves...)
}

func wantFuel(t *testing.T, name string, p *heuristic.Policy, in aiseat.Input, cast bool) {
	t.Helper()
	d := decide(t, p, in)
	if got := chose(t, in, d); strings.HasPrefix(got, "Cast ") != cast {
		t.Errorf("%s: chose %q (%s), want a cast: %v", name, got, d.Reason, cast)
	}
}

// The issue's three positions, heads-up and at four seats.
func TestAetherizeIsNotSpentForTheCopyInItsOwnMainPhase(t *testing.T) {
	for _, seats := range []int{2, 4} {
		for name, tc := range map[string]struct {
			active  int
			step    string
			attack  bool
			on, off bool
		}{
			"own main, nothing attacking":     {0, "precombat_main", false, false, true},
			"the next seat's upkeep":          {1, "upkeep", false, false, true},
			"the end step before my turn":     {seats - 1, "end", false, true, true},
			"seat 1 attacks me with three":    {1, "declare_attackers", true, true, true},
			"own second main, nothing better": {0, "postcombat_main", false, false, true},
		} {
			in := fuelTable(t, seats, 6, tc.active, tc.step, tc.attack, aetherize(cardID(1)))
			wantFuel(t, name, heuristic.New(), in, tc.on)
			wantFuel(t, name+", switch off", noFuelHold(), in, tc.off)
		}
	}
	// Four seats: an earlier opponent's end step is not the last one.
	in := fuelTable(t, 4, 6, 2, "end", false, aetherize(cardID(1)))
	wantFuel(t, "seat 2's end step", heuristic.New(), in, false)
}

// Each turn has one trigger: with more casts than turns left, one goes now.
// Switch off, one goes in every window, so the rows that wait are the
// difference and the two that cast are where both sides are right.
func TestAHandWithMoreFuelThanTurnsStartsNow(t *testing.T) {
	two := []protocol.CardView{aetherize(cardID(1)), aetherize(cardID(2))}
	for name, tc := range map[string]struct {
		seats, lands, active int
		step                 string
		want                 bool
	}{
		"heads-up, mana for both":     {2, 8, 0, "precombat_main", true},
		"heads-up, mana for one":      {2, 6, 0, "precombat_main", false},
		"four seats":                  {4, 8, 0, "precombat_main", false},
		"four seats, seat 1's end":    {4, 8, 1, "end", false},
		"four seats, seat 2's combat": {4, 8, 2, "end_combat", false},
		"four seats, seat 2's end":    {4, 8, 2, "end", true},
	} {
		in := fuelTable(t, tc.seats, tc.lands, tc.active, tc.step, false, two...)
		wantFuel(t, name, heuristic.New(), in, tc.want)
		wantFuel(t, name+", switch off", noFuelHold(), in, true)
	}
}

// No later turn makes the copy, or the card or its mana is gone by then. In
// these the switch changes nothing, and must not: each row that casts is cast
// with it off too. The two rows that hold are the same boards with the reason
// taken away, and only they differ.
func TestFuelWithNoLaterTurnIsCastNow(t *testing.T) {
	want := func(name string, in aiseat.Input, on, off bool) {
		t.Helper()
		wantFuel(t, name, heuristic.New(), in, on)
		wantFuel(t, name+", switch off", noFuelHold(), in, off)
	}
	main := func(seats int, hand ...protocol.CardView) aiseat.Input {
		return fuelTable(t, seats, 6, 0, "precombat_main", false, hand...)
	}
	in := main(2, aetherize(cardID(1)))
	zero := 0
	in.View.Turn.NextSeat = &zero
	want("the bot takes the next turn too", in, true, true)

	in = main(2, aetherize(cardID(1)))
	lock := creature(cardID(600), 1, "Grand Abolisher", 2, 2)
	lock.AbilityRows = []protocol.AbilityRowView{{Kind: "static", LocksOpponentsOnYourTurn: true}}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, lock)
	want("no spells in the only other turn", in, true, true)

	in = main(2, aetherize(cardID(1)))
	in.View.Seats[1].Eliminated = true
	want("nobody else is left", in, true, true)

	// Four lands and an over-full hand: the cleanup takes an Aetherize.
	var eight []protocol.CardView
	for i := range 8 {
		eight = append(eight, aetherize(cardID(1+i)))
	}
	want("discarded at cleanup", fuelTable(t, 2, 4, 0, "end", false, eight...), true, true)
	want("kept through cleanup", fuelTable(t, 2, 4, 0, "end", false, eight[:7]...), false, true)

	// The four mana is in the pool, and empties with the step.
	in = main(2, aetherize(cardID(1)))
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		c.Tapped = c.Tapped || c.Controller == seatID(0).String() && strings.Contains(c.TypeLine, "Land")
	}
	in.View.Seats[0].ManaPool = []protocol.ManaPoolRun{{Color: "U", Count: 4}}
	want("floating mana", in, true, true)

	// Seat 1's Vindicate is about to take the Bombardment.
	in = main(2, aetherize(cardID(1)))
	kill := spell(cardID(500), 1, "Vindicate", "{1}{W}{B}")
	kill.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	in.View.Turn.ActiveSeat, in.View.Turn.Step = 1, "precombat_main"
	in.View.Stack = protocol.ZoneView{Kind: "stack", Count: 1, Cards: []protocol.CardView{kill}}
	in.View.StackItems = []protocol.StackItemView{{ID: cardID(501), Kind: "spell", Controller: seatID(1).String(), SourceCardID: kill.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(800)}}}}
	want("the payoff is being destroyed", in, true, true)
	in.View.StackItems[0].Targets[0].ID = cardID(100)
	want("something else is being destroyed", in, false, true)
}

// idleTrick is an instant that deals 1 damage to a player, worth less than the
// card, and answers nothing.
func idleTrick(id string) protocol.CardView {
	c := spell(id, 0, "Idle Trick", "{3}{U}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"value"}, Targets: &[]protocol.TargetPurposeView{{Damage: 1}}}
	return c
}

func castAtSeat1(t *testing.T, in aiseat.Input, name string) {
	t.Helper()
	for i := range in.Moves {
		if in.Moves[i].Label == "Cast "+name {
			in.Moves[i] = castMove(t, 0, in.Moves[i].Source.String(), "Cast "+name, playerTarget(1))
			return
		}
	}
	t.Fatalf("no cast of %s on offer", name)
}

// An instant that answers nothing has no reason to wait, so both sides cast it.
// Beside Aetherize it takes this turn's trigger, whichever comes first in hand;
// with the switch off Aetherize could be the one spent.
func TestAnInstantThatAnswersNothingIsNotHeld(t *testing.T) {
	in := fuelTable(t, 2, 6, 0, "precombat_main", false, idleTrick(cardID(1)))
	castAtSeat1(t, in, "Idle Trick")
	wantFuel(t, "alone", heuristic.New(), in, true)
	wantFuel(t, "alone, switch off", noFuelHold(), in, true)

	in = fuelTable(t, 2, 6, 0, "precombat_main", false, aetherize(cardID(1)), idleTrick(cardID(2)))
	castAtSeat1(t, in, "Idle Trick")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Idle Trick" {
		t.Errorf("beside Aetherize: chose %q, want Idle Trick", got)
	}
}

// A copy that draws helps this turn when mana is left to spend on it. It is
// taken at once with nothing much attacking, and waits when three Ogres could
// take half the bot's life.
func TestACopyThatHelpsThisTurnIsNotHeld(t *testing.T) {
	for name, tc := range map[string]struct {
		lands, life int
		draws, cast bool
	}{
		"draws, two lands left":             {6, 40, true, true},
		"draws, no mana left":               {4, 40, true, false},
		"draws, two lands left, at 20 life": {6, 20, true, false},
		"makes Goblins, two lands left":     {6, 40, false, false},
	} {
		in := fuelTable(t, 2, tc.lands, 0, "precombat_main", false, aetherize(cardID(1)))
		in.View.Seats[0].Life = tc.life
		if tc.draws {
			g := &in.View.Seats[0].Graveyard.Cards[0]
			g.Name, g.Purpose = "Harmonize", &protocol.PurposeView{Draws: 3}
		}
		wantFuel(t, name, heuristic.New(), in, tc.cast)
		wantFuel(t, name+", switch off", noFuelHold(), in, true)
	}
}

// A sorcery can only take this turn's trigger, so it goes first and Aetherize
// waits for the next one, even with a second Aetherize in hand. Both sides pick
// the sorcery here, rightly; TestPonderAndAetherizeTakeTwoTriggers (aiseat)
// shows what the switch then does with the Aetherize.
func TestASorceryTakesThisTurnsTrigger(t *testing.T) {
	div := spell(cardID(3), 0, "Divination", "{2}{U}")
	div.TypeLine = "Sorcery"
	div.Purpose = &protocol.PurposeView{Draws: 2}
	in := fuelTable(t, 2, 11, 0, "precombat_main", false, aetherize(cardID(1)), aetherize(cardID(2)), div)
	for name, p := range map[string]*heuristic.Policy{"on": heuristic.New(), "off": noFuelHold()} {
		if got := chose(t, in, decide(t, p, in)); got != "Cast Divination" {
			t.Errorf("switch %s: chose %q, want Divination", name, got)
		}
	}
}
