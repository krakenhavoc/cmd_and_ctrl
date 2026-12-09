package testsav

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// banned_eldraine_card_test.go — S82 GAP11 batch k002 (#6479, seam
// S11-02): Banned Eldraine Card becomes the card its paid branch names, for
// the rest of the game in all zones, through the real engine.

const (
	bannedEldraineOracle  = "196becd7-6872-4955-8fce-75bf879e7585"
	bannedEldraineFamilar = "a7dc2e62-1c50-4ed7-b71f-2d782a447a5e"
	bannedEldraineEscape  = "45a8c126-5396-4736-a37e-460a50706a98"
	bannedEldraineClover  = "370d67f6-8d43-46ca-ae6c-00799bb0bd0c"
	bannedEldraineSanct   = "17b60106-a4c7-410a-8ac3-ec8e74e29a7c"
)

func bannedEldraineGame(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	effectstest.WithSeam1102CardPool(t,
		game.Card{Name: "Cauldron Familiar", OracleID: bannedEldraineFamilar, TypeLine: "Creature — Cat", ManaCost: "{B}", Colors: []string{"B"}, Power: 1, Toughness: 1, PrintedPTKnown: true},
		game.Card{Name: "Escape to the Wilds", OracleID: bannedEldraineEscape, TypeLine: "Sorcery", ManaCost: "{3}{R}{G}", Colors: []string{"R", "G"}},
		game.Card{Name: "Lucky Clover", OracleID: bannedEldraineClover, TypeLine: "Artifact", ManaCost: "{2}"},
		game.Card{Name: "Mystic Sanctuary", OracleID: bannedEldraineSanct, TypeLine: "Land — Island", ProducedMana: []string{"U"}},
	)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat]
}

func castBannedEldraine(t *testing.T, g *game.Game, me *game.Player, branch int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Banned Eldraine Card", TypeLine: "Sorcery", ManaCost: "{1}",
		OracleID: bannedEldraineOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{CostBranch: &branch}); err != nil {
		t.Fatalf("cast with branch %d: %v", branch, err)
	}
	return id
}

func bannedEldraineCard(g *game.Game, id uuid.UUID) (game.Card, game.ZoneKind) {
	var out game.Card
	var zone game.ZoneKind
	g.WithWriteLock(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			zone = z.Kind
			for _, c := range z.Cards {
				if c.InstanceID == id {
					out = c
				}
			}
		}
	})
	return out, zone
}

func TestBannedEldraineCardIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, bannedEldraineOracle, "Banned Eldraine Card")
}

func TestBannedEldraineCardBecomesCauldronFamiliarInEveryZone(t *testing.T) {
	g, me := bannedEldraineGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	before := effectstest.LifeOf(g, opp.ID)
	id := castBannedEldraine(t, g, me, 0)
	if c, zone := bannedEldraineCard(g, id); zone != game.ZoneStack || c.Name != "Cauldron Familiar" || !c.IsCreature() {
		t.Fatalf("on the stack it is %q in %s, want the Cauldron Familiar creature spell", c.Name, zone)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c, zone := bannedEldraineCard(g, id)
	if zone != game.ZoneBattlefield || c.Name != "Cauldron Familiar" || c.Power != 1 {
		t.Fatalf("resolved as %q (%d) in %s", c.Name, c.Power, zone)
	}
	if got := effectstest.LifeOf(g, opp.ID); got != before-1 {
		t.Errorf("Cauldron Familiar's entry: opponent %d -> %d", before, got)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, id); err != nil {
		t.Fatal(err)
	}
	if c, zone = bannedEldraineCard(g, id); zone != game.ZoneGraveyard || c.Name != "Cauldron Familiar" || c.OracleID != bannedEldraineFamilar {
		t.Fatalf("in the graveyard it is %q (%s), want Cauldron Familiar for the rest of the game", c.Name, c.OracleID)
	}
}

func TestBannedEldraineCardAsLuckyCloverStaysItInHand(t *testing.T) {
	g, me := bannedEldraineGame(t)
	id := castBannedEldraine(t, g, me, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if c, zone := bannedEldraineCard(g, id); zone != game.ZoneBattlefield || c.Name != "Lucky Clover" || !c.IsArtifact() {
		t.Fatalf("resolved as %q in %s", c.Name, zone)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, id); err != nil {
		t.Fatal(err)
	}
	c, zone := bannedEldraineCard(g, id)
	if zone != game.ZoneHand || c.Name != "Lucky Clover" || c.ManaCost != "{2}" {
		t.Fatalf("in hand it is %q %q, want Lucky Clover {2}", c.Name, c.ManaCost)
	}
	// Recast from hand it is Lucky Clover with no additional cost.
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("recasting the Lucky Clover: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, zone = bannedEldraineCard(g, id); zone != game.ZoneBattlefield || c.Name != "Lucky Clover" {
		t.Fatalf("recast resolved as %q in %s", c.Name, zone)
	}
}

func TestBannedEldraineCardAsEscapeToTheWildsResolvesAndStaysIt(t *testing.T) {
	g, me := bannedEldraineGame(t)
	for range 5 {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", ManaCost: "{U}", Owner: me.ID, Controller: me.ID})
	}
	id := castBannedEldraine(t, g, me, 1)
	exiled := g.Exile.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.Exile.Size(); got != exiled+5 {
		t.Errorf("exile %d -> %d, want the top five cards of the library", exiled, got)
	}
	if c, zone := bannedEldraineCard(g, id); zone != game.ZoneGraveyard || c.Name != "Escape to the Wilds" {
		t.Fatalf("after resolving it is %q in %s", c.Name, zone)
	}
}

func TestBannedEldraineCardAsMysticSanctuaryEntersAsALand(t *testing.T) {
	g, me := bannedEldraineGame(t)
	id := castBannedEldraine(t, g, me, 4)
	effectstest.PassPriorityAroundTable(t, g)
	c, zone := bannedEldraineCard(g, id)
	if zone != game.ZoneBattlefield || c.Name != "Mystic Sanctuary" || !c.IsLand() {
		t.Fatalf("resolved as %q in %s", c.Name, zone)
	}
	if !c.Tapped {
		t.Error("Mystic Sanctuary entered untapped with no other Islands")
	}
}

func TestBannedEldraineCardNeedsABranch(t *testing.T) {
	g, me := bannedEldraineGame(t)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Banned Eldraine Card", TypeLine: "Sorcery", ManaCost: "{1}",
		OracleID: bannedEldraineOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); !errors.Is(err, game.ErrCostBranch) {
		t.Errorf("cast with no branch: %v, want ErrCostBranch", err)
	}
	branch := 1
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, CostBranch: &branch}); err == nil {
		t.Error("cast for {1} plus {3}{R}{G} with an empty mana pool")
	}
}
