package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// seek_bolass_counsel_test.go — Seek Bolas's Counsel (S82 seam S10-05,
// #6479), each mode from its real catalog entry, the mode set on the spell as
// its random choice would set it.

const (
	seekOracle = "022667d0-60f2-4e37-bc50-53198fc933ab"
	seekPools  = "f133e42a-2962-4781-b413-ce2127f17c26"
)

func TestSeekBolassCounselIsFullWithItsReading(t *testing.T) {
	spec, ok := effects.Lookup(seekOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 1 || !spec.CaveatIsReading {
		t.Fatalf("registered %v, %v, caveats %v", ok, spec.Completeness, spec.Caveats)
	}
}

// seekPool is a catalog pool holding Pools of Becoming.
type seekPool struct{}

func (seekPool) CatalogCardFacts() []game.CatalogCardFacts { return nil }
func (seekPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	if oracleID != seekPools {
		return game.Card{}, false
	}
	return game.Card{Name: "Pools of Becoming", TypeLine: "Plane — Bolas's Meditation Realm", OracleID: seekPools, Layout: "planar"}, true
}

// castSeek casts it in seat 0's main phase with `mode` as its random choice,
// and resolves it.
func castSeek(t *testing.T, g *game.Game, mode int) {
	t.Helper()
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.FloatForTest(g, me, "UBR")
	id := effectstest.CastFromHandForTest(t, g, me, "Seek Bolas's Counsel", "Sorcery", "{U}{B}{R}", seekOracle, game.CastSpellParams{Strict: true})
	item := g.StackMeta[id]
	if i, ok := item.CastValue("chosen_mode"); !ok || i < 0 || i >= 6 {
		t.Fatalf("no mode chosen as it was cast: %d, %v", i, ok)
	}
	g.WithWriteLock(func() { g.StackMeta[id].CastValues["chosen_mode"] = mode })
	effectstest.PassPriorityAroundTable(t, g)
}

func seekEmblemLabels(g *game.Game, p uuid.UUID) []string {
	var out []string
	g.WithWriteLock(func() {
		for _, e := range g.EmblemsForPlayer(p) {
			out = append(out, e.Label)
		}
	})
	return out
}

// The first emblem: each upkeep its owner pays {U}{B}{R} or loses.
func TestSeekBolassCounselUpkeepEmblem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	castSeek(t, g, 0)
	if got := seekEmblemLabels(g, me.ID); len(got) != 1 || got[0] != "Seek Bolas's Counsel emblem (upkeep)" {
		t.Fatalf("emblems %v", got)
	}
	for i := 0; i < 200 && !effectstest.HasPayUnlessFor(g, me.ID); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		if g.Turn.Step == game.StepUpkeep && g.Turn.ActiveSeat == 0 {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Eliminated {
		t.Error("its owner did not pay and did not lose")
	}
}

// Each player discards their hand.
func TestSeekBolassCounselDiscardsEveryHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	castSeek(t, g, 1)
	for _, p := range g.Seats {
		if p.Hand.Size() != 0 {
			t.Errorf("seat %d kept %d cards", p.Seat, p.Hand.Size())
		}
	}
}

// Outside Planechase (owner answer Q23): Pools of Becoming face up as the
// current plane, no planar deck, no planar die.
func TestSeekBolassCounselPlaneswalksOutsidePlanechase(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = seekPool{}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	castSeek(t, g, 2)
	up := g.PlanarFaceUpCards()
	if len(up) != 1 || up[0].Name != "Pools of Becoming" {
		t.Fatalf("face-up planes %+v", up)
	}
	g.WithWriteLock(func() {
		if !g.PlanarDieAbsentForEffect() || g.PlanarDieOfferLocked() != nil || g.Planechase.Controller != me.ID {
			t.Errorf("planar state %+v, die offered %v", g.Planechase, g.PlanarDieOfferLocked() != nil)
		}
		if err := g.RollPlanarDieForEffect(me.ID, uuid.Nil); err == nil {
			t.Error("the planar die was rolled outside Planechase")
		}
	})
	if n := len(g.PlanarDeckCards()); n != 0 {
		t.Errorf("planar deck has %d cards", n)
	}
}

// For each opponent, exile until a nonland card; each may be cast free.
func TestSeekBolassCounselExilesFromEachOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	var spells []uuid.UUID
	for _, p := range g.Seats[1:] {
		bolt := game.NewCard("Shock "+p.Name, p.ID)
		bolt.TypeLine, bolt.ManaCost = "Instant", "{R}"
		land := game.NewCard("Mountain "+p.Name, p.ID)
		land.TypeLine = "Basic Land — Mountain"
		g.WithWriteLock(func() {
			p.Library.PushTop(bolt)
			p.Library.PushTop(land)
		})
		spells = append(spells, bolt.InstanceID)
	}
	castSeek(t, g, 3)
	for _, id := range spells {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
			t.Errorf("an opponent's nonland card was not exiled")
			continue
		}
		granted := false
		for _, perm := range me.CastPermissions {
			for _, ref := range perm.Cards {
				if ref.ID == id && perm.Cost == "{0}" {
					granted = true
				}
			}
		}
		if !granted {
			t.Errorf("no free cast of an exiled card was granted")
		}
	}
}

// Destroy all creatures and non-Bolas planeswalkers.
func TestSeekBolassCounselDestroysCreaturesAndNonBolasPlaneswalkers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	jace := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Jace", TypeLine: "Legendary Planeswalker — Jace", Owner: opp.ID, Controller: opp.ID, Counters: map[string]int{"loyalty": 3}})
	bolas := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bolas", TypeLine: "Legendary Planeswalker — Bolas", Owner: opp.ID, Controller: opp.ID, Counters: map[string]int{"loyalty": 3}})
	castSeek(t, g, 4)
	if g.Battlefield.Contains(bear) || g.Battlefield.Contains(jace) {
		t.Error("a creature or a non-Bolas planeswalker survived")
	}
	if !g.Battlefield.Contains(bolas) {
		t.Error("the Bolas planeswalker was destroyed")
	}
}

// The second emblem: nonland cards of the sideboard, at their own timing and
// cost; not a land, and not a card the database put outside the game.
func TestSeekBolassCounselSideboardEmblem(t *testing.T) {
	spell := effectstest.OutsideCard("Side Shock", "Sorcery")
	spell.ManaCost = "{1}"
	land := effectstest.OutsideCard("Side Mountain", "Basic Land — Mountain")
	g := effectstest.NewSideboardCatalogGame(t, 2, spell, land)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 0)
	side := effectstest.SideCardID(me, "Side Shock")
	effectstest.FundOutside(me, 1)
	if err := effectstest.CastFromOutside(g, me, side, true); err == nil {
		t.Fatal("a sideboard card was cast before the emblem")
	}
	me.ManaPool.EmptyPool()
	castSeek(t, g, 5)
	if got := seekEmblemLabels(g, me.ID); len(got) != 1 || got[0] != "Seek Bolas's Counsel emblem (sideboard)" {
		t.Fatalf("emblems %v", got)
	}
	g.WithWriteLock(func() {
		if g.OutsidePlayRightLocked(me.ID) != nil || g.CanNameOutsideCardLocked(me.ID) {
			t.Error("the sideboard emblem opened the card database")
		}
	})
	effectstest.FundOutside(me, 1)
	if !effectstest.EnumeratedFor(g, me.ID, side) {
		t.Errorf("the enumerator does not offer the sideboard spell (step %s, active %d, priority %d, pool %d)", g.Turn.Step, g.Turn.ActiveSeat, g.Turn.PriorityHolder, me.ManaPool.Total())
	}
	if err := effectstest.CastFromOutside(g, me, side, true); err != nil {
		t.Fatalf("cast the sideboard spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	landID := effectstest.SideCardID(me, "Side Mountain")
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Source == landID {
			t.Errorf("the sideboard land is offered: %s", m.Type)
		}
	}
}
