package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const wormholeWarpOracle = "0b1d9312-3fef-415b-8615-2ceaf54eb858"

func TestWormholeWarpIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(wormholeWarpOracle)
	if !ok {
		t.Fatal("Wormhole Warp is not registered")
	}
	if spec.Name != "Wormhole Warp" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// castWormholeWarp has `caster` cast Wormhole Warp at `target` and resolves
// it up to its offer.
func castWormholeWarp(t *testing.T, g *game.Game, caster *game.Player, target uuid.UUID) {
	t.Helper()
	effectstest.FloatForTest(g, caster, "CCR")
	id := uuid.New()
	g.WithWriteLock(func() {
		caster.Hand.PushTop(game.Card{InstanceID: id, Name: "Wormhole Warp", TypeLine: "Instant", ManaCost: "{2}{R}",
			OracleID: wormholeWarpOracle, Owner: caster.ID, Controller: caster.ID})
	})
	if err := g.CastSpell(caster.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(target)}); err != nil {
		t.Fatalf("cast Wormhole Warp: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// A seated sideboard: the creature is exiled, the sideboard is revealed at
// random until its nonland card, and its owner casts that card for free
// during the resolution. The land stays outside the game.
func TestWormholeWarpLetsThatPlayerCastTheirSideboardCardFree(t *testing.T) {
	bears := effectstest.OutsideCard("Grizzly Bears", "Creature — Bear")
	bears.ManaCost, bears.Power, bears.Toughness = "{1}{G}", 2, 2
	g := effectstest.NewSideboardCatalogGame(t, 4, effectstest.OutsideCard("Island", "Basic Land — Island"), bears)
	opp, me := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	castWormholeWarp(t, g, me, victim)
	if effects.OnBattlefield(g, victim) {
		t.Fatal("the target was not exiled")
	}
	c := effectstest.ResolutionCastOfferFor(g, opp.ID)
	if c == nil || len(c.DiscardOptions) != 1 {
		t.Fatalf("no single-card offer to the creature's controller: %+v", c)
	}
	card, zone, ok := g.ResolutionCastCandidateLocked(opp.ID, c.DiscardOptions[0])
	if !ok || zone != game.ZoneOutside || card.Name != "Grizzly Bears" {
		t.Fatalf("offered %q in %q, want Grizzly Bears outside the game", card.Name, zone)
	}
	for _, sc := range opp.SideboardCards() {
		if sc.Name == "Grizzly Bears" && !sc.KnownBy[me.ID] {
			t.Error("the revealed card is not known to the table")
		}
	}
	if err := effectstest.CastThroughResolutionCast(t, g, opp.ID, c.DiscardOptions[0], game.CastSpellParams{
		Strict: true, FromZone: string(game.ZoneOutside),
	}); err != nil {
		t.Fatalf("cast it free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.NamedOnBattlefield(g, "Grizzly Bears", opp.ID) != 1 {
		t.Error("the free Grizzly Bears did not resolve under its owner")
	}
	if names := effectstest.SideNamed(opp); len(names) != 1 || names[0] != "Island" {
		t.Errorf("sideboard %v, want the Island left outside", names)
	}
}

// Declining leaves the card outside the game.
func TestWormholeWarpDeclinedCardStaysOutside(t *testing.T) {
	bears := effectstest.OutsideCard("Grizzly Bears", "Creature — Bear")
	bears.ManaCost, bears.Power, bears.Toughness = "{1}{G}", 2, 2
	g := effectstest.NewSideboardCatalogGame(t, 4, bears)
	opp, me := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	castWormholeWarp(t, g, me, victim)
	effectstest.DeclineResolutionCast(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if names := effectstest.SideNamed(opp); len(names) != 1 || names[0] != "Grizzly Bears" {
		t.Errorf("sideboard %v, want the declined card still outside", names)
	}
	if effectstest.NamedOnBattlefield(g, "Grizzly Bears", opp.ID) != 0 {
		t.Error("a declined card was cast")
	}
}

// A sideboard of lands only reveals no nonland card, and nothing is offered.
func TestWormholeWarpAllLandsOffersNothing(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 4, effectstest.OutsideCard("Island", "Basic Land — Island"))
	opp, me := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	castWormholeWarp(t, g, me, victim)
	if effectstest.ResolutionCastOfferFor(g, opp.ID) != nil {
		t.Error("an offer with no nonland card")
	}
	if effects.OnBattlefield(g, victim) {
		t.Error("the target was not exiled")
	}
}

// No sideboard: the pool is the card database (ADR 0198), and the revealed
// card is a random nonland card minted into the player's container.
func TestWormholeWarpWithoutASideboardRevealsFromTheDatabase(t *testing.T) {
	bear := game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2, OracleID: "test-grizzly-bears"}
	prevCol, prevPool := game.OutsideCollection, game.CatalogNonlandCardNames
	game.OutsideCollection = effectstest.TestCollection{Cards: []game.Card{bear}}
	game.CatalogNonlandCardNames = func() []string { return []string{"Grizzly Bears"} }
	t.Cleanup(func() { game.OutsideCollection, game.CatalogNonlandCardNames = prevCol, prevPool })
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	castWormholeWarp(t, g, me, victim)
	c := effectstest.ResolutionCastOfferFor(g, opp.ID)
	if c == nil || len(c.DiscardOptions) != 1 {
		t.Fatalf("no offer from the database pool: %+v", c)
	}
	if err := effectstest.CastThroughResolutionCast(t, g, opp.ID, c.DiscardOptions[0], game.CastSpellParams{
		Strict: true, FromZone: string(game.ZoneOutside),
	}); err != nil {
		t.Fatalf("cast it free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.NamedOnBattlefield(g, "Grizzly Bears", opp.ID) != 1 {
		t.Error("the free Grizzly Bears did not resolve under the opponent")
	}
}

// Only a creature an opponent controls.
func TestWormholeWarpRefusesYourOwnCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "CCR")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Wormhole Warp", TypeLine: "Instant", ManaCost: "{2}{R}",
		OracleID: wormholeWarpOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(mine)}); err == nil {
		t.Error("Wormhole Warp targeted my own creature")
	}
}
