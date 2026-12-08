package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lona_tracker_of_the_known_test.go — S9-12: "Spells you cast that have
// been printed in at least five different English language Magic
// releases cost {W}, {U}, {B}, {R}, or {G} less to cast. Lona gets +1/+1
// for each nonland permanent you control that has been printed in at
// least five different English language Magic releases."

const lonaOracle = "405a055a-2b16-42aa-be34-4299a80d7ec5"

func lonaTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	lona := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: lona, Name: "Lona, Tracker of the Known", TypeLine: "Legendary Creature — Elf Ranger",
		ManaCost: "{1}{G}", Power: 1, Toughness: 1, OracleID: lonaOracle, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	return g, me, lona
}

func reprinted(n int) *game.PrintedFacts { return &game.PrintedFacts{PrintingSets: n} }

func castWithPool(t *testing.T, g *game.Game, me *game.Player, c game.Card, pool, color string) (uuid.UUID, error) {
	t.Helper()
	effectstest.FloatMana(t, g, me, pool)
	return effectstest.AvB13Cast(t, g, c, game.CastSpellParams{Strict: true, ReductionColor: color})
}

func TestLonaTakesTheChosenColourOffAReprintedSpell(t *testing.T) {
	g, me, _ := lonaTable(t)
	// {W}{U} with five printings: choosing U leaves only {W} to pay.
	spell := game.Card{Name: "Azorius Charm-ish", TypeLine: "Instant", ManaCost: "{W}{U}", Printed: reprinted(5)}
	if _, err := castWithPool(t, g, me, spell, "{W}", "U"); err != nil {
		t.Fatalf("{W}{U} less {U} should cost {W}: %v", err)
	}
}

func TestLonaChoosingAColourTheCostLacksReducesGeneric(t *testing.T) {
	g, me, _ := lonaTable(t)
	spell := game.Card{Name: "Reprint Sorcery", TypeLine: "Sorcery", ManaCost: "{2}{B}", Printed: reprinted(7)}
	// CR 118.7b: {R} less on a cost with no red takes {1} off generic.
	if _, err := castWithPool(t, g, me, spell, "{C}{B}", "R"); err != nil {
		t.Fatalf("{2}{B} less {R} should cost {1}{B}: %v", err)
	}
}

func TestLonaDoesNotReduceASpellPrintedInFewerThanFiveReleases(t *testing.T) {
	g, me, _ := lonaTable(t)
	spell := game.Card{Name: "New Card", TypeLine: "Sorcery", ManaCost: "{1}{B}", Printed: reprinted(4)}
	if _, err := castWithPool(t, g, me, spell, "{B}", "B"); err == nil {
		t.Fatal("a card printed in four releases was reduced")
	}
}

func TestLonaRefusesAColourThatIsNotOne(t *testing.T) {
	g, me, _ := lonaTable(t)
	spell := game.Card{Name: "Reprint", TypeLine: "Sorcery", ManaCost: "{1}{B}", Printed: reprinted(9)}
	if _, err := castWithPool(t, g, me, spell, "{C}{B}", "X"); err == nil {
		t.Fatal("reduction_color \"X\" was accepted")
	}
}

func TestLonaGrowsForEachReprintedNonlandPermanent(t *testing.T) {
	g, me, lona := lonaTable(t)
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Rock", TypeLine: "Artifact", Printed: reprinted(12), Owner: me.ID, Controller: me.ID})
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Land", TypeLine: "Land", Printed: reprinted(30), Owner: me.ID, Controller: me.ID})
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Fresh Rock", TypeLine: "Artifact", Printed: reprinted(1), Owner: me.ID, Controller: me.ID})
	g.BumpLayerVersionForTest()
	c, ok := effectstest.BattlefieldCard(g, lona)
	if !ok {
		t.Fatal("Lona missing")
	}
	var p, tough int
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	g.ReadSnapshot(func() {
		cc, _ := g.LookupCardForEffect(c.InstanceID)
		p, tough = cc.CurrentPower(), cc.CurrentToughness()
	})
	if p != 2 || tough != 2 {
		t.Errorf("Lona is %d/%d, want 2/2 (one reprinted nonland permanent; the land and the new card don't count)", p, tough)
	}
}

func TestLonaAsksOnlyWhenTheCostHasTwoColours(t *testing.T) {
	g, me, _ := lonaTable(t)
	var two, one []string
	g.ReadSnapshot(func() {
		two = g.ChosenReductionColorsForEffect(me.ID, game.Card{Name: "Gold", ManaCost: "{1}{W}{U}", Printed: reprinted(6)}, game.ZoneHand)
		one = g.ChosenReductionColorsForEffect(me.ID, game.Card{Name: "Mono", ManaCost: "{1}{G}", Printed: reprinted(6)}, game.ZoneHand)
	})
	if len(two) != 2 || two[0] != "W" || two[1] != "U" {
		t.Errorf("two-colour options = %v, want [W U]", two)
	}
	if one != nil {
		t.Errorf("a one-colour cost needs no question, got %v", one)
	}
}
