package legal_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// x_price_test.go — #9406: a cast is offered at the price of the X it
// announces, and a spell on the stack that taxes what targets it is counted.
// Every offered cast is one the engine takes, and the largest X it takes is
// offered.

const (
	oracleReidane        = "35ae7b25-6d0f-49f8-a40d-dd2cf88e6f44"
	oracleHeraldsTheEnd  = "c14ac951-329d-452b-be75-5c72166cd9c7"
	oracleScarletWitch   = "d8ae8c38-501e-44ea-9faf-cf9d11ba6616"
	oracleTrinisphere    = "69d994f2-b8f6-425f-9655-977c2144d40c"
	oracleStrokeOfGenius = "0cc6d683-366f-4ae4-be60-20ad9621fdaf"
	oracleEndlessOne     = "7a51780a-fa28-4ee0-94c7-4330800ca9cb"
	oracleCurseOfSwine   = "5669ea7c-c4fc-494c-896b-4bce9b494817"
	oracleGorex          = "04238d49-941e-4298-8ef6-8e8e723f4034"
	oracleKaerveksTorch  = "c629feae-084c-452f-9c09-4b9716331498"
	oracleCounterspellX  = "cc187110-1148-4090-bbb8-e205694a39f5"
)

var (
	strokeOfGenius = game.Card{Name: "Stroke of Genius", TypeLine: "Instant", ManaCost: "{X}{2}{U}", OracleID: oracleStrokeOfGenius, Colors: []string{"U"}}
	endlessOne     = game.Card{Name: "Endless One", TypeLine: "Creature — Eldrazi", ManaCost: "{X}", OracleID: oracleEndlessOne}
	reidane        = game.Card{Name: "Reidane, God of the Worthy", TypeLine: "Legendary Creature — God", OracleID: oracleReidane, Power: 2, Toughness: 3}
)

// xPriceTable puts `spell` in the active seat's hand with n Islands, at its
// main phase.
func xPriceTable(t *testing.T, spell game.Card, islands int) (g *game.Game, me, opp *game.Player, id uuid.UUID) {
	t.Helper()
	g = newTable(t)
	me, opp = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(me)
	id = handCard(me, spell)
	lands(g, me, "Island", "Island", islands)
	advanceTo(t, g, game.StepPrecombatMain)
	return g, me, opp, id
}

// takesX reports whether the engine takes the move with X changed to x.
func takesX(t *testing.T, g *game.Game, m legal.Move, x int) bool {
	t.Helper()
	params := map[string]any{}
	if err := json.Unmarshal(m.Params, &params); err != nil {
		t.Fatalf("decode %q: %v", m.Label, err)
	}
	params["x_value"] = x
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	return actions.Dispatch(g.Clone(), actions.Action{Type: actions.Type(m.Type), Player: m.Player, Caller: m.Player, Params: raw}) == nil
}

func TestXSpellIsOfferedAtTheLargestXItsOwnPriceAllows(t *testing.T) {
	for _, tc := range []struct {
		name    string
		spell   game.Card
		islands int
		mine    *game.Card
		theirs  *game.Card
		want    int
	}{
		// X = 2 is mana value 5: {2}{2}{U} and Reidane's {2}.
		{"Reidane taxes the X announced", strokeOfGenius, 7, nil, &reidane, 2},
		// Mana value 7 costs 6, so X = 7 is payable with six lands.
		{"It That Heralds the End discounts X = 7", endlessOne, 6, &game.Card{Name: "It That Heralds the End", TypeLine: "Creature — Eldrazi Drone", OracleID: oracleHeraldsTheEnd, Power: 2, Toughness: 2}, nil, 7},
		{"and nothing below it", endlessOne, 5, &game.Card{Name: "It That Heralds the End", TypeLine: "Creature — Eldrazi Drone", OracleID: oracleHeraldsTheEnd, Power: 2, Toughness: 2}, nil, 5},
		{"The Scarlet Witch discounts by her power", strokeOfGenius, 6, &game.Card{Name: "The Scarlet Witch", TypeLine: "Legendary Creature — Mutant Warlock Hero", OracleID: oracleScarletWitch, Power: 2, Toughness: 3}, nil, 5},
		// Trinisphere asks three of X = 0 to 3 alike.
		{"Trinisphere counts the X", endlessOne, 3, nil, &game.Card{Name: "Trinisphere", TypeLine: "Artifact", OracleID: oracleTrinisphere}, 3},
		{"no modifier", strokeOfGenius, 7, nil, nil, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp, id := xPriceTable(t, tc.spell, tc.islands)
			if tc.mine != nil {
				battlefieldCard(g, me, *tc.mine)
			}
			if tc.theirs != nil {
				battlefieldCard(g, opp, *tc.theirs)
			}
			moves := castMovesFor(legal.EnumerateFor(g, me.ID), id)
			if len(moves) == 0 {
				t.Fatal("the spell is not offered")
			}
			dispatchAll(t, g, me.ID, moves)
			for _, m := range moves {
				if x := xValueOf(t, m); x != tc.want {
					t.Errorf("%q announces X = %d, want %d", m.Label, x, tc.want)
				}
			}
			for x := tc.want + 1; x <= tc.want+8; x++ {
				if takesX(t, g, moves[0], x) {
					t.Errorf("the engine takes X = %d, above the offered %d", x, tc.want)
				}
			}
			if v := moves[0].Value; v == nil || v.Min == nil || v.Max == nil {
				t.Errorf("the X is not open: %+v", v)
			} else {
				for x := *v.Min; x <= *v.Max; x++ {
					if !takesX(t, g, moves[0], x) {
						t.Errorf("the move opens X from %d to %d, but the engine refuses X = %d", *v.Min, *v.Max, x)
					}
				}
			}
		})
	}
}

// "Exile X target creatures": the target count is the X, so each count is
// priced on its own under Reidane. X = 1 costs {1}{U}{U}; X = 2 is mana
// value 4 and costs {4}{U}{U}.
func TestXCountedTargetsArePricedAtTheirOwnX(t *testing.T) {
	for _, tc := range []struct{ islands, want int }{{5, 1}, {6, 2}} {
		t.Run(fmt.Sprintf("%d Islands", tc.islands), func(t *testing.T) {
			g, me, opp, id := xPriceTable(t, game.Card{Name: "Curse of the Swine", TypeLine: "Sorcery", ManaCost: "{X}{U}{U}", OracleID: oracleCurseOfSwine, Colors: []string{"U"}}, tc.islands)
			battlefieldCard(g, opp, reidane)
			battlefieldCard(g, opp, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
			battlefieldCard(g, opp, game.Card{Name: "Ox", TypeLine: "Creature — Ox", Power: 2, Toughness: 4})
			moves := castMovesFor(legal.EnumerateFor(g, me.ID), id)
			top := 0
			for _, m := range moves {
				top = max(top, xValueOf(t, m))
			}
			if top != tc.want {
				t.Errorf("largest X offered = %d, want %d: %v", top, tc.want, labels(moves))
			}
			dispatchAll(t, g, me.ID, moves)
		})
	}
}

// Shining Shoal's pitch announces the exiled card's mana value as X, so
// Reidane taxes the mana value 5 pitch and not the mana value 1 one.
func TestPitchThatFixesXIsPricedAtThatX(t *testing.T) {
	for _, tc := range []struct {
		islands int
		want    map[int]bool
	}{{0, map[int]bool{1: true}}, {2, map[int]bool{1: true, 5: true}}} {
		g, me, opp, id := xPriceTable(t, game.Card{Name: "Shining Shoal", TypeLine: "Instant — Arcane", ManaCost: "{X}{W}{W}", OracleID: oracleShiningShoal, Colors: []string{"W"}}, tc.islands)
		handCard(me, game.Card{Name: "Savannah Lions", TypeLine: "Creature — Cat", ManaCost: "{W}", Colors: []string{"W"}})
		handCard(me, game.Card{Name: "Serra Angel", TypeLine: "Creature — Angel", ManaCost: "{3}{W}{W}", Colors: []string{"W"}})
		battlefieldCard(g, opp, reidane)
		moves := castMovesFor(legal.EnumerateFor(g, me.ID), id)
		got := map[int]bool{}
		for _, m := range moves {
			got[xValueOf(t, m)] = true
		}
		if fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("%d Islands: X values offered = %v, want %v", tc.islands, got, tc.want)
		}
		dispatchAll(t, g, me.ID, moves)
	}
}

// Gorex's "{2} less for each card exiled this way" reads an X no {X} symbol
// carries: three cards exiled leave {B}{B}.
func TestExiledCardsDiscountIsCountedInTheOffer(t *testing.T) {
	g, me, _, id := xPriceTable(t, game.Card{Name: "Gorex, the Tombshell", TypeLine: "Legendary Creature — Zombie Turtle",
		ManaCost: "{6}{B}{B}", OracleID: oracleGorex, Power: 4, Toughness: 4, Colors: []string{"B"}}, 0)
	lands(g, me, "Swamp", "Swamp", 2)
	for _, n := range []string{"A", "B", "C"} {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: n, TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	}
	moves := castMovesFor(legal.EnumerateFor(g, me.ID), id)
	if len(moves) == 0 {
		t.Fatal("Gorex is not offered with three creature cards to exile and {B}{B}")
	}
	for _, m := range moves {
		if x := xValueOf(t, m); x != 3 {
			t.Errorf("%q announces X = %d, want 3", m.Label, x)
		}
	}
	dispatchAll(t, g, me.ID, moves)
}

// "As long as Kaervek's Torch is on the stack, spells that target it cost
// {2} more to cast."
func TestCounterspellAtKaerveksTorchIsOfferedAtItsTaxedPrice(t *testing.T) {
	for _, tc := range []struct {
		islands int
		offered bool
	}{{3, false}, {4, true}} {
		g, me, opp, torch := xPriceTable(t, game.Card{Name: "Kaervek's Torch", TypeLine: "Sorcery", ManaCost: "{X}{R}", OracleID: oracleKaerveksTorch, Colors: []string{"R"}}, 0)
		lands(g, me, "Mountain", "Mountain", 3)
		clearHand(opp)
		counter := handCard(opp, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspellX, Colors: []string{"U"}})
		lands(g, opp, "Island", "Island", tc.islands)
		if err := g.CastSpell(me.ID, torch, game.CastSpellParams{XValue: 2, Strict: true, AutoTap: true,
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
			t.Fatalf("cast the Torch: %v", err)
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
		moves := castMovesFor(legal.EnumerateFor(g, opp.ID), counter)
		if (len(moves) > 0) != tc.offered {
			t.Errorf("%d Islands: Counterspell offered %v, want %v", tc.islands, len(moves) > 0, tc.offered)
		}
		dispatchAll(t, g, opp.ID, moves)
	}
}
