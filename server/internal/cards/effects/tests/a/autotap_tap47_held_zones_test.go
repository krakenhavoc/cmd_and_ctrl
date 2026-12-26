package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap47_held_zones_test.go — tap47 (#8165): the held-card judge
// read only the hand and the command zone. With a Mountain and three
// Islands, a {1} was paid with the Mountain when it came first in the
// board's order, and Faithless Looting's flashback {2}{R} in the graveyard
// could no longer be cast. A card cast out of the graveyard or exile is
// now weighed at the price that zone charges.

const tap47FaithlessLootingOracle = "3d6fa57a-aa53-4b5c-b8af-a7612c823117"

// tap47MountainBoard seats a Mountain and three Islands in seat 0's main
// phase, the Mountain first or last, with a {1} artifact in hand.
func tap47MountainBoard(t *testing.T, mountainFirst bool) (g *game.Game, me *game.Player, mountain, spell uuid.UUID) {
	t.Helper()
	g, me, _ = effectstest.SpendTable(t)
	pushMountain := func() {
		mountain = effectstest.PushCatalogPermanent(g, me.ID, "Mountain", "Basic Land — Mountain", "", false)
	}
	if mountainFirst {
		pushMountain()
	}
	for i := 0; i < 3; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	}
	if !mountainFirst {
		pushMountain()
	}
	spell = effectstest.HandSpell(me, "Trinket", "Artifact", "{1}")
	return g, me, mountain, spell
}

func tap47Graveyard(me *game.Player, name, typeLine, oracle, cost string) uuid.UUID {
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost,
		Owner: me.ID, Controller: me.ID})
	return id
}

// Either way round, an Island pays the {1}, and the flashback is cast.
func TestAutoTapKeepsTheMountainForAFlashbackInTheGraveyard(t *testing.T) {
	for _, mountainFirst := range []bool{true, false} {
		g, me, mountain, spell := tap47MountainBoard(t, mountainFirst)
		loot := tap47Graveyard(me, "Faithless Looting", "Sorcery", tap47FaithlessLootingOracle, "{R}")
		tap44Cast(t, g, me, spell, "the {1} artifact")
		assertTapped(t, g, mountain, false, "the Mountain")
		effectstest.ResolveTopOfStack(t, g)
		if err := g.CastSpell(me.ID, loot, game.CastSpellParams{Strict: true, AutoTap: true,
			FromZone: "graveyard", AlternativeCost: "flashback"}); err != nil {
			t.Errorf("mountain first %v: flashback after the artifact: %v", mountainFirst, err)
		}
	}
}

// A card in exile under a permission that casts it at its printed cost is
// weighed too.
func TestAutoTapKeepsTheMountainForAnImpulseDrawInExile(t *testing.T) {
	g, me, mountain, spell := tap47MountainBoard(t, true)
	bolt := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: bolt, Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	if !g.GrantCastPermissionOverCardForEffect(bolt, game.CastPermission{Player: me.ID, Zone: game.ZoneExile,
		Duration: g.UntilEndOfTurnDuration(), CastOnly: true}) {
		t.Fatal("no card to grant")
	}
	tap44Cast(t, g, me, spell, "the {1} artifact")
	assertTapped(t, g, mountain, false, "the Mountain")
}

// Guard: a red card in the graveyard with no way to be cast from there is
// not weighed, so the board's order still decides, as before.
//
// tap63 (#8560): the guards add a second Mountain and the card costs
// {R}{R}. With one Mountain the generic recruit now keeps it as the
// only {R} whether or not the card is weighed; with two, only weighing
// a {R}{R} keeps both, so the board order still shows which happened.
func TestAutoTapStillIgnoresAGraveyardCardWithNoGraveyardCast(t *testing.T) {
	g, me, mountain, spell := tap47MountainBoard(t, true)
	effectstest.PushCatalogPermanent(g, me.ID, "Mountain", "Basic Land — Mountain", "", false)
	tap47Graveyard(me, "Fireblast Echo", "Instant", "", "{R}{R}")
	tap44Cast(t, g, me, spell, "the {1} artifact")
	assertTapped(t, g, mountain, true, "the Mountain")
}

// Guard: nothing in the graveyard, the same.
func TestAutoTapWithAnEmptyGraveyardIsUnchanged(t *testing.T) {
	g, me, mountain, spell := tap47MountainBoard(t, true)
	effectstest.PushCatalogPermanent(g, me.ID, "Mountain", "Basic Land — Mountain", "", false)
	tap44Cast(t, g, me, spell, "the {1} artifact")
	assertTapped(t, g, mountain, true, "the Mountain")
}
