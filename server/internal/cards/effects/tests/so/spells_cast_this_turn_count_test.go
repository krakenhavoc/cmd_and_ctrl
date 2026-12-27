package testsso

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Spells you've cast this turn" counts each spell as it was when it became
// cast (CR 601.2i), wherever its card is now: an Adventure that resolved is a
// creature card in exile (CR 715.4), and a copy that was cast has ceased to
// exist (CR 707.10a).

const (
	castCountVeilOracle = "002965be-a36f-4a09-9ce0-c6535bca1703"
)

// castCountAdventure casts and resolves the Adventure half (a sorcery of
// `adventureColor`) of a creature card of `creatureColor` for the active player.
func castCountAdventure(t *testing.T, g *game.Game, creatureColor, adventureColor string) *game.Player {
	t.Helper()
	me, id := effectstest.HobA6HandAdventure(t, g, "",
		effectstest.HobA6Face("Test Shepherd", "Creature — Spirit", "{1}", 2, 2, creatureColor),
		effectstest.HobA6Face("Test Shadows", "Sorcery — Adventure", "{1}", 0, 0, adventureColor))
	effectstest.HobA6MustCast(t, g, me, id, 1, nil)
	effectstest.HobA6WentOnAnAdventure(t, g, id)
	return me
}

func TestThousandYearStormCountsAResolvedAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Thousand-Year Storm", "Enchantment", effectstest.B12ThousandYearStormOracle, 0, 0)
	castCountAdventure(t, g, "W", "B")
	before := opp.Life
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	if n := effectstest.SettleKeepingTarget(t, g, me.ID, opp.ID); n != 1 {
		t.Errorf("%d copies of Lightning Bolt, want 1 (the Adventure sorcery was cast before it)", n)
	}
	if opp.Life != before-6 {
		t.Errorf("life %d → %d, want -6", before, opp.Life)
	}
}

// Mizzix's Mastery and the copy of Shock it casts are both spells cast before
// the Bolt.
func TestThousandYearStormCountsACastCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	shock := effectstest.GyCard(me, "Shock", "Instant", "{R}", effectstest.ShockOracleForCopies)
	effectstest.CastMizzix(t, g, false, []game.TargetRef{{Kind: game.TargetCard, ID: shock}})
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.CastCopy(g, me.ID, effectstest.CopyOf(t, g, "Shock").InstanceID, false, effectstest.PlayerTarget(opp.ID)); err != nil {
		t.Fatalf("cast the copy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := g.CastTallyFor(me.ID).InstantSorcery; n != 2 {
		t.Fatalf("setup: %d instants and sorceries cast, want 2", n)
	}
	effectstest.B12Push(g, me.ID, "Thousand-Year Storm", "Enchantment", effectstest.B12ThousandYearStormOracle, 0, 0)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	if n := effectstest.SettleKeepingTarget(t, g, me.ID, opp.ID); n != 2 {
		t.Errorf("%d copies of Lightning Bolt, want 2 (Mizzix's Mastery and the cast copy of Shock)", n)
	}
}

// Veil of Summer reads the colour the spell had as it was cast, not the
// colour of the card in exile.
func TestVeilOfSummerReadsTheColourTheSpellWasCastWith(t *testing.T) {
	for _, tc := range []struct {
		creature, adventure string
		draws               int
	}{
		{"W", "B", 1},
		{"U", "R", 0},
	} {
		g := effectstest.NewCatalogGame(t)
		caster := castCountAdventure(t, g, tc.creature, tc.adventure)
		me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		if me.ID == caster.ID {
			t.Fatal("setup: Veil of Summer needs an opponent")
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
		veil := effectstest.CastFromHandForTest(t, g, me, "Veil of Summer", "Instant", "{G}", castCountVeilOracle, game.CastSpellParams{})
		hand := me.Hand.Size()
		effectstest.PassPriorityAroundTable(t, g)
		if !me.Graveyard.Contains(veil) {
			t.Fatal("setup: Veil of Summer did not resolve")
		}
		if d := me.Hand.Size() - hand; d != tc.draws {
			t.Errorf("an opponent cast a %s Adventure of a %s creature: drew %d, want %d", tc.adventure, tc.creature, d, tc.draws)
		}
	}
}

func TestHallOfOraclesCountsAResolvedAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	hall := effectstest.B12Push(g, me.ID, "Hall of Oracles", "Land", effectstest.AcHallOfOraclesOracle, 0, 0)
	bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	castCountAdventure(t, g, "W", "B")
	if err := g.ActivateCatalogAbility(me.ID, hall, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Errorf("Hall of Oracles after an Adventure sorcery: %v", err)
	}
}
