package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const jundEmOutOracle = "e3051f3c-65c1-46cd-b02c-ed89b84d2768"

var jundEmOutBullets = []string{"Abrupt Decay", "Blightning", "Bloodbraid Elf", "Lightning Bolt", "Liliana of the Veil", "Tarmogoyf"}

func TestJundEmOutIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(jundEmOutOracle)
	if !ok {
		t.Fatal("Jund 'Em Out is not registered")
	}
	if spec.Name != "Jund 'Em Out" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// castJundEmOut casts it from hand and answers the stack item and the
// bullet drawn as it was cast.
func castJundEmOut(t *testing.T, g *game.Game, me *game.Player) (uuid.UUID, int) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "BRG")
	id := effectstest.CastFromHandForTest(t, g, me, "Jund 'Em Out", "Sorcery", "{B}{R}{G}", jundEmOutOracle, game.CastSpellParams{Strict: true})
	item := g.StackMeta[id]
	i, ok := item.CastValue("chosen_card")
	if !ok || i < 0 || i >= len(jundEmOutBullets) {
		t.Fatalf("no bullet drawn as it was cast: %d, %v", i, ok)
	}
	return id, i
}

// The bullet is drawn as the spell is cast (CR 700.2a) and announced as a
// mode chosen at random; resolving offers a copy of that card, outside the
// game, inside the resolution (CR 707.12-707.13). Declining leaves nothing
// behind (CR 707.10a).
func TestJundEmOutOffersACopyOfTheCardDrawnAsItWasCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	_, i := castJundEmOut(t, g, me)
	announced := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventModesChosenAtRandom && ev.Actor == me.ID {
			announced++
		}
	}
	if announced != 1 {
		t.Errorf("%d random mode choices announced, want 1", announced)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ResolutionCastOfferFor(g, me.ID)
	if c == nil || len(c.DiscardOptions) != 1 {
		t.Fatalf("no single-copy resolution_cast offer: %+v", c)
	}
	card, zone, ok := g.ResolutionCastCandidateLocked(me.ID, c.DiscardOptions[0])
	if !ok || zone != game.ZoneOutside || !card.CardCopy || card.Name != jundEmOutBullets[i] {
		t.Fatalf("offered %q in %q (copy %v), want a copy of %q outside the game", card.Name, zone, card.CardCopy, jundEmOutBullets[i])
	}
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(me.SideboardCards()); n != 0 {
		t.Errorf("a declined copy is still outside the game (%d cards)", n)
	}
}

// "You may cast the copy without paying its mana cost": with the bullet
// set to Lightning Bolt, the copy is cast for nothing from an empty pool
// and deals 3 damage.
func TestJundEmOutCastsTheCopyForFree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id, _ := castJundEmOut(t, g, me)
	g.WithWriteLock(func() { g.StackMeta[id].CastValues["chosen_card"] = 3 })
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ResolutionCastOfferFor(g, me.ID)
	if c == nil || len(c.DiscardOptions) != 1 {
		t.Fatalf("no resolution_cast offer: %+v", c)
	}
	if me.ManaPool.Total() != 0 {
		t.Fatalf("setup: %d mana floating", me.ManaPool.Total())
	}
	life := opp.Life
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, c.DiscardOptions[0], game.CastSpellParams{
		Strict:   true,
		FromZone: string(game.ZoneOutside),
		Targets:  []game.TargetRef{effectstest.PlayerRef(opp.ID)},
	}); err != nil {
		t.Fatalf("cast the Lightning Bolt copy for free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-3)
	}
}

// Retrace: cast from the graveyard by discarding a land card, and the
// bullet is drawn for that cast too.
func TestJundEmOutRetracesFromTheGraveyard(t *testing.T) {
	g, me, land, _ := effectstest.RetraceTable(t)
	id := effectstest.GraveyardCardOf(g, me, "Jund 'Em Out", "Sorcery", "{B}{R}{G}", jundEmOutOracle)
	offers := game.AlternativeCostsOfferedFromZone(jundEmOutOracle, game.ZoneGraveyard)
	if len(offers) != 1 {
		t.Fatalf("graveyard offers %+v, want retrace", offers)
	}
	effectstest.FloatForTest(g, me, "BRG")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{
		Strict:          true,
		FromZone:        "graveyard",
		AlternativeCost: offers[0].Key,
		AltCostIDs:      []uuid.UUID{land},
	}); err != nil {
		t.Fatalf("retrace: %v", err)
	}
	if _, ok := g.StackMeta[id].CastValue("chosen_card"); !ok {
		t.Error("a retraced cast drew no bullet")
	}
	if !effectstest.InGraveyard(me, land) {
		t.Error("the land was not discarded")
	}
}
