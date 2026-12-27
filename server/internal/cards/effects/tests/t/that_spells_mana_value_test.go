package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "That spell's mana value" for a spell that left the stack before the cast
// trigger resolved: the spell as it last existed there, its chosen X included
// (CR 202.3e, CR 608.2h, #8897).

const (
	thatSpellManaplasmOracle     = "9061e2ae-7385-494a-a511-0b6531d1fe0e"
	thatSpellEndrekSahrOracle    = "47a0079f-3544-45bc-a32a-bd93844c8c43"
	thatSpellSharkTyphoonOracle  = "8c0520fa-276b-4d21-b4a9-dce1fce59f6b"
	thatSpellArchaeologistOracle = "6299d18e-a6a7-414c-85c0-d57a8e7d2627"
)

func thatSpellCounter(t *testing.T, g *game.Game, spell game.TargetRef) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.CounterTargetForEffect(spell.ID); err != nil {
			t.Fatalf("counter: %v", err)
		}
	})
	if z := g.FindCardZoneForEffect(spell.ID); z == nil || z.Kind != game.ZoneGraveyard {
		t.Fatal("setup: the spell was not countered")
	}
}

func TestAlchemistsTalentReadsACounteredSpellsX(t *testing.T) {
	for _, countered := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		talent := effectstest.PushClass(g, me.ID, "Alchemist's Talent", "Enchantment — Class", effectstest.AlchemistsTalentOracle)
		effectstest.AdvanceToMain(t, g)
		for i, mana := range []string{"{1}{R}", "{4}{R}"} {
			if err := effectstest.LevelUpTo(t, g, me.ID, talent, i, mana); err != nil {
				t.Fatal(err)
			}
		}
		effectstest.CrackATreasureFor(t, g, me, "R")
		effectstest.FloatForTest(g, me, "RRRR")
		life := opp.Life
		spell := effectstest.CastFromHandForTest(t, g, me, "X Spell", "Sorcery", "{X}{R}", "", game.CastSpellParams{Strict: true, XValue: 4})
		if countered {
			thatSpellCounter(t, g, game.TargetRef{Kind: game.TargetCard, ID: spell})
		}
		effectstest.PassPriorityAroundTable(t, g)
		if d := life - opp.Life; d != 5 {
			t.Errorf("countered %v: %d damage, want 5 (X = 4)", countered, d)
		}
	}
}

func TestManaplasmReadsACounteredSpellsX(t *testing.T) {
	for _, countered := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		plasm := effectstest.B12Push(g, me.ID, "Manaplasm", "Creature — Ooze", thatSpellManaplasmOracle, 1, 1)
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatForTest(g, me, "RRRRR")
		spell := effectstest.CastFromHandForTest(t, g, me, "X Spell", "Sorcery", "{X}{R}", "", game.CastSpellParams{Strict: true, XValue: 4})
		if countered {
			thatSpellCounter(t, g, game.TargetRef{Kind: game.TargetCard, ID: spell})
		}
		effectstest.PassPriorityAroundTable(t, g)
		if p, tough := effectstest.PtOf(t, g, plasm); p != 6 || tough != 6 {
			t.Errorf("countered %v: Manaplasm is %d/%d, want 6/6 (X = 4)", countered, p, tough)
		}
	}
}

// A creature spell countered in response still makes Thrulls for its mana
// value, X or none.
func TestEndrekSahrReadsACounteredSpellsManaValue(t *testing.T) {
	for _, countered := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Endrek Sahr, Master Breeder", "Legendary Creature — Human Wizard", thatSpellEndrekSahrOracle, 2, 2)
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatForTest(g, me, "GGGG")
		spell := effectstest.CastFromHandForTest(t, g, me, "X Hydra", "Creature — Hydra", "{X}{G}{G}", "", game.CastSpellParams{Strict: true, XValue: 2})
		if countered {
			thatSpellCounter(t, g, game.TargetRef{Kind: game.TargetCard, ID: spell})
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountBattlefieldNamed(g, me.ID, "Thrull"); n != 4 {
			t.Errorf("countered %v: %d Thrulls, want 4 (X = 2)", countered, n)
		}
	}
}

// An X spell counts its X, on the stack or countered from it, for the cards
// that read the spell with a lookup of their own.
func TestSharkTyphoonReadsACounteredSpellsX(t *testing.T) {
	for _, countered := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Shark Typhoon", "Enchantment", thatSpellSharkTyphoonOracle, 0, 0)
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatForTest(g, me, "RRRRR")
		spell := effectstest.CastFromHandForTest(t, g, me, "X Spell", "Sorcery", "{X}{R}", "", game.CastSpellParams{Strict: true, XValue: 4})
		if countered {
			thatSpellCounter(t, g, game.TargetRef{Kind: game.TargetCard, ID: spell})
		}
		effectstest.PassPriorityAroundTable(t, g)
		shark := effectstest.FindBattlefieldByName(g, "Shark")
		if p, tough := effectstest.PtOf(t, g, shark); p != 5 || tough != 5 {
			t.Errorf("countered %v: the Shark is %d/%d, want 5/5 (X = 4)", countered, p, tough)
		}
	}
}

func TestPassionateArchaeologistReadsASpellsX(t *testing.T) {
	for _, countered := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Push(g, me.ID, "Passionate Archaeologist", "Legendary Enchantment — Background", thatSpellArchaeologistOracle, 0, 0)
		commander := game.Card{Name: "Test Commander", TypeLine: "Legendary Creature — Human", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, IsCommander: true}
		commander.InstanceID = uuid.New()
		effectstest.PushBattlefieldCardWithTimestamp(g, commander)
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatForTest(g, me, "RRRRR")
		id := uuid.New()
		g.WithWriteLock(func() {
			c := game.Card{InstanceID: id, Name: "X Spell", TypeLine: "Sorcery", ManaCost: "{X}{R}", Owner: me.ID, Controller: me.ID}
			g.Exile.PushTop(c)
			g.GrantCastPermissionToCardsForEffect(game.CastPermission{Player: me.ID, Zone: game.ZoneExile, Duration: g.UntilEndOfTurnDuration()}, []game.Card{c})
		})
		life := opp.Life
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 4, FromZone: "exile"}); err != nil {
			t.Fatal(err)
		}
		effectstest.PickPlayer(t, g, me.ID, opp.ID)
		if countered {
			thatSpellCounter(t, g, game.TargetRef{Kind: game.TargetCard, ID: id})
		}
		effectstest.PassPriorityAroundTable(t, g)
		if d := life - opp.Life; d != 5 {
			t.Errorf("countered %v: %d damage, want 5 (X = 4)", countered, d)
		}
	}
}
