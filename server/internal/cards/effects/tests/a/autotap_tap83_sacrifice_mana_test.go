package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap83_sacrifice_mana_test.go — tap83's audit of the
// sacrifice-for-mana sources beside the auto-tapper, on real rows:
// Ashnod's Altar, Phyrexian Altar, Phyrexian Tower, Krark-Clan Ironworks
// and Blood Pet. A sacrifice of another permanent is the player's choice
// (#1215), so the auto-tapper never makes one; the player activates the
// row by hand, from the move list, and the auto-tapper then spends what
// floats.

var (
	tap83AshnodsAltar   = tap74Source{"Ashnod's Altar", "Artifact", "4d18bcba-a346-445e-a182-6cc30b7e066d"}
	tap83PhyrexianAltar = tap74Source{"Phyrexian Altar", "Artifact", "8d02b297-97c4-4379-9862-0a462400f66f"}
	tap83Tower          = tap74Source{"Phyrexian Tower", "Legendary Land", "1861e642-21d5-4232-89f3-b5557f2946c1"}
	tap83Ironworks      = tap74Source{"Krark-Clan Ironworks", "Artifact", "68e1f7e0-a9b3-437f-8086-0c0cb85f2880"}
	tap83BloodPet       = tap74Source{"Blood Pet", "Creature — Thrull", "e05c6c80-a91a-45e0-b991-0014fd5a6472"}
	tap83Bear           = tap74Source{"Test Bear", "Creature — Bear", ""}
)

func tap83Present(g *game.Game, id uuid.UUID) bool {
	return effectstest.FindBattlefieldCardByID(g, id) != nil
}

// tap83ManaMoves are the move list's activate_mana_ability moves from
// `source`.
func tap83ManaMoves(g *game.Game, me *game.Player, source uuid.UUID) []legal.Move {
	var out []legal.Move
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeActivateManaAbility && m.Source == source {
			out = append(out, m)
		}
	}
	return out
}

// No altar, tower or Ironworks pays a cost by sacrificing another
// permanent: a Forest beside one of them and a creature (or Sol Ring)
// does not pay {1}{G}, the cast is refused, and nothing is sacrificed.
func TestTap83NoSacrificeOutletPaysOnItsOwn(t *testing.T) {
	for _, tc := range []struct {
		outlet, fodder tap74Source
	}{
		{tap83AshnodsAltar, tap83Bear},
		{tap83PhyrexianAltar, tap83Bear},
		{tap83Ironworks, tap74MindStone},
	} {
		t.Run(tc.outlet.name, func(t *testing.T) {
			g, me, ids := tap74Board(t, tap74Forest, tc.outlet, tc.fodder)
			a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{2}{G}", "")
			if tc.fodder == tap74MindStone {
				// Mind Stone makes {C}: with the Forest, two of three.
				a = effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{3}{G}", "")
			}
			if tap74Offered(g, me, a) {
				t.Error("the move list offers a cast only a sacrifice pays")
			}
			err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true})
			if err == nil {
				t.Error("the cast was paid")
			}
			if !tap83Present(g, ids[tc.fodder.name]) {
				t.Errorf("the auto-tapper sacrificed %s for mana", tc.fodder.name)
			}
		})
	}
}

// Phyrexian Tower's plain {T}: Add {C} pays a generic; its sacrifice row
// is never taken. A {B} with the Tower and a creature is refused.
func TestTap83PhyrexianTowerPaysWithItsPlainRowOnly(t *testing.T) {
	g, me, ids := tap74Board(t, tap74Forest, tap83Tower, tap83Bear)
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{G}: %v", err)
	}
	if !tap74Tapped(g, ids["Phyrexian Tower"]) || !tap83Present(g, ids["Test Bear"]) {
		t.Error("want the Tower tapped for {C} and the creature kept")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v left", me.ManaPool)
	}

	g, me, ids = tap74Board(t, tap83Tower, tap83Bear)
	b := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{B}", "")
	if tap74Offered(g, me, b) {
		t.Error("the move list offers a {B} only the Tower's sacrifice pays")
	}
	_ = g.CastSpell(me.ID, b, game.CastSpellParams{Strict: true, AutoTap: true})
	if !tap83Present(g, ids["Test Bear"]) {
		t.Error("the Tower's sacrifice row was taken for a {B}")
	}
}

// Each outlet is offered by hand, one move per permanent it may
// sacrifice, and the mana it makes then pays a cast. Ashnod's Altar's
// {C}{C} and a Forest pay {2}{G}; Phyrexian Altar's {B} pays a {1}{B}
// with a Forest's {G} for the {1}.
func TestTap83AltarManaMadeByHandPaysTheCast(t *testing.T) {
	g, me, ids := tap74Board(t, tap74Forest, tap83AshnodsAltar, tap83Bear)
	moves := tap83ManaMoves(g, me, ids["Ashnod's Altar"])
	if len(moves) != 1 {
		t.Fatalf("%d Ashnod's Altar moves, want one (the creature)", len(moves))
	}
	if err := g.ActivateManaAbility(me.ID, ids["Ashnod's Altar"], 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{ids["Test Bear"]}}); err != nil {
		t.Fatalf("Ashnod's Altar: %v", err)
	}
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{2}{G}", "")
	if !tap74Offered(g, me, a) {
		t.Fatalf("{2}{G} not offered with {C}{C} floating and a Forest (pool %v)", me.ManaPool)
	}
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2}{G}: %v", err)
	}
	if me.ManaPool.Total() != 0 || !tap74Tapped(g, ids["Forest"]) {
		t.Errorf("pool %v, Forest tapped %v: want the {C}{C} and the Forest spent", me.ManaPool, tap74Tapped(g, ids["Forest"]))
	}

	g, me, ids = tap74Board(t, tap74Forest, tap83PhyrexianAltar, tap83Bear)
	if err := g.ActivateManaAbility(me.ID, ids["Phyrexian Altar"], 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{ids["Test Bear"]}, Colors: []string{"B"}}); err != nil {
		t.Fatalf("Phyrexian Altar: %v", err)
	}
	if me.ManaPool.CountColor("B") != 1 {
		t.Fatalf("pool %v, want {B}", me.ManaPool)
	}
	b := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{1}{B}", "")
	if err := g.CastSpell(me.ID, b, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{B}: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v left", me.ManaPool)
	}
}

// Phyrexian Altar offers one move per creature, and none with no
// creature to sacrifice; Krark-Clan Ironworks offers its artifacts and
// itself (CR 602.2: a cost may sacrifice its own source).
func TestTap83SacrificeOutletMovesNameEachChoice(t *testing.T) {
	g, me, ids := tap74Board(t, tap83PhyrexianAltar)
	if n := len(tap83ManaMoves(g, me, ids["Phyrexian Altar"])); n != 0 {
		t.Errorf("%d Phyrexian Altar moves with no creature, want none", n)
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Test Bear", "Creature — Bear", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Test Wolf", "Creature — Wolf", "", false)
	if n := len(tap83ManaMoves(g, me, ids["Phyrexian Altar"])); n != 2 {
		t.Errorf("%d Phyrexian Altar moves with two creatures, want two", n)
	}

	g, me, ids = tap74Board(t, tap83Ironworks, tap74MindStone)
	if n := len(tap83ManaMoves(g, me, ids["Krark-Clan Ironworks"])); n != 2 {
		t.Errorf("%d Krark-Clan Ironworks moves (Mind Stone and itself), want two", n)
	}
}

// Blood Pet sacrifices itself for {B}, a sacrifice source like a
// Treasure (ADR 0136's thrift: dear, a last resort). A Swamp pays a {B}
// and the Pet stays; with no other {B} the Pet pays.
func TestTap83BloodPetIsALastResort(t *testing.T) {
	g, me, ids := tap74Board(t, tap82Swamp, tap83BloodPet)
	a := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{B}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{B}: %v", err)
	}
	if !tap83Present(g, ids["Blood Pet"]) {
		t.Error("Blood Pet was sacrificed where the Swamp pays")
	}
	g, me, ids = tap74Board(t, tap74Forest, tap83BloodPet)
	b := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{1}{B}", "")
	if err := g.CastSpell(me.ID, b, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{B}: %v", err)
	}
	if tap83Present(g, ids["Blood Pet"]) {
		t.Error("Blood Pet stayed though only it makes {B}")
	}
}

// The held-cards judge counts no outlet's mana: with a held {B}, a
// Swamp, a Forest and an Island pay {1}{G} with the Forest and the Island
// and keep the Swamp, Phyrexian Altar beside a creature or not.
func TestTap83HeldJudgeCountsNoAltarMana(t *testing.T) {
	g, me, ids := tap74Board(t, tap82Swamp, tap74Forest, tap82Island, tap83PhyrexianAltar, tap83Bear)
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
	b := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{B}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{G}: %v", err)
	}
	if tap74Tapped(g, ids["Swamp"]) {
		t.Error("the Swamp paid the {1}: the held {B} is left to the Altar")
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) || !tap83Present(g, ids["Test Bear"]) {
		t.Error("the held {B} is not offered, or the creature is gone")
	}
}

// Ashnod's Altar may sacrifice its controller's commander. The mana is
// made, and the commander ends in the command zone or the graveyard, as
// its owner chooses (CR 903.9a), never lost.
func TestTap83AltarSacrificingTheCommanderKeepsIt(t *testing.T) {
	g, me, ids := tap74Board(t, tap83AshnodsAltar)
	cmdr := effectstest.B36Commander(g, me.ID, "Test Commander")
	if err := g.ActivateManaAbility(me.ID, ids["Ashnod's Altar"], 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{cmdr}}); err != nil {
		t.Fatalf("Ashnod's Altar: %v", err)
	}
	if tap83Present(g, cmdr) {
		t.Fatal("the commander is still on the battlefield")
	}
	if me.ManaPool.Total() != 2 {
		t.Errorf("pool %v, want {C}{C}", me.ManaPool)
	}
	if effectstest.CommanderReturnPromptFor(g, me.ID) == nil {
		t.Error("no CR 903.9a prompt for the sacrificed commander")
	}
}

// Phyrexian Altar activated with no colour named asks for one: the
// creature is gone (the cost is paid, CR 605.3b), and the move list
// offers exactly the five colours.
func TestTap83PhyrexianAltarAsksForItsColour(t *testing.T) {
	g, me, ids := tap74Board(t, tap83PhyrexianAltar, tap83Bear)
	if err := g.ActivateManaAbility(me.ID, ids["Phyrexian Altar"], 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{ids["Test Bear"]}}); err != nil {
		t.Fatalf("Phyrexian Altar: %v", err)
	}
	if tap83Present(g, ids["Test Bear"]) {
		t.Error("the creature is still on the battlefield")
	}
	n := 0
	for _, m := range legal.EnumerateFor(g, me.ID) {
		switch m.Type {
		case "resolve_choice":
			n++
		case legal.TypeActivateManaAbility, "cast_spell":
			t.Errorf("move %q offered while the colour is owed", m.Label)
		}
	}
	if n != 5 {
		t.Errorf("%d colour answers, want five", n)
	}
}

// Ashnod's Altar's floating {C}{C} pays a {2}{G}'s generic before a land
// does, and the Island a held {U} needs stays untapped.
func TestTap83FloatingAltarManaKeepsAHeldCardsLand(t *testing.T) {
	g, me, ids := tap74Board(t, tap74Forest, tap82Island, tap83AshnodsAltar, tap83Bear)
	if err := g.ActivateManaAbility(me.ID, ids["Ashnod's Altar"], 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{ids["Test Bear"]}}); err != nil {
		t.Fatalf("Ashnod's Altar: %v", err)
	}
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{2}{G}", "")
	b := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2}{G}: %v", err)
	}
	if tap74Tapped(g, ids["Island"]) || me.ManaPool.Total() != 0 {
		t.Errorf("Island tapped %v, pool %v: want the {C}{C} and the Forest to pay", tap74Tapped(g, ids["Island"]), me.ManaPool)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Error("the held {U} is not offered")
	}
}

// Phyrexian Tower's plain {C} funds a Signet as any colourless land
// does, and its sacrifice row stays untaken: Tower → Dimir Signet pays
// {U}{B} with the creature kept.
func TestTap83PhyrexianTowerFundsASignetWithItsPlainRow(t *testing.T) {
	g, me, ids := tap74Board(t, tap83Tower, tap80DimirSignet, tap83Bear)
	a := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{U}{B}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{U}{B}: %v", err)
	}
	if !tap83Present(g, ids["Test Bear"]) || !tap74Tapped(g, ids["Dimir Signet"]) {
		t.Error("want the Signet funded by the Tower's {C} and the creature kept")
	}
}
