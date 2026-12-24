package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// voracious_tome_skimmer_autotap_test.go — #7740. Voracious Tome-Skimmer
// {U/B}{U/B}{U/B} held while a {3}{U/B} or {3}{B} is auto-tapped from two
// Swamps, two Islands, two Mountains and a spare generic source that is
// not a basic (Arena of Glory, Great Furnace, Phyrexian Tower). Both
// Mountains and the spare source pay the generic, one U/B land pays the
// colour, and three U/B lands are left for the held card: the same four
// taps as two U/B lands and two Mountains.

const (
	tomeSkimmerOracle = "25b0876e-c995-486e-8536-6e68b76b9c86"
	arenaGloryOracle  = "63dfe794-5f56-41ec-9883-5523b41cc3e0"
	greatFurnaceOrcl  = "f4819061-b0b5-48ab-af7b-6525c3d2eab7"
	phyrexTowerOracle = "1861e642-21d5-4232-89f3-b5557f2946c1"
)

func tomeSkimmerBoard(t *testing.T, spareName, spareType, spareOracle string) (*game.Game, *game.Player, []uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	var ub []uuid.UUID
	for _, sub := range []string{"Swamp", "Swamp", "Island", "Island"} {
		ub = append(ub, effectstest.BlbB1Push(g, me.ID, sub, "Basic Land — "+sub, "", 0, 0))
	}
	for range 2 {
		effectstest.BlbB1Push(g, me.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	}
	spare := effectstest.BlbB1Push(g, me.ID, spareName, spareType, spareOracle, 0, 0)
	me.Hand.PushTop(game.Card{
		InstanceID: uuid.New(), Name: "Voracious Tome-Skimmer", TypeLine: "Creature — Faerie Rogue",
		OracleID: tomeSkimmerOracle, ManaCost: "{U/B}{U/B}{U/B}", Power: 2, Toughness: 3,
		Owner: me.ID, Controller: me.ID,
	})
	return g, me, ub, spare
}

func TestAutoTapLeavesTheTomeSkimmerItsThreeUBLands(t *testing.T) {
	spares := []struct{ name, typ, oracle string }{
		{"Arena of Glory", "Land", arenaGloryOracle},
		{"Great Furnace", "Artifact Land", greatFurnaceOrcl},
		{"Phyrexian Tower", "Legendary Land", phyrexTowerOracle},
	}
	for _, sp := range spares {
		for _, cost := range []string{"{3}{U/B}", "{3}{B}"} {
			t.Run(sp.name+" "+cost, func(t *testing.T) {
				g, me, ub, _ := tomeSkimmerBoard(t, sp.name, sp.typ, sp.oracle)
				spell := effectstest.HandSpell(me, "Paid Sorcery", "Sorcery", cost)
				if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
					t.Fatalf("cast refused: %v", err)
				}
				left := 0
				for _, id := range ub {
					if c := effectstest.FindBattlefieldCardByID(g, id); c != nil && !c.Tapped {
						left++
					}
				}
				if left != 3 {
					t.Errorf("%d U/B lands untapped after %s beside %s, want 3 for the held Tome-Skimmer", left, cost, sp.name)
				}
			})
		}
	}
}

// #6690 unchanged: with nothing held, the plain lands pay before Arena.
func TestAutoTapPaysPlainLandsBeforeArenaOfGloryWithNothingHeld(t *testing.T) {
	g, me, _, arena := tomeSkimmerBoard(t, "Arena of Glory", "Land", arenaGloryOracle)
	me.Hand.Cards = nil
	spell := effectstest.HandSpell(me, "Paid Sorcery", "Sorcery", "{3}{B}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast refused: %v", err)
	}
	if c := effectstest.FindBattlefieldCardByID(g, arena); c == nil || c.Tapped {
		t.Error("Arena of Glory was tapped with no held card at stake")
	}
}

// Seed 7900002, round 10: Helm of the Ghastlord {3}{U/B} on a Bear, with
// Swamp, Mystic Sanctuary, Takenuma, Snow-Covered Island, two Mountains,
// Arena of Glory, Great Furnace, Phyrexian Tower and a Treasure. Three of
// the four U/B lands are left for the Tome-Skimmer, and the Treasure stays.
func TestHelmOfTheGhastlordLeavesTheTomeSkimmerItsLands(t *testing.T) {
	for _, full := range []bool{false, true} {
		name := "basics and Arena"
		if full {
			name = "the seed's board"
		}
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			var ub []uuid.UUID
			push := func(n, typ, oracle string) uuid.UUID {
				return effectstest.BlbB1Push(g, me.ID, n, typ, oracle, 0, 0)
			}
			var treasure uuid.UUID
			if full {
				ub = append(ub, push("Swamp", "Basic Land — Swamp", ""),
					push("Mystic Sanctuary", "Land — Island", "17b60106-a4c7-410a-8ac3-ec8e74e29a7c"),
					push("Takenuma, Abandoned Mire", "Legendary Land", "ac2dd694-d2f1-4025-8400-12332bdc882a"),
					push("Snow-Covered Island", "Basic Snow Land — Island", ""))
				push("Mountain", "Basic Land — Mountain", "")
				push("Mountain", "Basic Land — Mountain", "")
				push("Arena of Glory", "Land", arenaGloryOracle)
				push("Great Furnace", "Artifact Land", greatFurnaceOrcl)
				push("Phyrexian Tower", "Legendary Land", phyrexTowerOracle)
				treasure = effectstest.PushTreasure(g, me)
			} else {
				for _, sub := range []string{"Swamp", "Swamp", "Island", "Island"} {
					ub = append(ub, push(sub, "Basic Land — "+sub, ""))
				}
				push("Mountain", "Basic Land — Mountain", "")
				push("Mountain", "Basic Land — Mountain", "")
				push("Arena of Glory", "Land", arenaGloryOracle)
			}
			bear := effectstest.BlbB1Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
			me.Hand.PushTop(game.Card{
				InstanceID: uuid.New(), Name: "Voracious Tome-Skimmer", TypeLine: "Creature — Faerie Rogue",
				OracleID: tomeSkimmerOracle, ManaCost: "{U/B}{U/B}{U/B}", Power: 2, Toughness: 3,
				Owner: me.ID, Controller: me.ID,
			})
			helm := uuid.New()
			me.Hand.PushTop(game.Card{
				InstanceID: helm, Name: "Helm of the Ghastlord", TypeLine: "Enchantment — Aura",
				OracleID: "66fa528f-0e3a-450f-9035-1ba5a8a921e6", ManaCost: "{3}{U/B}",
				Owner: me.ID, Controller: me.ID,
			})
			if err := g.CastSpell(me.ID, helm, game.CastSpellParams{Strict: true, AutoTap: true, Targets: effectstest.CardRefs(bear)}); err != nil {
				t.Fatalf("Helm refused: %v", err)
			}
			left := 0
			for _, id := range ub {
				if c := effectstest.FindBattlefieldCardByID(g, id); c != nil && !c.Tapped {
					left++
				}
			}
			if left != 3 {
				t.Errorf("%d U/B lands untapped after Helm, want 3 for the held Tome-Skimmer", left)
			}
			if full && effectstest.FindBattlefieldCardByID(g, treasure) == nil {
				t.Error("the Treasure was spent")
			}
		})
	}
}
