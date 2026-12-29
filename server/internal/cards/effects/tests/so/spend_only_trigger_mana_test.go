package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// spend_only_trigger_mana_test.go — #9793 (bot284): a source-restricted
// spell and triggered mana. Wild Growth's "Whenever enchanted land is
// tapped for mana, its controller adds an additional {G}" is a triggered
// mana ability of the Aura (CR 605.1b), so its {G} is produced by Wild
// Growth, not by the Forest (CR 106.4, the source of mana is the source of
// the ability that produced it). Imperiosaur's "Spend only mana produced by
// basic lands" can't spend it. The auto-tapper's plan counted it beside the
// Forest's own {G}, so three Forests and a Wild Growth offered Imperiosaur,
// and the payment refused it: a bot seat re-picked the cast until it was
// forced to pass, losing the rest of its main phase (Garruk's Oathbreaker
// deck, seeds 2840103 turn 8 and 2840600 turn 3).

const wildGrowthOracle = "706ae742-1807-44b7-a4fa-f2e26f61519a"

// pushWildGrowthOn puts a Wild Growth on `host`, as if it had resolved.
func pushWildGrowthOn(g *game.Game, owner *game.Player, host uuid.UUID) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(game.Card{
		InstanceID: id, Name: "Wild Growth", TypeLine: "Enchantment — Aura", OracleID: wildGrowthOracle,
		Owner: owner.ID, Controller: owner.ID,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host},
	})
	return id
}

// Three Forests, one under Wild Growth, make four green mana, but only
// three of it is produced by basic lands: Imperiosaur isn't offered, and
// its payment is refused with nothing tapped. A fourth Forest pays.
func TestImperiosaurDoesNotCountWildGrowthsMana(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	spell := effectstest.CatalogHandSpell(me, "Imperiosaur", "Creature — Dinosaur", imperiosaurOracle, "{2}{G}{G}")
	forests := effectstest.Basics(g, me, "Forest", 3)
	pushWildGrowthOn(g, me, forests[0])

	castAgreement(t, "three Forests and a Wild Growth", g, me, opp, spell, false)
	if n := effectstest.TappedCount(t, g, forests); n != 0 {
		t.Fatalf("a refused cast tapped %d Forests", n)
	}

	effectstest.Basics(g, me, "Forest", 1)
	castAgreement(t, "four Forests and a Wild Growth", g, me, opp, spell, true)
	if n := effectstest.TappedCount(t, g, forests); n != 3 {
		t.Errorf("%d of the first three Forests tapped, want all three", n)
	}
}

// The guard: a spell with no source restriction still counts Wild
// Growth's {G}, so three Forests and the Aura pay a four-mana creature.
func TestWildGrowthStillPaysAnUnrestrictedSpell(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	spell := effectstest.CatalogHandSpell(me, "Grizzly Bears", "Creature — Bear", "", "{2}{G}{G}")
	forests := effectstest.Basics(g, me, "Forest", 3)
	pushWildGrowthOn(g, me, forests[0])
	castAgreement(t, "three Forests and a Wild Growth, no restriction", g, me, opp, spell, true)
}
