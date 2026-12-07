package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const tlDrOracle = "071de5f6-4b88-421c-847c-14efa774268d"

// tlDrCreature puts an opponent's creature onto the battlefield with the
// importer's stamp for its text.
func tlDrCreature(g *game.Game, name, typeLine, oracle string, keywordsOnly game.PrintedFact, keywords ...string) uuid.UUID {
	opp := g.Seats[1]
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID,
		Keywords: keywords, KeywordsOnlyText: keywordsOnly,
	})
}

// tlDrCast casts TL;DR at the target and resolves it; it reports whether
// the target was exiled.
func tlDrCast(t *testing.T, g *game.Game, target uuid.UUID) bool {
	t.Helper()
	effectstest.B06AddMana(g.Seats[0], "B", "B")
	effectstest.CastCatalogSpell(t, g, "TL;DR", "Instant", tlDrOracle, effectstest.CardRefs(target))
	effectstest.PassPriorityAroundTable(t, g)
	return g.Exile.Contains(target)
}

func TestTLDRExilesACreatureWithAnAbilityOtherThanKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	target := tlDrCreature(g, "Elvish Visionary", "Creature — Elf Shaman", "", game.PrintedNo)
	if !tlDrCast(t, g, target) {
		t.Error("a creature with a triggered ability was not exiled")
	}
}

func TestTLDRSparesAKeywordOnlyCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	target := tlDrCreature(g, "Serra Angel", "Creature — Angel", "", game.PrintedYes, "flying", "vigilance")
	if tlDrCast(t, g, target) {
		t.Error("a creature with only keywords was exiled")
	}
}

func TestTLDRReadsAGrantedAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Cryptolith Rite", TypeLine: "Enchantment",
		OracleID: effectstest.OracleByName("Cryptolith Rite"), Owner: g.Seats[1].ID, Controller: g.Seats[1].ID,
	})
	target := tlDrCreature(g, "Serra Angel", "Creature — Angel", "", game.PrintedYes, "flying", "vigilance")
	if !tlDrCast(t, g, target) {
		t.Error("a creature granted a mana ability was not exiled")
	}
}

func TestTLDRSparesACreatureThatLostItsAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Humility", TypeLine: "Enchantment",
		OracleID: effectstest.OracleByName("Humility"), Owner: g.Seats[1].ID, Controller: g.Seats[1].ID,
	})
	target := tlDrCreature(g, "Elvish Visionary", "Creature — Elf Shaman", "", game.PrintedNo)
	if tlDrCast(t, g, target) {
		t.Error("a creature with no abilities left was exiled")
	}
}

func TestTLDRReadsAnUnstampedCardByItsCatalogAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	vanilla := tlDrCreature(g, "Grizzly Bears", "Creature — Bear", "", game.PrintedUnknown)
	if tlDrCast(t, g, vanilla) {
		t.Error("an unstamped creature with no catalog ability was exiled")
	}
	raker := tlDrCreature(g, "Mind Raker", "Creature — Eldrazi Processor", effectstest.OracleByName("Mind Raker"), game.PrintedUnknown)
	if !tlDrCast(t, g, raker) {
		t.Error("an unstamped catalog creature with a triggered ability was not exiled")
	}
}

func TestTLDRReadsALandCreaturesIntrinsicManaAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	target := tlDrCreature(g, "Dryad Arbor", "Land Creature — Forest Dryad", "", game.PrintedYes)
	if !tlDrCast(t, g, target) {
		t.Error("a Forest creature (CR 305.6) was not exiled")
	}
}
