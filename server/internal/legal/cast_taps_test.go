package legal_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// cast_taps_test.go — #7706: a convoke or improvise cast that mana alone
// can't pay is offered with the permanents it taps, the fewest that make
// it affordable; one that mana pays is offered as before, with none.

const (
	stokeTheFlamesOracle    = "2249001c-08d5-4c0a-86f8-d97519a39f37" // {2}{R}{R}, convoke
	vituGhaziGuardianOracle = "a7d5a9ca-27ec-4843-a9fd-0de0d67def39" // {6}{G}{W}, convoke
	bastionInventorOracle   = "900ae045-0160-4e85-b283-e35399c2acec" // {5}{U}, improvise
)

func castTapIDs(t *testing.T, m legal.Move) []string {
	t.Helper()
	var p struct {
		TapIDs []string `json:"tap_ids"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatalf("decode %s: %v", m.Params, err)
	}
	return p.TapIDs
}

func castTapsTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := newTable(t)
	seat := g.Seats[g.Turn.ActiveSeat]
	clearHand(seat)
	advanceTo(t, g, game.StepPrecombatMain)
	return g, seat
}

func redBear(i int) game.Card {
	return game.Card{Name: fmt.Sprintf("Red Bear %d", i), TypeLine: "Creature — Bear", Colors: []string{"R"}, Power: 2, Toughness: 2}
}

func stokeTheFlames() game.Card {
	return game.Card{Name: "Stoke the Flames", TypeLine: "Instant", ManaCost: "{2}{R}{R}", OracleID: stokeTheFlamesOracle}
}

// One Mountain and three red creatures: the Mountain pays {R}, and the
// three creatures the other {R} and the {2}. Before #7706 no cast was
// offered, so the hand greyed the card out.
func TestConvokeCastManaCantPayIsOfferedWithTheTapsThatPay(t *testing.T) {
	g, seat := castTapsTable(t)
	basicLands(g, seat, 1, "Mountain")
	bears := map[string]bool{}
	for i := 0; i < 3; i++ {
		bears[battlefieldCard(g, seat, redBear(i)).String()] = true
	}
	spell := handCard(seat, stokeTheFlames())
	moves := legal.EnumerateFor(g, seat.ID)
	casts := cantSpendManaCastMoves(moves, spell)
	if len(casts) == 0 {
		t.Fatal("no cast offered for Stoke the Flames that a Mountain and three convoking creatures pay")
	}
	for _, m := range casts {
		taps := castTapIDs(t, m)
		if len(taps) != 3 {
			t.Fatalf("%q taps %d creatures, want the 3 it needs", m.Label, len(taps))
		}
		for _, id := range taps {
			if !bears[id] {
				t.Fatalf("%q taps %s, not one of the creatures", m.Label, id)
			}
		}
	}
	dispatchAll(t, g, seat.ID, moves)
	// And the engine takes it: the creatures tap and the Mountain pays.
	c := g.Clone()
	dispatchOne(t, c, seat.ID, casts[0])
	for i := range c.Battlefield.Cards {
		if !c.Battlefield.Cards[i].Tapped {
			t.Errorf("%s left untapped: the cast needed it", c.Battlefield.Cards[i].Name)
		}
	}
}

// Two Mountains and two red creatures pay with one tap: the fewest.
func TestConvokeCastTakesTheFewestTaps(t *testing.T) {
	g, seat := castTapsTable(t)
	basicLands(g, seat, 2, "Mountain")
	for i := 0; i < 3; i++ {
		battlefieldCard(g, seat, redBear(i))
	}
	spell := handCard(seat, stokeTheFlames())
	moves := legal.EnumerateFor(g, seat.ID)
	casts := cantSpendManaCastMoves(moves, spell)
	if len(casts) == 0 {
		t.Fatal("no cast offered")
	}
	for _, m := range casts {
		if n := len(castTapIDs(t, m)); n != 2 {
			t.Fatalf("%q taps %d creatures, want 2 (two Mountains pay the rest)", m.Label, n)
		}
	}
	dispatchAll(t, g, seat.ID, moves)
}

// Four Mountains pay alone: the cast is offered as before, tapping no
// creature. Convoking is the caster's choice, in the picker.
func TestConvokeCastManaPaysTapsNothing(t *testing.T) {
	g, seat := castTapsTable(t)
	basicLands(g, seat, 4, "Mountain")
	for i := 0; i < 3; i++ {
		battlefieldCard(g, seat, redBear(i))
	}
	spell := handCard(seat, stokeTheFlames())
	moves := legal.EnumerateFor(g, seat.ID)
	casts := cantSpendManaCastMoves(moves, spell)
	if len(casts) == 0 {
		t.Fatal("no cast offered for a spell four Mountains pay")
	}
	for _, m := range casts {
		if taps := castTapIDs(t, m); len(taps) > 0 {
			t.Fatalf("%q taps %v, though the Mountains pay alone", m.Label, taps)
		}
	}
}

// Convoke's colour clause: green creatures pay only generic toward
// {2}{R}{R}, so one Mountain and three of them leave an {R} unpaid, and
// nothing is offered.
func TestConvokeCastColourShortIsNotOffered(t *testing.T) {
	g, seat := castTapsTable(t)
	basicLands(g, seat, 1, "Mountain")
	for i := 0; i < 4; i++ {
		battlefieldCard(g, seat, game.Card{Name: fmt.Sprintf("Green Bear %d", i), TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2})
	}
	spell := handCard(seat, stokeTheFlames())
	moves := legal.EnumerateFor(g, seat.ID)
	if casts := cantSpendManaCastMoves(moves, spell); len(casts) != 0 {
		t.Fatalf("%d cast(s) offered for a {R} nothing can pay: %v", len(casts), labels(casts))
	}
}

// Improvise: two Islands and four plain artifacts pay {5}{U}, the
// artifacts the {4} the Islands leave.
func TestImproviseCastIsOfferedWithTheArtifactsThatPay(t *testing.T) {
	g, seat := castTapsTable(t)
	basicLands(g, seat, 2, "Island")
	arts := map[string]bool{}
	for i := 0; i < 5; i++ {
		arts[battlefieldCard(g, seat, game.Card{Name: fmt.Sprintf("Trinket %d", i), TypeLine: "Artifact"}).String()] = true
	}
	spell := handCard(seat, game.Card{Name: "Bastion Inventor", TypeLine: "Artifact Creature — Vedalken Artificer", ManaCost: "{5}{U}", OracleID: bastionInventorOracle, Power: 4, Toughness: 4})
	moves := legal.EnumerateFor(g, seat.ID)
	casts := cantSpendManaCastMoves(moves, spell)
	if len(casts) == 0 {
		t.Fatal("no cast offered for Bastion Inventor that two Islands and four improvised artifacts pay")
	}
	for _, m := range casts {
		taps := castTapIDs(t, m)
		if len(taps) != 4 {
			t.Fatalf("%q taps %d artifacts, want 4", m.Label, len(taps))
		}
		for _, id := range taps {
			if !arts[id] {
				t.Fatalf("%q taps %s, not an artifact", m.Label, id)
			}
		}
	}
	dispatchAll(t, g, seat.ID, moves)
}

// Improvise pays generic only: with no Island the {U} is unpaid
// however many artifacts tap.
func TestImproviseCastColourShortIsNotOffered(t *testing.T) {
	g, seat := castTapsTable(t)
	for i := 0; i < 6; i++ {
		battlefieldCard(g, seat, game.Card{Name: fmt.Sprintf("Trinket %d", i), TypeLine: "Artifact"})
	}
	spell := handCard(seat, game.Card{Name: "Bastion Inventor", TypeLine: "Artifact Creature — Vedalken Artificer", ManaCost: "{5}{U}", OracleID: bastionInventorOracle, Power: 4, Toughness: 4})
	moves := legal.EnumerateFor(g, seat.ID)
	if casts := cantSpendManaCastMoves(moves, spell); len(casts) != 0 {
		t.Fatalf("%d cast(s) offered for a {U} nothing can pay", len(casts))
	}
}

const thaliaOracle = "9b7f1d05-707c-4ed3-9f0e-8ced1232c2ee" // noncreature spells cost {1} more

func greenBear(i int) game.Card {
	return game.Card{Name: fmt.Sprintf("Green Bear %d", i), TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2}
}

// A tap that pays nothing is passed over. One Mountain, three green
// creatures and a red one: two green pay the {2}, a third green would pay
// nothing (only {R}{R} is left), and the red one pays an {R}. The
// payment taps those three, never the third green creature.
func TestConvokeCastPassesOverATapThatPaysNothing(t *testing.T) {
	g, seat := castTapsTable(t)
	basicLands(g, seat, 1, "Mountain")
	var greens []string
	for i := 0; i < 3; i++ {
		greens = append(greens, battlefieldCard(g, seat, greenBear(i)).String())
	}
	red := battlefieldCard(g, seat, redBear(0)).String()
	spell := handCard(seat, stokeTheFlames())
	moves := legal.EnumerateFor(g, seat.ID)
	casts := cantSpendManaCastMoves(moves, spell)
	if len(casts) == 0 {
		t.Fatal("no cast offered")
	}
	for _, m := range casts {
		taps := castTapIDs(t, m)
		if len(taps) != 3 || !slicesContain(taps, red) {
			t.Fatalf("%q taps %v, want two green creatures and %s", m.Label, taps, red)
		}
		n := 0
		for _, id := range taps {
			if slicesContain(greens, id) {
				n++
			}
		}
		if n != 2 {
			t.Fatalf("%q taps %d green creatures, want 2", m.Label, n)
		}
	}
	dispatchAll(t, g, seat.ID, moves)
}

// The payment stays inside the tap budget CastSpell holds TapIDs to,
// which is measured on the TOTAL cost (#7734, CR 702.51a: "for each
// generic mana in this spell's total cost"). Under an opponent's Thalia,
// Guardian of Thraben, Stoke the Flames costs {3}{R}{R}, so five red
// creatures pay it all with no land.
func TestConvokeCastStaysInsideTheEnginesTapBudget(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mountains int
		bears     int
		taps      int
	}{
		{"five creatures, no land", 0, 5, 5},
		{"four creatures and a Mountain", 1, 4, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, seat := castTapsTable(t)
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			battlefieldCard(g, opp, game.Card{Name: "Thalia, Guardian of Thraben", TypeLine: "Legendary Creature — Human Soldier", ManaCost: "{1}{W}", OracleID: thaliaOracle, Power: 2, Toughness: 1})
			basicLands(g, seat, tc.mountains, "Mountain")
			for i := 0; i < tc.bears; i++ {
				battlefieldCard(g, seat, redBear(i))
			}
			spell := handCard(seat, stokeTheFlames())
			moves := legal.EnumerateFor(g, seat.ID)
			casts := cantSpendManaCastMoves(moves, spell)
			if len(casts) == 0 {
				t.Fatal("no cast offered")
			}
			for _, m := range casts {
				if n := len(castTapIDs(t, m)); n != tc.taps {
					t.Fatalf("%q taps %d, want %d", m.Label, n, tc.taps)
				}
			}
			dispatchAll(t, g, seat.ID, moves)
		})
	}
}

func slicesContain(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// Which symbol a multicoloured creature pays is the caster's choice
// (#8099), and the enumerator prices the payment the engine's way. Seven
// Forests can't pay Guardian of Vitu-Ghazi's {W}; a green-white creature
// pays it, not the {G} that comes first in the cost.
func TestConvokeCastPaysTheSymbolTheManaCant(t *testing.T) {
	g, seat := castTapsTable(t)
	basicLands(g, seat, 7, "Forest")
	bear := battlefieldCard(g, seat, game.Card{Name: "Selesnya Bear", TypeLine: "Creature — Bear", Colors: []string{"G", "W"}, Power: 2, Toughness: 2}).String()
	spell := handCard(seat, game.Card{Name: "Guardian of Vitu-Ghazi", TypeLine: "Creature — Elemental", ManaCost: "{6}{G}{W}", OracleID: vituGhaziGuardianOracle, Power: 4, Toughness: 7})
	moves := legal.EnumerateFor(g, seat.ID)
	casts := cantSpendManaCastMoves(moves, spell)
	if len(casts) == 0 {
		t.Fatal("no cast offered, though the creature can pay {W} and seven Forests {6}{G}")
	}
	for _, m := range casts {
		if taps := castTapIDs(t, m); len(taps) != 1 || taps[0] != bear {
			t.Fatalf("%q taps %v, want the green-white creature alone", m.Label, taps)
		}
	}
	dispatchAll(t, g, seat.ID, moves)
}
