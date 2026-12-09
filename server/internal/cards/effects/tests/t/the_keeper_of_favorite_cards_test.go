package testst

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_keeper_of_favorite_cards_test.go — S82 seam S10-20 (#6479).

const keeperOracle = "f58ed542-11cb-421a-a635-ab37cc19dc66"

// keeperTable casts The Keeper for seat 0, names `name` for its entry trigger
// and returns the game.
func keeperTable(t *testing.T, name string) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		"bears":  {Name: "Grizzly Bears", Text: ""},
		"bolt":   {Name: "Lightning Bolt", Text: "Lightning Bolt deals 3 damage to any target."},
		"forest": {Name: "Forest", Land: true},
	})
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	keeper := effectstest.PaCast(t, g, "The Keeper of Favorite Cards", "Legendary Creature — Human Soldier", "{2}{W}", keeperOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, name)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, keeper
}

func keeperPower(g *game.Game, id uuid.UUID) int {
	var p int
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		p = effectstest.BattlefieldCardFor(g, id).CurrentPower()
	})
	return p
}

func TestTheKeeperAddsAFavoriteAndPumpsCreaturesWithThatName(t *testing.T) {
	g, me, opp, _ := keeperTable(t, "grizzly bears")
	var favs []string
	g.ReadSnapshot(func() { favs = g.FavoritesForEffect(me.ID) })
	if !slices.Equal(favs, []string{"Grizzly Bears"}) {
		t.Fatalf("favorites %v, want [Grizzly Bears]", favs)
	}
	mine := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	other := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Runeclaw Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	if keeperPower(g, mine) != 3 || keeperPower(g, theirs) != 3 {
		t.Errorf("favorite creatures' power %d / %d, want 3 / 3", keeperPower(g, mine), keeperPower(g, theirs))
	}
	if keeperPower(g, other) != 2 {
		t.Errorf("a creature that is no favorite has power %d, want 2", keeperPower(g, other))
	}
}

func TestTheKeeperRefusesALandName(t *testing.T) {
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{"forest": {Name: "Forest", Land: true}})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PaCast(t, g, "The Keeper of Favorite Cards", "Legendary Creature — Human Soldier", "{2}{W}", keeperOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == me.ID {
			if err := g.ResolveCardNameChoice(c.ID, me.ID, "Forest"); err == nil {
				t.Fatal("a land card's name was accepted")
			}
			return
		}
	}
	t.Fatal("no card-name prompt")
}

func TestTheKeeperMakesASoldierForAFavoriteNoncreatureSpell(t *testing.T) {
	g, me, opp, _ := keeperTable(t, "Lightning Bolt")
	target := effectstest.Pr7Creature(g, opp.ID, "Target", 1)
	effectstest.CastCopyTarget(t, g, me, "Lightning Bolt", "Instant", effectstest.IncubBLightningBoltOracle,
		game.CastSpellParams{Targets: effectstest.CardTargets(target)})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldNamed(g, me.ID, "Soldier"); n != 1 {
		t.Fatalf("Soldier tokens = %d, want 1", n)
	}
	// A spell that is no favorite makes nothing.
	effectstest.CastCopyTarget(t, g, me, "Shock", "Instant", "", game.CastSpellParams{Targets: effectstest.CardTargets(target)})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldNamed(g, me.ID, "Soldier"); n != 1 {
		t.Fatalf("Soldier tokens = %d after a spell that is no favorite, want 1", n)
	}
}

// A favorite creature spell is not a noncreature spell.
func TestTheKeeperIgnoresAFavoriteCreatureSpell(t *testing.T) {
	g, me, _, _ := keeperTable(t, "Grizzly Bears")
	effectstest.PaCast(t, g, "Grizzly Bears", "Creature — Bear", "{1}{G}", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldNamed(g, me.ID, "Soldier"); n != 0 {
		t.Fatalf("a favorite creature spell made %d Soldiers", n)
	}
}
