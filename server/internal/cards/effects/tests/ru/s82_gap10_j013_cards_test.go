package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap10_j013_cards_test.go — S82 GAP10 batch j013 (seam S10-12, ADR
// 0235): Mountain Mover and Weaponized Scrap, cards underneath a permanent.

const (
	j013Mover = "5801dc62-dfc7-47bb-b824-7ca33021869e"
	j013Scrap = "0f79d896-6e17-41d7-8078-0627f7e1b71b"
)

func TestJ013CardsAreFullWithNoCaveats(t *testing.T) {
	for _, id := range []string{j013Mover, j013Scrap} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, completeness %v, caveats %v", id, ok, spec.Completeness, spec.Caveats)
		}
	}
}

func j013Pile(g *game.Game, holder uuid.UUID) []string {
	var out []string
	g.WithWriteLock(func() {
		for _, c := range g.CardsUnderneathForEffect(holder) {
			out = append(out, c.Name)
		}
	})
	return out
}

// Mountain Mover enters: a Mountain card from outside the game goes under
// it (an Island does not qualify). When it leaves, the Mountains enter the
// battlefield under its controller.
func TestJ013MountainMoverPutsMountainsUnderneathAndDropsThemWhenItLeaves(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2,
		effectstest.OutsideCard("Mountain", "Basic Land — Mountain"),
		effectstest.OutsideCard("Island", "Basic Land — Island"))
	me := g.Seats[0]
	mover := effectstest.CastCatalogSpell(t, g, "Mountain Mover", "Artifact — Vehicle", j013Mover, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatalf("no prompt for the Mountain: %+v", g.PendingChoices)
	}
	if got := effectstest.CandidateNames(g, c); !effectstest.EqualNames(got, []string{"Mountain"}) {
		t.Errorf("candidates %v, want the Mountain only", got)
	}
	if c.ChooseMin != 1 {
		t.Errorf("floor %d, want 1: the Mountain is not a may", c.ChooseMin)
	}
	mountain := effectstest.SideCardID(me, "Mountain")
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{mountain}); err != nil {
		t.Fatalf("choose: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := j013Pile(g, mover); !effectstest.EqualNames(got, []string{"Mountain"}) {
		t.Fatalf("pile %v, want the Mountain", got)
	}
	if got := effectstest.SideNamed(me); !effectstest.EqualNames(got, []string{"Island"}) {
		t.Errorf("sideboard %v, want the Island only", got)
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(mover); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	land, ok := effectstest.BattlefieldCard(g, mountain)
	if !ok || land.Controller != me.ID {
		t.Fatalf("the Mountain: on battlefield %v, controller %v", ok, land.Controller)
	}
	if len(j013Pile(g, mover)) != 0 {
		t.Error("the pile was not emptied")
	}
}

// Weaponized Scrap enters covering another artifact its controller
// controls: the artifact leaves the battlefield with no leave event, rides
// under the Scrap, and goes with it to the graveyard. It has haste.
func TestJ013WeaponizedScrapCoversAnArtifactAndCarriesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	relic := effectstest.B12Permanent(g, me.ID, "Test Relic", "Artifact")
	bear := effectstest.B12Permanent(g, me.ID, "Test Bear", "Creature — Bear")
	theirs := effectstest.B12Permanent(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Their Relic", "Artifact")
	events := len(g.Events)
	scrap := effectstest.CastCatalogSpell(t, g, "Weaponized Scrap", "Artifact Creature — Construct", j013Scrap, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryChoosePermanents, me.ID)
	if c == nil {
		t.Fatal("the Scrap did not ask what it covers")
	}
	for _, id := range c.ChooseCards {
		if id == bear || id == theirs {
			t.Errorf("offered %v: only another artifact you control can be covered", id)
		}
	}
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryChoosePermanents, me.ID, relic)
	effectstest.PassPriorityAroundTable(t, g)
	sc, ok := effectstest.BattlefieldCard(g, scrap)
	if !ok {
		t.Fatal("the Scrap did not enter")
	}
	if !game.HasKeyword(&sc, "haste") {
		t.Error("the Scrap has no haste")
	}
	if _, still := effectstest.BattlefieldCard(g, relic); still {
		t.Error("the covered artifact is still on the battlefield")
	}
	if got := j013Pile(g, scrap); !effectstest.EqualNames(got, []string{"Test Relic"}) {
		t.Errorf("pile %v", got)
	}
	for _, ev := range g.Events[events:] {
		if (ev.Kind == game.EventLTB || ev.Kind == game.EventZoneMove) && ev.CardID == relic {
			t.Errorf("the covered artifact left with %v", ev.Kind)
		}
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(scrap); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(scrap) || me.Graveyard.Contains(relic) {
		t.Errorf("graveyard: scrap %v, relic as a card there %v", me.Graveyard.Contains(scrap), me.Graveyard.Contains(relic))
	}
	if got := j013Pile(g, scrap); !effectstest.EqualNames(got, []string{"Test Relic"}) {
		t.Errorf("the pile did not go with the Scrap: %v", got)
	}
}

// "If it can't, exile it."
func TestJ013WeaponizedScrapWithNothingToCoverIsExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Permanent(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Their Relic", "Artifact")
	scrap := effectstest.CastCatalogSpell(t, g, "Weaponized Scrap", "Artifact Creature — Construct", j013Scrap, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, scrap); ok {
		t.Fatal("the Scrap entered with nothing to cover")
	}
	if !g.Exile.Contains(scrap) {
		t.Errorf("the Scrap is not in exile (my graveyard has it: %v)", me.Graveyard.Contains(scrap))
	}
}
