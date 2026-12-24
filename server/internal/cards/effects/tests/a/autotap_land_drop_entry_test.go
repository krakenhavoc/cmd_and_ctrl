package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_land_drop_entry_test.go — tap30 (#7767). With a land drop left,
// the auto-tapper's held-card check counts a land in hand as mana this
// turn. A land that always enters tapped (Barren Moor) or that would be a
// summoning-sick creature (Dryad Arbor, CR 302.6) makes nothing this
// turn, so it must not stand in for the land a held instant needs.

const (
	barrenMoorOracle = "326ba371-124c-4949-a048-3a0c8962e567"
	dryadArborOracle = "e996cd67-739c-40f4-b276-0042acf26c71"
)

// landDropBoard is the reported board: `colour` and a Mountain on the
// battlefield; `inHand` in hand with a {c} instant and an {R}{c} instant,
// where c is the colour's pip. It returns the colour land's id.
func landDropBoard(t *testing.T, colour, pip string, inHand *game.Card) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	coloured := effectstest.BlbB1Push(g, me.ID, colour, "Basic Land — "+colour, "", 0, 0)
	mountain := effectstest.BlbB1Push(g, me.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	if inHand != nil {
		c := *inHand
		c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
		me.Hand.PushTop(c)
	}
	effectstest.HandSpell(me, "One-Pip Instant", "Instant", pip)
	effectstest.HandSpell(me, "Two-Colour Instant", "Instant", "{R}"+pip)
	return g, me, coloured, mountain
}

func castGenericOne(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	spell := effectstest.HandSpell(me, "Paid Sorcery", "Sorcery", "{1}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast refused: %v", err)
	}
}

func TestAutoTapKeepsTheHeldColourBesideALandThatCantTapThisTurn(t *testing.T) {
	for _, tc := range []struct {
		name, colour, pip string
		land              game.Card
	}{
		{"Barren Moor enters tapped", "Swamp", "{B}",
			game.Card{Name: "Barren Moor", TypeLine: "Land", OracleID: barrenMoorOracle}},
		{"Dryad Arbor is summoning-sick", "Forest", "{G}",
			game.Card{Name: "Dryad Arbor", TypeLine: "Land Creature — Forest Dryad", OracleID: dryadArborOracle, Power: 1, Toughness: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, coloured, mountain := landDropBoard(t, tc.colour, tc.pip, &tc.land)
			castGenericOne(t, g, me)
			if c := effectstest.FindBattlefieldCardByID(g, coloured); c == nil || c.Tapped {
				t.Errorf("the %s was tapped: with %s in hand, neither held instant is castable this turn", tc.colour, tc.land.Name)
			}
			if c := effectstest.FindBattlefieldCardByID(g, mountain); c == nil || !c.Tapped {
				t.Error("the Mountain should pay the {1}")
			}
		})
	}
}

// Guard: a basic in hand does enter untapped, so tapping the Swamp and
// playing the basic leaves both instants castable, as before.
func TestAutoTapStillCountsABasicLandDropForTheHeldColour(t *testing.T) {
	g, me, swamp, mountain := landDropBoard(t, "Swamp", "{B}",
		&game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	castGenericOne(t, g, me)
	if c := effectstest.FindBattlefieldCardByID(g, swamp); c == nil || !c.Tapped {
		t.Error("the Swamp should pay: the Swamp in hand replaces it and the Mountain pays the {R}")
	}
	if c := effectstest.FindBattlefieldCardByID(g, mountain); c == nil || c.Tapped {
		t.Error("the Mountain was tapped: the {R}{B} instant needs it")
	}
}

// tap30 (#7770): a filter land in hand makes its filtered colours only
// from another source's mana. Mystic Gate beside a Mountain makes {C}, so
// it can't stand in for the Plains a held {W} instant needs.
const mysticGateOracle = "e9f5feb2-2c1a-46ce-885a-4f378d7d10af"

func gateBoard(t *testing.T, other string) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	plains := effectstest.BlbB1Push(g, me.ID, "Plains", "Basic Land — Plains", "", 0, 0)
	second := effectstest.BlbB1Push(g, me.ID, other, "Basic Land — "+other, "", 0, 0)
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mystic Gate", TypeLine: "Land",
		OracleID: mysticGateOracle, Owner: me.ID, Controller: me.ID})
	effectstest.HandSpell(me, "White Instant", "Instant", "{W}")
	pip := "{R}"
	if other == "Island" {
		pip = "{U}"
	}
	effectstest.HandSpell(me, "Two-Colour Instant", "Instant", pip+"{W}")
	return g, me, plains, second
}

func TestAutoTapDoesNotCountAFilterLandInHandAsItsFilteredColours(t *testing.T) {
	g, me, plains, mountain := gateBoard(t, "Mountain")
	castGenericOne(t, g, me)
	if c := effectstest.FindBattlefieldCardByID(g, plains); c == nil || c.Tapped {
		t.Error("the Plains was tapped: Mystic Gate beside a Mountain makes only {C}, so neither held instant is castable")
	}
	if c := effectstest.FindBattlefieldCardByID(g, mountain); c == nil || !c.Tapped {
		t.Error("the Mountain should pay the {1}")
	}
}

// Guard: beside an Island either land may pay. The Gate counts as {C}
// now, so the check keeps the Plains and taps the Island; the Plains and
// the Gate (funded by the Plains) still make {W} and {W}{U}, so both held
// instants stay castable either way. Exactly one of the two lands pays.
func TestAutoTapBesideAnIslandLeavesOneLandToFundTheGate(t *testing.T) {
	g, me, plains, island := gateBoard(t, "Island")
	castGenericOne(t, g, me)
	tapped := 0
	for _, id := range []uuid.UUID{plains, island} {
		if c := effectstest.FindBattlefieldCardByID(g, id); c != nil && c.Tapped {
			tapped++
		}
	}
	if tapped != 1 {
		t.Errorf("%d of the Plains and the Island tapped for a {1}, want 1", tapped)
	}
}
